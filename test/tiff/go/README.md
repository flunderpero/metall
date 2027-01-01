# Go Samples

These images are test files of `golang.org/x/image/tiff`, the TIFF decoder of the
Go project.

| File                         | What it holds                                          |
| ---------------------------- | ------------------------------------------------------ |
| `bw-deflate.tiff`            | 1 bit per pixel, Deflate with its old number           |
| `bw-gopher_ccittGroup3.tiff` | A group 3 fax                                          |
| `bw-gopher_ccittGroup4.tiff` | A group 4 fax                                          |
| `bw-packbits.tiff`           | 1 bit per pixel, PackBits                              |
| `no_compress.tiff`           | RGB with alpha, the tag for the compression is missing |
| `no_rps.tiff`                | RGB with alpha, the height of the strips is missing    |
| `video-001-paletted.tiff`    | A palette, Deflate                                     |

## Where They Are Used

`lib/std/tiff_test.met` reads them with `std.tiff`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from the pixels that Pillow 12.3.0 decodes.

## Revision

The files are from https://github.com/golang/image, commit
`eae7e8f60254a10df19f06d97f8ea61e95408f32`, from the folder `testdata`. They are
unchanged. The license is in `LICENSE`.
