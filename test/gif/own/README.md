# Own Samples

These GIF files were made for the tests. They show what the programs write that
most people use today.

| File                         | What it holds                                          | Made with          |
| ---------------------------- | ------------------------------------------------------ | ------------------ |
| `ffmpeg.gif`                 | A web page with text and soft edges, its own palette   | FFmpeg 9.1         |
| `ffmpeg-animated.gif`        | An animation, only the changed parts are stored        | FFmpeg 9.1         |
| `imagemagick.gif`            | 16 colors                                              | ImageMagick 7.1.2  |
| `imagemagick-87a.gif`        | The older version of the format                        | ImageMagick 7.1.2  |
| `imagemagick-interlaced.gif` | Interlaced                                             | ImageMagick 7.1.2  |
| `imagemagick-background.gif` | An animation, each frame gets transparent              | ImageMagick 7.1.2  |
| `imagemagick-previous.gif`   | An animation, each frame is taken back                 | ImageMagick 7.1.2  |
| `macos.gif`                  | 256 colors                                             | `sips`, macOS 27.2 |
| `pillow.gif`                 | 256 colors and a comment                               | Pillow 12.3.0      |
| `pillow-animated.gif`        | An animation with transparent pixels, it plays 3 times | Pillow 12.3.0      |
| `pillow-few-colors.gif`      | 5 colors, so the codes start with 3 bits               | Pillow 12.3.0      |
| `pillow-interlaced.gif`      | Interlaced                                             | Pillow 12.3.0      |

## Where They Are Used

`lib/std/gif_test.met` reads them with `std.gif`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from a small decoder in Python that was written
for this. The `ImageDecoder` of Chrome gives the same pixels. Pillow does too,
except for the two files where frames get transparent or are taken back. It
fills these areas with a color, and browsers do not.

## How They Are Made

All pictures of a web page come from `../../png/own/chrome.png`.

```
ffmpeg -f lavfi -i "testsrc=size=80x50:rate=5:duration=0.8" ffmpeg-animated.gif
ffmpeg -i ../../png/own/chrome.png -vf "scale=80:50,split[a][b];[a]palettegen[p];[b][p]paletteuse" \
    -frames:v 1 -update 1 ffmpeg.gif
magick ../../png/own/chrome.png -resize 80x -colors 16 imagemagick.gif
magick ../../png/own/chrome.png -resize 80x -interlace GIF imagemagick-interlaced.gif
magick ../../png/own/chrome.png -resize 80x -colors 64 gif87:imagemagick-87a.gif
magick -size 40x30 -delay 20 -loop 0 xc:navy \( -size 12x12 xc:orange -repage 40x30+4+4 \) \
    \( -size 12x12 xc:orange -repage 40x30+20+12 \) -set dispose previous imagemagick-previous.gif
magick -size 40x30 -delay 20 -loop 0 xc:none \( -size 12x12 xc:orange -repage 40x30+4+4 \) \
    \( -size 12x12 xc:orange -repage 40x30+20+12 \) -set dispose background imagemagick-background.gif
sips -s format gif --resampleWidth 80 ../../png/own/chrome.png --out macos.gif
python3 pillow.py
```
