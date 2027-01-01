# Own Samples

These TGA files were made for the tests with every program at hand that writes
the format.

| File                           | What it holds                                   | Made with                   |
| ------------------------------ | ----------------------------------------------- | --------------------------- |
| `*-rgb.tga`                    | 24 bits                                         | FFmpeg, ImageMagick, Netpbm |
| `imagemagick-rgb-rle.tga`      | The same with compression                       | ImageMagick 7.1.2-39        |
| `imagemagick-bottom-left.tga`  | 24 bits, the first pixel is at the bottom left  | ImageMagick 7.1.2-39        |
| `imagemagick-bottom-right.tga` | 24 bits, the first pixel is at the bottom right | ImageMagick 7.1.2-39        |
| `imagemagick-top-right.tga`    | 24 bits, the first pixel is at the top right    | ImageMagick 7.1.2-39        |
| `ffmpeg-rgb15.tga`             | 16 bits                                         | FFmpeg 9.1                  |
| `*-rgba.tga`                   | 32 bits                                         | FFmpeg, ImageMagick         |
| `*-gray.tga`                   | Gray                                            | FFmpeg, Netpbm              |
| `pillow-gray-alpha*.tga`       | Gray with alpha                                 | Pillow 12.3.0               |
| `*-palette.tga`                | A palette with 24 bits                          | All four programs           |

## Where They Are Used

`lib/std/tga_test.met` reads them with `std.tga`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with ImageMagick. It does not know gray with
alpha, so the ones of these files were made with Pillow.

## How They Are Made

`python3 make.py` makes all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. Other versions of the programs can write
other files, so the checksums in the test have to be made again then.
