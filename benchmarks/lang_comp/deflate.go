package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
)

const (
	compressLen      = 16 * 1024 * 1024
	decompressLen    = 1024 * 1024
	decompressPasses = 400
	smallMessages    = 20000
	smallLen         = 1024
)

var words = []string{
	"the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog",
	"metall", "deflate", "inflate", "huffman", "window", "block", "stream", "error",
}

// makeText returns n bytes of text made of words, the same in every language.
func makeText(n int) []byte {
	text := make([]byte, 0, n+16)
	x := uint32(1)
	for len(text) < n {
		x = x*1103515245 + 12345
		text = append(text, words[(x>>16)&15]...)
		text = append(text, ' ')
		if (x>>24)&7 == 0 {
			text = append(text, '\n')
		}
	}
	return text[:n]
}

func checksum(data []byte) uint64 {
	var sum uint64
	for i, b := range data {
		sum += uint64(b) * uint64(i%251+1)
	}
	return sum
}

// The writer and the reader are reused through Reset, the usual way to
// run Go's flate in a loop.
type codec struct {
	w   *flate.Writer
	r   io.ReadCloser
	buf bytes.Buffer
}

func newCodec() *codec {
	w, _ := flate.NewWriter(io.Discard, 6)
	return &codec{w: w, r: flate.NewReader(bytes.NewReader(nil))}
}

func (c *codec) compress(data []byte) []byte {
	c.buf.Reset()
	c.w.Reset(&c.buf)
	c.w.Write(data)
	c.w.Close()
	return c.buf.Bytes()
}

func (c *codec) decompress(data []byte, out []byte) []byte {
	c.r.(flate.Resetter).Reset(bytes.NewReader(data), nil)
	n, err := io.ReadFull(c.r, out)
	if err != nil && err != io.ErrUnexpectedEOF {
		panic(err)
	}
	return out[:n]
}

func main() {
	mode := "compress"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	c := newCodec()
	var out string
	switch mode {
	case "compress":
		text := makeText(compressLen)
		packed := c.compress(text)
		d := c.decompress(packed, make([]byte, compressLen))
		out = fmt.Sprintf("%d %d", len(d), checksum(d))
	case "decompress":
		text := makeText(decompressLen)
		packed := append([]byte(nil), c.compress(text)...)
		back := make([]byte, decompressLen)
		var sum uint64
		for i := 0; i < decompressPasses; i++ {
			d := c.decompress(packed, back)
			sum += checksum(d[:64])
		}
		out = fmt.Sprintf("%d %d %d", len(back), checksum(back), sum)
	case "small":
		text := makeText(65536)
		back := make([]byte, smallLen)
		var sum uint64
		for i := 0; i < smallMessages; i++ {
			start := i * 37 % (len(text) - smallLen)
			packed := c.compress(text[start : start+smallLen])
			d := c.decompress(packed, back)
			sum += checksum(d)
		}
		out = fmt.Sprintf("%d %d", smallMessages, sum)
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Println(out)
}
