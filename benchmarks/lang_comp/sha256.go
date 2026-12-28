package main

import (
	"crypto/sha256"
	"fmt"
	"os"
)

// crypto/sha256 dispatches to the CPU's SHA-2 instructions at runtime.

func main() {
	mode := "bulk"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	const bulkLen = 256 * 1024 * 1024
	const smallMessages = 4000000
	const chunkedLen = 64 * 1024 * 1024
	const chunkLen = 7

	var digest [32]byte
	switch mode {
	case "bulk":
		data := make([]byte, bulkLen)
		for i := 0; i < bulkLen; i++ {
			data[i] = byte(i % 256)
		}
		digest = sha256.Sum256(data)
	case "small":
		var msg [32]byte
		var acc [32]byte
		for i := 0; i < smallMessages; i++ {
			for j := 0; j < 8; j++ {
				msg[j] = byte((i >> (8 * j)) & 0xff)
			}
			d := sha256.Sum256(msg[:])
			for j := 0; j < 32; j++ {
				acc[j] ^= d[j]
			}
		}
		digest = acc
	case "chunked":
		data := make([]byte, chunkedLen)
		for i := 0; i < chunkedLen; i++ {
			data[i] = byte(i % 256)
		}
		h := sha256.New()
		rest := data
		for len(rest) > 0 {
			n := chunkLen
			if n > len(rest) {
				n = len(rest)
			}
			h.Write(rest[:n])
			rest = rest[n:]
		}
		copy(digest[:], h.Sum(nil))
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}

	for _, b := range digest {
		fmt.Printf("%02x", b)
	}
	fmt.Println()
}
