# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                            | What it holds                                     |
| ------------------------------- | ------------------------------------------------- |
| `200x32_l_*.tga`                | Gray                                              |
| `200x32_la_*.tga`               | Gray with alpha                                   |
| `200x32_p_*.tga`                | A palette                                         |
| `200x32_p_bl_raw_origin.tga`    | A palette, and the position of the image is not 0 |
| `200x32_rgb_*.tga`              | 24 bits                                           |
| `200x32_rgba_*.tga`             | 32 bits                                           |
| `cross_scan_line.tga`           | A packet goes on in the next row                  |
| `cross_scan_line_truncated.tga` | Damaged, it is cut off in a packet                |
| `la.tga`                        | Gray with alpha                                   |
| `rgba16.tga`                    | 16 bits, two pixels                               |

In the names, `bl` starts at the bottom and `tl` at the top. `raw` is not
compressed, and `rle` is.

## Where They Are Used

`lib/std/tga_test.met` reads them with `std.tga`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with ImageMagick 7.1.2-39. It does not know
gray with alpha, so the ones of these files were made with Pillow 12.3.0.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folder `Tests/images` and `Tests/images/tga`.
They are unchanged. The license is in `LICENSE`.
