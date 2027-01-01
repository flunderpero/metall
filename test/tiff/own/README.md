# Own Samples

These TIFF files were made for the tests. Together they have most of
the ways to store pixels that today's programs write.

| File                                       | What it holds                                       | Made with         |
| ------------------------------------------ | --------------------------------------------------- | ----------------- |
| `bits.tif`                                 | Text with 1 bit per pixel, not compressed           | Pillow 12.3.0     |
| `cmyk.tif`                                 | CMYK, LZW                                           | Pillow 12.3.0     |
| `cmyk-jpeg.tif`                            | CMYK, JPEG                                          | `tiffcp` 4.7.2    |
| `cmyk-jpeg-planes.tif`                     | CMYK, JPEG, each ink in a plane of its own          | `tiffcp` 4.7.2    |
| `fax-runs.tif`                             | A fax with runs only, 204 by 98 pixels per inch     | Pillow 12.3.0     |
| `fax-group-3.tif`                          | A group 3 fax                                       | `tiffcp` 4.7.2    |
| `fax-group-3-2d.tif`                       | The rows are stored as differences to the row above | `tiffcp` 4.7.2    |
| `fax-group-3-fill.tif`                     | The same, each row ends at a full byte              | `tiffcp` 4.7.2    |
| `fax-group-4.tif`                          | A group 4 fax                                       | `tiffcp` 4.7.2    |
| `fax-group-4-tiles.tif`                    | The same in tiles                                   | `tiffcp` 4.7.2    |
| `gray.tif`                                 | Gray, LZW                                           | Pillow 12.3.0     |
| `gray-2-bits.tif`, `gray-4-bits.tif`       | Gray with fewer bits, LZW                           | ImageMagick 7.1.2 |
| `gray-4-bits-inverted.tif`                 | 0 is white                                          | ImageMagick 7.1.2 |
| `gray-alpha.tif`                           | Gray with alpha, PackBits                           | Pillow 12.3.0     |
| `jpeg-ycbcr.tif`, `jpeg-rgb.tif`           | JPEG with and without converted colors              | `tiffcp` 4.7.2    |
| `jpeg-tiles.tif`                           | JPEG in tiles                                       | `tiffcp` 4.7.2    |
| `jpeg-planes.tif`                          | JPEG, each color in a plane of its own              | `tiffcp` 4.7.2    |
| `low-first-lzw.tif`                        | LZW, the lowest bit of a byte comes first           | `tiffcp` 4.7.2    |
| `low-first-packbits.tif`                   | PackBits, the lowest bit of a byte comes first      | `tiffcp` 4.7.2    |
| `pages.tif`                                | Three pages with different sizes and formats        | `tiffcp` 4.7.2    |
| `palette.tif`                              | A palette with 200 colors, LZW                      | Pillow 12.3.0     |
| `palette-1-bits.tif`, `palette-4-bits.tif` | Palettes with 2 and 16 colors, LZW                  | ImageMagick 7.1.2 |
| `planes-deflate.tif`                       | Each color in a plane of its own, Deflate           | `tiffcp` 4.7.2    |
| `rgb.tif`                                  | RGB, not compressed, the pixels are not square      | Pillow 12.3.0     |
| `rgb-16-lzw.tif`                           | 16 bits, the low byte first, LZW                    | `tiffcp` 4.7.2    |
| `rgb-16-planes.tif`                        | 16 bits, the high byte first, planes, Deflate       | ImageMagick 7.1.2 |
| `rgba.tif`                                 | RGB with alpha, Deflate                             | Pillow 12.3.0     |
| `rgba-jpeg-tiles.tif`                      | RGB with alpha, JPEG in tiles                       | `tiffcp` 4.7.2    |
| `rgba-associated.tif`                      | The colors are multiplied with alpha, LZW           | ImageMagick 7.1.2 |
| `tiles-lzw.tif`                            | Tiles, the high byte first, LZW                     | `tiffcp` 4.7.2    |
| `ycbcr-1x1.tif`, `ycbcr-2x1.tif`           | YCbCr, 1 and 2 pixels share a color                 | `make.py`         |
| `ycbcr-2x2.tif`, `ycbcr-4x4.tif`           | YCbCr, 4 and 16 pixels share a color                | `make.py`         |
| `ycbcr-range.tif`                          | YCbCr with its own numbers for black and white      | `make.py`         |

## Where They Are Used

`lib/std/tiff_test.met` reads them with `std.tiff`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from the pixels that Pillow 12.3.0 decodes. It
does not read 16 bits for RGB or YCbCr without JPEG, and it does not round when
it divides the colors by alpha. The checksums of these files are from
ImageMagick 7.1.2. The one of `ycbcr-range.tif` was computed from the formula in
the standard, because ImageMagick rounds in the middle of it.

## How They Are Made

`python3 make.py` makes all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. It needs Pillow, ImageMagick and
`tiffcp`. Other versions of the programs can write other files, so the checksums
in the test have to be made again then.
