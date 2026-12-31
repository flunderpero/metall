# image-png Samples

These images are test files of image-png, the PNG library that most Rust
programs use.

| File                                 | What it holds                                      |
| ------------------------------------ | -------------------------------------------------- |
| `acid2.png`                          | 2 by 2 pixels, one color is transparent            |
| `broken_iccp.png`                    | A color profile that cannot be unpacked            |
| `cicp_pq.png`                        | Chunks for HDR colors                              |
| `F-exif-chunk-early.png`             | EXIF data with an orientation, and a color profile |
| `g.png`, `ga.png`                    | Gray without and with alpha, every kind of text    |
| `indexed.png`                        | A palette, every kind of text                      |
| `invalid_palette_index.png`          | Pixels use colors outside of the palette           |
| `lorem_ipsum_oxipng.png`             | A page of text with a palette, optimized by oxipng |
| `rgb.png`, `rgba.png`                | Colors without and with alpha, every kind of text  |
| `tango-icon-address-book-new-16.png` | An icon with alpha                                 |
| `tango-icon-address-book-new-32.png` | A larger version of the icon                       |
| `Transparency.png`                   | Shapes on a transparent background                 |
| `x_consecutive_idat.png`             | Another chunk stands between the pixels, damaged   |
| `x_ihdr_missing.png`                 | There is no header, damaged                        |
| `x_interlaced_chck.png`              | The checksum of a chunk is wrong, damaged          |
| `x_unexpected_eof.png`               | The start of the file is wrong, damaged            |
| `ztxt_example.png`                   | A compressed text                                  |

## Where They Are Used

`lib/std/png_test.met` reads them with `std.png`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from https://github.com/image-rs/image-png, commit
`6f79aaacd121e63c31290917a93052df807c29ac`. They are unchanged. The licenses are
in `LICENSE-MIT` and `LICENSE-APACHE`, and you can choose one of them.
