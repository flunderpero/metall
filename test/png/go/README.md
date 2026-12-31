# Go Samples

These images are test files of the package `image/png` of Go.

| File                           | What it holds                            |
| ------------------------------ | ---------------------------------------- |
| `gray-gradient.png`            | 1 by 16 pixels with 8 bits               |
| `gray-gradient.interlaced.png` | 1 by 16 pixels with 4 bits, interlaced   |
| `invalid-crc32.png`            | The checksums of all chunks are wrong    |
| `invalid-noend.png`            | The last chunk is missing                |
| `invalid-palette.png`          | Pixels use colors outside of the palette |
| `invalid-trunc.png`            | The last chunk is cut off                |
| `invalid-zlib.png`             | The checksum of the pixels is wrong      |

## Where They Are Used

`lib/std/png_test.met` reads them with `std.png`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

`std.png` decodes `invalid-noend.png`, `invalid-palette.png` and
`invalid-trunc.png`, because all of their pixels are there. libpng does the
same. Go returns an error for the first and the last one.

## Revision

The files are from Go 1.27.5, `src/image/png/testdata`. They are unchanged. The
license is in `LICENSE`.
