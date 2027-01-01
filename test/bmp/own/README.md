# Own Samples

These BMP files were made for the tests. They show what the programs write that
most people use today. All of them have 61 x 38 pixels.

| File                    | What it holds                                                | Made with          |
| ----------------------- | ------------------------------------------------------------ | ------------------ |
| `ffmpeg-444.bmp`        | 16 bits, 4 for each color                                    | FFmpeg 9.1         |
| `ffmpeg-555.bmp`        | 16 bits, 5 for each color                                    | FFmpeg 9.1         |
| `ffmpeg-alpha.bmp`      | 32 bits, the file does not say that the fourth byte is alpha | FFmpeg 9.1         |
| `imagemagick.bmp`       | 24 bits and the longest header                               | ImageMagick 7.1.2  |
| `imagemagick-1555.bmp`  | 16 bits, 1 of them is alpha                                  | ImageMagick 7.1.2  |
| `imagemagick-4444.bmp`  | 16 bits, 4 of them are alpha                                 | ImageMagick 7.1.2  |
| `imagemagick-565.bmp`   | 16 bits, 6 of them are green                                 | ImageMagick 7.1.2  |
| `imagemagick-alpha.bmp` | 32 bits with alpha                                           | ImageMagick 7.1.2  |
| `imagemagick-os2.bmp`   | 9 colors and the header of the first version                 | ImageMagick 7.1.2  |
| `imagemagick-rle.bmp`   | 9 colors, compressed                                         | ImageMagick 7.1.2  |
| `macos.bmp`             | 24 bits                                                      | `sips`, macOS 27.2 |
| `macos-alpha.bmp`       | 32 bits with alpha                                           | `sips`, macOS 27.2 |
| `netpbm-os2.bmp`        | 12 colors and the header of the first version                | Netpbm 10.86.51    |
| `netpbm-windows.bmp`    | 12 colors                                                    | Netpbm 10.86.51    |
| `pillow.bmp`            | 24 bits                                                      | Pillow 12.3.0      |
| `pillow-alpha.bmp`      | 32 bits, the file does not say that the fourth byte is alpha | Pillow 12.3.0      |
| `pillow-gray.bmp`       | 256 gray values                                              | Pillow 12.3.0      |
| `pillow-mono.bmp`       | 1 bit                                                        | Pillow 12.3.0      |
| `pillow-palette.bmp`    | 100 colors                                                   | Pillow 12.3.0      |

## Where They Are Used

`lib/std/bmp_test.met` reads them with `std.bmp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from ImageMagick. Pillow and FFmpeg give the same
pixels for most of the files, with these differences:

- With 5 or 6 bits for a color, both are off by 1 for some values. They do not
  round.
- ImageMagick and FFmpeg use the fourth byte of `ffmpeg-alpha.bmp` and
  `pillow-alpha.bmp` as alpha. Browsers and Pillow ignore it, so the checksum is
  the one of Pillow.

## How They Are Made

All of them show the web page `../../png/own/chrome.png`.

```
python3 make.py
```
