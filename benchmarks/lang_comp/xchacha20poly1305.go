package main

import (
	"encoding/hex"
	"fmt"
	"os"

	"golang.org/x/crypto/chacha20poly1305"
)

func main() {
	mode := "bulk"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	const bulkLen = 256 * 1024 * 1024
	const smallMessages = 1000000
	const smallLen = 64

	var key [32]byte
	for i := range key {
		key[i] = byte(i)
	}
	c, err := chacha20poly1305.NewX(key[:])
	if err != nil {
		panic(err)
	}
	var nonce [24]byte
	for i := range nonce {
		nonce[i] = byte(0x40 + i)
	}
	aad := []byte("xchacha20poly1305")

	var out string
	switch mode {
	case "bulk":
		data := make([]byte, bulkLen+16)
		for i := 0; i < bulkLen; i++ {
			data[i] = byte(i % 256)
		}
		sealed := c.Seal(data[:0], nonce[:], data[:bulkLen], aad)
		out = hex.EncodeToString(sealed[bulkLen:])
	case "small":
		var buf [smallLen + 16]byte
		var acc [16]byte
		for i := 0; i < smallMessages; i++ {
			for j := 0; j < 8; j++ {
				b := byte((i >> (8 * j)) & 0xff)
				nonce[j] = b
				buf[j] = b
			}
			for j := 8; j < smallLen; j++ {
				buf[j] = 0
			}
			sealed := c.Seal(buf[:0], nonce[:], buf[:smallLen], aad)
			for j := 0; j < 16; j++ {
				acc[j] ^= sealed[smallLen+j]
			}
		}
		out = hex.EncodeToString(acc[:])
	case "open":
		data := make([]byte, bulkLen+16)
		for i := 0; i < bulkLen; i++ {
			data[i] = byte(i % 256)
		}
		sealed := c.Seal(data[:0], nonce[:], data[:bulkLen], aad)
		tag := hex.EncodeToString(sealed[bulkLen:])
		opened, err := c.Open(data[:0], nonce[:], sealed, aad)
		if err != nil {
			panic("bad tag")
		}
		out = tag + " " + hex.EncodeToString(opened[bulkLen-16:])
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Println(out)
}
