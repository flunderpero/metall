# Own Samples

These PNG files were made for the tests. They show what the programs write that
most people use today.

| File                            | What it holds                                   | Made with          |
| ------------------------------- | ----------------------------------------------- | ------------------ |
| `chrome.png`                    | A web page with text and soft edges             | Chrome 159         |
| `chrome-2x.png`                 | The same page for a screen with small pixels    | Chrome 159         |
| `ffmpeg.png`                    | RGB, one chunk of pixels                        | FFmpeg 9.1         |
| `ffmpeg-animated.png`           | An animation with three pictures                | FFmpeg 9.1         |
| `imagemagick.png`               | Texts, a density and a time                     | ImageMagick 7.1.2  |
| `imagemagick-gray-2.png`        | Gray with 2 bits                                | ImageMagick 7.1.2  |
| `imagemagick-interlaced-16.png` | RGB with 16 bits, interlaced                    | ImageMagick 7.1.2  |
| `macos.png`                     | EXIF data and a density                         | `sips`, macOS 27.2 |
| `pillow.png`                    | Texts, EXIF data, a density and a color profile | Pillow 12.3.0      |
| `pillow-palette.png`            | A palette with 4 bits                           | Pillow 12.3.0      |

## Where They Are Used

`lib/std/png_test.met` reads them with `std.png`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with libpng 1.6 from the pixels that it
decodes.

## How They Are Made

All of them come from `page.html`.

```
chrome --headless --hide-scrollbars --window-size=160,100 --screenshot=chrome.png page.html
chrome --headless --hide-scrollbars --window-size=160,100 --force-device-scale-factor=2 \
    --screenshot=chrome-2x.png page.html
sips -s format png -s dpiWidth 144 -s dpiHeight 144 --resampleWidth 80 chrome.png --out macos.png
magick chrome.png -resize 80x -set Title "Größe" -set comment "made by ImageMagick" \
    -orient RightTop -density 300 -units PixelsPerInch -set exif:Orientation 6 imagemagick.png
magick chrome.png -resize 80x -interlace PNG -define png:bit-depth=16 -define png:color-type=2 \
    -strip imagemagick-interlaced-16.png
magick chrome.png -resize 80x -colorspace Gray -define png:color-type=0 -define png:bit-depth=2 \
    -strip imagemagick-gray-2.png
ffmpeg -i chrome.png -vf scale=80:50 -frames:v 1 -update 1 ffmpeg.png
ffmpeg -f lavfi -i "testsrc=size=80x50:rate=5:duration=0.6" -f apng -plays 0 ffmpeg-animated.png
python3 pillow.py
```
