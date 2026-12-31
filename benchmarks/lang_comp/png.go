package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
)

const (
	decodePasses = 400
	encodePasses = 40
	smallPasses  = 2000
	smallSize    = 64
)

// decode returns RGBA with an alpha of 255, because Go has no format without
// alpha. The other languages return RGB.
func decode(data []byte) *image.RGBA {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return img.(*image.RGBA)
}

// buffers lets the encoder use its memory again.
type buffers struct{ buffer *png.EncoderBuffer }

func (b *buffers) Get() *png.EncoderBuffer       { return b.buffer }
func (b *buffers) Put(buffer *png.EncoderBuffer) { b.buffer = buffer }

var encoder = png.Encoder{BufferPool: &buffers{}}

func encode(img *image.RGBA) []byte {
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func main() {
	mode := "decode"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	data, err := os.ReadFile("lang_comp/png/photo.png")
	if err != nil {
		panic(err)
	}
	photo := decode(data)
	width, height := photo.Rect.Dx(), photo.Rect.Dy()
	var out string
	switch mode {
	case "decode":
		total := 0
		for i := 0; i < decodePasses; i++ {
			total += int(decode(data).Pix[i/3*4+i%3])
		}
		for i, value := range photo.Pix {
			if i%4 != 3 {
				total += int(value)
			}
		}
		out = fmt.Sprintf("%d %d %d", width, height, total)
	case "encode":
		var packed []byte
		for i := 0; i < encodePasses; i++ {
			packed = encode(photo)
		}
		if !bytes.Equal(decode(packed).Pix, photo.Pix) {
			panic("the pixels differ")
		}
		out = fmt.Sprintf("%d", encodePasses)
	case "small":
		total := 0
		tile := image.NewRGBA(image.Rect(0, 0, smallSize, smallSize))
		for i := 0; i < smallPasses; i++ {
			left := i * 37 % (width - smallSize)
			top := i * 23 % (height - smallSize)
			for y := 0; y < smallSize; y++ {
				start := (top+y)*photo.Stride + left*4
				copy(tile.Pix[y*tile.Stride:], photo.Pix[start:start+smallSize*4])
			}
			back := decode(encode(tile))
			if !bytes.Equal(back.Pix, tile.Pix) {
				panic("the pixels differ")
			}
			total += len(back.Pix) / 4 * 3
		}
		out = fmt.Sprintf("%d %d", smallPasses, total)
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Println(out)
}
