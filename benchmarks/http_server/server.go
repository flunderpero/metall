// The Go version of `server.met` and `notes.met`, to compare with.
//
// The argument is the port, followed by the milliseconds that a query takes.
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

var (
	errNotLoggedIn = errors.New("not logged in")
	errNotFound    = errors.New("not found")
	errInvalidNote = errors.New("invalid note")
	errInvalidJSON = errors.New("invalid JSON")
)

const maxNoteLen = 64 * 1024

type note struct {
	ID     int    `json:"id"`
	Author string `json:"author"`
	Text   string `json:"text"`
}

type app struct {
	sessionKey []byte
	latency    time.Duration
	markdown   goldmark.Markdown
}

func main() {
	latencyMS, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	a := &app{
		sessionKey: bytes.Repeat([]byte("k"), 32),
		latency:    time.Duration(latencyMS) * time.Millisecond,
		markdown:   goldmark.New(goldmark.WithExtensions(extension.GFM)),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes/{id}", a.handle(a.showPage))
	mux.HandleFunc("GET /api/notes/{id}", a.handle(a.showNote))
	mux.HandleFunc("POST /api/notes", a.handle(a.storeNote))

	server := &http.Server{
		Addr:              "127.0.0.1:" + os.Args[1],
		Handler:           mux,
		ReadHeaderTimeout: 60 * time.Second,
		IdleTimeout:       620 * time.Second,
	}
	stopped := make(chan struct{})
	mux.HandleFunc("/empty", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	mux.HandleFunc("/wait", func(w http.ResponseWriter, r *http.Request) {
		ms, _ := strconv.Atoi(r.URL.RawQuery)
		time.Sleep(time.Duration(ms) * time.Millisecond)
		_, _ = io.WriteString(w, "ok")
	})
	mux.HandleFunc("/cpu", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.RawQuery)
		_, _ = io.WriteString(w, strconv.Itoa(countPrimes(limit)))
	})
	mux.HandleFunc("/usage", respondUsage)
	mux.HandleFunc("/stop", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
		go func() {
			_ = server.Shutdown(context.Background())
			close(stopped)
		}()
	})
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-stopped
}

// Count the prime numbers below `limit` with the same loops as `server.met`.
func countPrimes(limit int) int {
	count := 0
	for n := 2; n < limit; n++ {
		isPrime := true
		for d := 2; d*d <= n; d++ {
			if n%d == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			count++
		}
	}
	return count
}

// Check the session, call `f` and turn the errors of the app into responses.
func (a *app) handle(f func(w http.ResponseWriter, r *http.Request, user string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := a.loggedInUser(r)
		if err == nil {
			err = f(w, r, user)
		}
		var tooLarge *http.MaxBytesError
		switch {
		case err == nil:
		case errors.Is(err, errNotLoggedIn):
			respondError(w, http.StatusUnauthorized, "please log in")
		case errors.Is(err, errNotFound):
			respondError(w, http.StatusNotFound, "there is no such page")
		case errors.Is(err, errInvalidNote):
			respondError(w, http.StatusBadRequest, "the note needs a `text`")
		case errors.Is(err, errInvalidJSON):
			respondError(w, http.StatusBadRequest, "the body is not valid JSON")
		case errors.As(err, &tooLarge):
			respondError(w, http.StatusRequestEntityTooLarge, "the note is too large")
		default:
			respondError(w, http.StatusInternalServerError, "something went wrong")
		}
	}
}

func (a *app) loggedInUser(r *http.Request) (string, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return "", errNotLoggedIn
	}
	dot := strings.LastIndexByte(cookie.Value, '.')
	if dot < 0 {
		return "", errNotLoggedIn
	}
	user := cookie.Value[:dot]
	given, err := hex.DecodeString(cookie.Value[dot+1:])
	if err != nil {
		return "", errNotLoggedIn
	}
	mac := hmac.New(sha256.New, a.sessionKey)
	mac.Write([]byte(user))
	if !hmac.Equal(mac.Sum(nil), given) {
		return "", errNotLoggedIn
	}
	return user, nil
}

func (a *app) showPage(w http.ResponseWriter, r *http.Request, _ string) error {
	n, err := a.loadNote(r.PathValue("id"))
	if err != nil {
		return err
	}
	var page bytes.Buffer
	fmt.Fprintf(&page, "<!DOCTYPE html>\n<meta charset=\"utf-8\">\n<title>Note %d</title>\n<article>", n.ID)
	if err := a.markdown.Convert([]byte(n.Text), &page); err != nil {
		return err
	}
	page.WriteString("</article>\n")

	etag := fmt.Sprintf(`"%x"`, sha256.Sum256(page.Bytes()))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	_, _ = w.Write(page.Bytes())
	return nil
}

func (a *app) showNote(w http.ResponseWriter, r *http.Request, _ string) error {
	n, err := a.loadNote(r.PathValue("id"))
	if err != nil {
		return err
	}
	return respondJSON(w, http.StatusOK, n)
}

func (a *app) storeNote(w http.ResponseWriter, r *http.Request, user string) error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxNoteLen))
	if err != nil {
		return err
	}
	var sent struct {
		Text *string `json:"text"`
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		return errInvalidJSON
	}
	if sent.Text == nil {
		return errInvalidNote
	}
	time.Sleep(a.latency)
	return respondJSON(w, http.StatusCreated, note{1001, user, *sent.Text})
}

func (a *app) loadNote(idText string) (note, error) {
	id, err := strconv.Atoi(idText)
	if err != nil {
		return note{}, errNotFound
	}
	time.Sleep(a.latency)
	if id < 1 || id > 1000 {
		return note{}, errNotFound
	}
	return note{id, "Ada", sampleText}, nil
}

func respondJSON(w http.ResponseWriter, status int, value any) error {
	text, err := json.Marshal(value)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(text)
	return nil
}

func respondError(w http.ResponseWriter, status int, message string) {
	_ = respondJSON(w, status, map[string]string{"error": message})
}

func respondUsage(w http.ResponseWriter, _ *http.Request) {
	var usage syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	// macOS counts the memory in bytes and Linux in KiB.
	peakKiB := usage.Maxrss
	if runtime.GOOS == "darwin" {
		peakKiB /= 1024
	}
	cpu := time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
	fmt.Fprintf(w, `{"cpu_usec": %d, "peak_kib": %d}`, cpu.Microseconds(), peakKiB)
}

const sampleText = `# How we deploy

We ship **several times a day**. A deployment takes about *five minutes*, and
everybody on the team can start one. Read the [handbook](https://example.com/handbook)
before your first one.

## Before you start

- Is the build of ` + "`" + `main` + "`" + ` green?
- Did somebody look at your change?
- Do you have time to watch the graphs for the next 15 minutes?

## Step by step

1. Merge your branch.
2. Wait for the build, which looks like this:

` + "`" + `` + "`" + `` + "`" + `sh
just precommit
just release --target linux-aarch64
scp build/app server:/opt/app/next
` + "`" + `` + "`" + `` + "`" + `

3. Watch the **error rate** and the *response times*.

## What to look at

| Graph          | Normal    | Roll back at |
| -------------- | --------- | ------------ |
| Error rate     | 0.1 %     | 1 %          |
| Response time  | 20 ms     | 200 ms       |
| Open requests  | 50        | 1000         |

> If you are not sure, roll back first and ask questions later. Nobody will
> be angry about a rollback that was not needed.

## If something goes wrong

Run ` + "`" + `just rollback` + "`" + ` and write into the channel. Then find out what happened, and
write down **what you saw**, *what you did* and what we can do so that it does not
happen again. Thank you!
`
