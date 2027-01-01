# Own Samples

These ICO files were made for the tests. They show what the programs write that
most people use today.

| File                     | What it holds                                        | Made with          |
| ------------------------ | ---------------------------------------------------- | ------------------ |
| `ffmpeg-bmp.ico`         | 32 bits with alpha                                   | FFmpeg 9.1         |
| `ffmpeg-png.ico`         | A PNG file with alpha                                | FFmpeg 9.1         |
| `imagemagick.ico`        | 3 pictures with 32 bits                              | ImageMagick 7.1.2  |
| `imagemagick-colors.ico` | 4 bits and a mask for transparent pixels             | ImageMagick 7.1.2  |
| `macos.ico`              | 32 bits with alpha                                   | `sips`, macOS 27.2 |
| `pillow-24-bits.ico`     | Damaged, 24 bits, the rows of the mask are too short | Pillow 12.3.0      |
| `pillow-bmp.ico`         | 3 pictures with 32 bits and alpha                    | Pillow 12.3.0      |
| `pillow-png.ico`         | 3 PNG files with alpha                               | Pillow 12.3.0      |

## Where They Are Used

`lib/std/ico_test.met` reads them with `std.ico`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from Pillow. The one of `pillow-24-bits.ico` is
from the image that the file was made of. Pillow writes rows of 3 bytes for this
mask, but the format has rows of 4 bytes. So the mask ends too early.

## How They Are Made

All of them show the web page `../../png/own/chrome.png`.

```
python3 make.py
```
