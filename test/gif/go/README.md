# Go Samples

These images are test files of the package `image` of Go.

| File                       | What it holds                              |
| -------------------------- | ------------------------------------------ |
| `triangle-001.gif`         | Transparent pixels around a triangle       |
| `video-001.5bpp.gif`       | A photo with 32 colors                     |
| `video-001.interlaced.gif` | The same photo with 256 colors, interlaced |

## Where They Are Used

`lib/std/gif_test.met` reads them with `std.gif`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from Go 1.27.5, `src/image/testdata`. They are unchanged. The
license is in `LICENSE`.
