# PngSuite

PngSuite is the collection of small test images that most PNG decoders are
tested with. Willem van Schaik made it. Nearly all of its images have 32 by 32
pixels.

The name of a file says what it holds. `basi3p02.png` is a basic image, it is
interlaced, it has color type 3, a palette, and 2 bits per pixel.

| Files        | What they hold                                                          |
| ------------ | ----------------------------------------------------------------------- |
| `bas*`       | Every type of color with every number of bits, `i` is interlaced        |
| `s*`         | Images of 1 by 1 to 9 by 9 and of 32 by 32 to 40 by 40 pixels           |
| `bg*`        | A background color                                                      |
| `t*`         | Transparent colors                                                      |
| `g*`         | Gamma values                                                            |
| `f*`         | Every filter                                                            |
| `pp*`, `ps*` | A palette as a hint                                                     |
| `c*`         | Extra data like colors, sizes, times and texts, also in other languages |
| `exif2c08`   | EXIF data                                                               |
| `oi*`        | Pixels in up to one chunk per byte                                      |
| `z*`         | Every level of compression                                              |
| `x*`         | Damaged files                                                           |

## Where They Are Used

`lib/std/png_test.met` reads them with `std.png`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with libpng 1.6 from the pixels that it
decodes.

## Revision

The files are from `PngSuite-2017jul19.tgz`, http://www.schaik.com/pngsuite/.
They are unchanged. `PngSuite.png`, the logo, is left out. The license is in
`LICENSE`.
