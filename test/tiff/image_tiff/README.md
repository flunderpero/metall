# image-tiff Samples

These images are test files of `image-tiff`, the TIFF decoder that most Rust
programs use.

| File                                | What it holds                             |
| ----------------------------------- | ----------------------------------------- |
| `extra_bits_gray_8b.tiff`           | Gray with other numbers behind it         |
| `extra_bits_rgb_8b.tiff`            | RGB with a fourth number that is no alpha |
| `imagemagick_group4.tiff`           | A group 4 fax                             |
| `int16_zstd.tif`                    | Not supported, the compression is ZSTD    |
| `issue_69_lzw.tiff`                 | Gray with 16 bits, LZW                    |
| `issue_69_packbits.tiff`            | Gray with 16 bits, PackBits               |
| `logluv-3c-16b.tiff`                | Not supported, the colors are LogLuv      |
| `minisblack-1c-7b.tiff`             | Not supported, a pixel has 7 bits         |
| `minisblack-2c-8b-alpha.tiff`       | Gray, the alpha is in a plane of its own  |
| `miniswhite-1c-1b.tiff`             | 1 bit per pixel, 0 is white               |
| `palette-1c-1b.tiff`                | A palette with 2 colors, not compressed   |
| `tiled-extra-samples-border-u8.tif` | Tiles that are larger than the image      |
| `tiled-gray-i1.tif`                 | Tiles with 1 bit per pixel                |

## Where They Are Used

`lib/std/tiff_test.met` reads them with `std.tiff`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from the pixels that Pillow 12.3.0 decodes. The one
of `extra_bits_gray_8b.tiff` is from ImageMagick 7.1.2. The one of
`minisblack-2c-8b-alpha.tiff` was computed from the bytes of its two planes.

## Revision

The files are from https://github.com/image-rs/image-tiff, commit
`3302936b08e2260d4c66f40f51170efbb1fded4c`, from the folder `tests/images`. They
are unchanged. The license is in `LICENSE`.
