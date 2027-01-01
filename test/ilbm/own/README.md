# Own Samples

`ppmtoilbm` of Netpbm made these ILBM files for the tests:

| File                    | What it holds                                 |
| ----------------------- | --------------------------------------------- |
| `1-plane.iff`           | 2 colors                                      |
| `4-planes.iff`          | 16 colors, not compressed                     |
| `5-planes.iff`          | 31 colors, and a pixel is twice as wide       |
| `8-planes.iff`          | 200 colors                                    |
| `24-planes.iff`         | 8 bits for each of red, green and blue        |
| `ham6.iff`              | HAM with 6 planes and 16 colors               |
| `ham8.iff`              | HAM with 8 planes and 64 colors               |
| `mask.iff`              | 16 colors and a mask with the shape of a disk |
| `mask-uncompressed.iff` | The same, not compressed                      |
| `mask-24-planes.iff`    | The same mask with 24 planes                  |

`make_line_palettes.py` made these, because no program of today writes them.
They have a palette for each line:

| File                   | What it holds                                            |
| ---------------------- | -------------------------------------------------------- |
| `beam.iff`, `ctbl.iff` | 16 colors for each line, in two chunks that are the same |
| `pchg-half-brite.iff`  | Changes to the 32 colors of a half-brite picture         |
| `pchg-long.iff`        | Changes with 8 bits for each of red, green and blue      |
| `pchg-packed.iff`      | The same, compressed with a Huffman tree                 |
| `pchg-short.iff`       | Changes with 4 bits for each of red, green and blue      |
| `rast.iff`             | The colors of an Atari ST, the palettes are not in order |
| `sham.iff`             | HAM with 16 colors for each line                         |
| `sham-laced.iff`       | HAM with 16 colors for 2 lines                           |

## Where They Are Used

`lib/std/ilbm_test.met` reads them with `std.ilbm`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are of the RGBA pixels that FFmpeg 9.1 decodes.
FFmpeg cannot read `mask-24-planes.iff`. Its checksum is from the pixels and
the mask that `ilbmtoppm` of Netpbm 10.86.51 writes. The checksums of the files
with a palette for each line are of the pixels that RECOIL decodes.

## How They Are Made

`python3 make.py` and `python3 make_line_palettes.py` make all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. Other versions of the programs can write
other files, so the checksums in the test have to be made again then.
