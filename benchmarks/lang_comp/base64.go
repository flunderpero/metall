package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
)

func main() {
	mode := "encode"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	const bulkLen = 24 * 1024 * 1024
	const bulkPasses = 32
	const smallMessages = 16000000
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

	var out string
	switch mode {
	case "encode":
		data := make([]byte, bulkLen)
		for i := 0; i < bulkLen; i++ {
			data[i] = byte(i % 256)
		}
		encoded := make([]byte, bulkLen/3*4)
		for pass := 0; pass < bulkPasses; pass++ {
			data[pass] = byte(pass)
			base64.StdEncoding.Encode(encoded, data)
		}
		out = string(encoded[:44])
	case "decode":
		chars := bulkLen / 3 * 4
		text := make([]byte, chars)
		for i := 0; i < chars; i++ {
			text[i] = alphabet[i%64]
		}
		decoded := make([]byte, bulkLen+16)
		for pass := 0; pass < bulkPasses; pass++ {
			text[pass] = alphabet[pass*7%64]
			if _, err := base64.StdEncoding.Decode(decoded, text); err != nil {
				panic(err)
			}
		}
		out = hex.EncodeToString(decoded[:32])
	case "small":
		var msg [32]byte
		var encoded [48]byte
		var decoded [48]byte
		var acc [32]byte
		e := base64.StdEncoding.EncodedLen(len(msg))
		for i := 0; i < smallMessages; i++ {
			for j := 0; j < 8; j++ {
				msg[j] = byte((i >> (8 * j)) & 255)
			}
			base64.StdEncoding.Encode(encoded[:], msg[:])
			d, err := base64.StdEncoding.Decode(decoded[:], encoded[:e])
			if err != nil {
				panic(err)
			}
			for j := 0; j < d; j++ {
				acc[(i+j)&31] += decoded[j]
			}
		}
		out = hex.EncodeToString(acc[:])
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Println(out)
}
