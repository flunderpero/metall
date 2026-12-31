# Go Samples

These images are test files of the module `golang.org/x/image`.

| File                                   | What it holds                               |
| -------------------------------------- | ------------------------------------------- |
| `blue-purple-pink.lossy.webp`          | A lossy photo with the simple filter        |
| `yellow_rose.lossy-with-alpha.webp`    | A lossy photo with alpha that is compressed |
| `gopher-doc.1bpp.lossless.webp`        | A palette with 1 bit per pixel              |
| `gopher-doc.2bpp.lossless.webp`        | A palette with 2 bits per pixel             |
| `gopher-doc.4bpp.lossless.webp`        | A palette with 4 bits per pixel             |
| `gopher-doc.8bpp.lossless.webp`        | A palette with 8 bits per pixel             |
| `gopher-doc.skip-hgroup.lossless.webp` | A group of codes that no pixel uses         |
| `gopher-doc.with-alpha.lossless.webp`  | Alpha and a color profile                   |

## Where They Are Used

`lib/std/webp_test.met` reads them with `std.webp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from https://github.com/golang/image, commit
`eae7e8f60254a10df19f06d97f8ea61e95408f32`, directory `testdata`. They are
unchanged. The license is in `LICENSE`.
