# Go Samples

These images are test files of the package `golang.org/x/image/bmp`.

| File                       | What it holds                           |
| -------------------------- | --------------------------------------- |
| `bmp_4bpp.bmp`             | 4 bits                                  |
| `yellow_rose-small-v5.bmp` | 32 bits with alpha, the longest header  |
| `yellow_rose-small.bmp`    | 32 bits, the fourth byte has no meaning |

## Where They Are Used

`lib/std/bmp_test.met` reads them with `std.bmp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from Pillow. ImageMagick and FFmpeg use the fourth
byte of `yellow_rose-small.bmp` as alpha. Go, Pillow and browsers do not.

## Revision

The files are from https://github.com/golang/image, commit
`eae7e8f60254a10df19f06d97f8ea61e95408f32`, from the folder `testdata`. They are
unchanged. The license is in `LICENSE`.
