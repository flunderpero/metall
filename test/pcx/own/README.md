# Own Samples

These PCX files were made for the tests with every program at hand that writes
the format.

| File                      | What it holds                                     | Made with                   |
| ------------------------- | ------------------------------------------------- | --------------------------- |
| `*-256.pcx`               | 256 colors                                        | All four programs           |
| `*-gray.pcx`              | 256 levels of gray as a palette                   | FFmpeg, Pillow              |
| `*-mono.pcx`              | Black and white                                   | FFmpeg, ImageMagick, Pillow |
| `*-rgb.pcx`               | Three planes with 8 bits                          | All four programs           |
| `imagemagick-rgb-raw.pcx` | The same without compression                      | ImageMagick 7.1.2-39        |
| `imagemagick-rgba.pcx`    | Four planes with 8 bits, one of them is the alpha | ImageMagick 7.1.2-39        |
| `netpbm-2.pcx`            | Two colors, which are read as black and white     | Netpbm 10.86.51             |
| `netpbm-*-planes.pcx`     | 4, 8 and 16 colors, 1 bit in each plane           | Netpbm 10.86.51             |
| `netpbm-*-packed.pcx`     | 4, 8 and 16 colors, all bits in one plane         | Netpbm 10.86.51             |

## Where They Are Used

`lib/std/pcx_test.met` reads them with `std.pcx`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with FFmpeg 9.1. It cannot read
`imagemagick-rgba.pcx`, so the one of this file was made with ImageMagick.

## How They Are Made

`python3 make.py` makes all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. Other versions of the programs can write
other files, so the checksums in the test have to be made again then.
