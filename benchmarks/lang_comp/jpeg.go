package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"os"
)

const (
	decodePasses = 400
	encodePasses = 150
	smallPasses  = 5000
	smallSize    = 64
)

// decode also converts the colors, because image/jpeg returns them as YCbCr and
// the other languages return RGB. RGBA is the only format that image/draw
// converts to quickly.
func decode(data []byte) *image.RGBA {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)
	return rgba
}

func encode(img *image.RGBA) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// means returns the mean of each channel. The decoders do not round alike, so
// their pixels differ a little.
func means(pixels []byte) [3]int {
	var sums [3]int
	for i := 0; i < len(pixels); i += 4 {
		sums[0] += int(pixels[i])
		sums[1] += int(pixels[i+1])
		sums[2] += int(pixels[i+2])
	}
	n := len(pixels) / 4
	return [3]int{sums[0] / n, sums[1] / n, sums[2] / n}
}

// check panics if the pixels are not close to the original ones.
func check(original, pixels []byte, maxMeanError int) {
	if len(pixels) != len(original) {
		panic("wrong size")
	}
	sum := 0
	for i, value := range pixels {
		d := int(value) - int(original[i])
		if d < 0 {
			d = -d
		}
		sum += d
	}
	// The alpha channel is always equal and does not count.
	if sum > maxMeanError*len(pixels)/4*3 {
		panic("the pixels differ too much")
	}
}

func main() {
	mode := "decode"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	// Both files have the same pixels.
	path := "lang_comp/jpeg/photo.jpg"
	if mode == "progressive" {
		path = "lang_comp/jpeg/progressive.jpg"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	photo := decode(data)
	width, height := photo.Rect.Dx(), photo.Rect.Dy()
	var out string
	switch mode {
	case "decode", "progressive":
		total := 0
		for i := 0; i < decodePasses; i++ {
			total += len(decode(data).Pix) / 4 * 3
		}
		mean := means(photo.Pix)
		out = fmt.Sprintf("%d %d %d %d %d %d", width, height, total, mean[0], mean[1], mean[2])
	case "encode":
		var packed []byte
		for i := 0; i < encodePasses; i++ {
			packed = encode(photo)
		}
		check(photo.Pix, decode(packed).Pix, 4)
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
			check(tile.Pix, back.Pix, 12)
			total += len(back.Pix) / 4 * 3
		}
		out = fmt.Sprintf("%d %d", smallPasses, total)
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", mode)
		os.Exit(1)
	}
	fmt.Println(out)
}
