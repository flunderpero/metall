# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                        | What it holds                                      |
| --------------------------- | -------------------------------------------------- |
| `hopper_rle8_grayscale.bmp` | 256 gray values, compressed                        |
| `mmap_error.bmp`            | It says that the pixels start where the palette is |

## Where They Are Used

`lib/std/bmp_test.met` reads them with `std.bmp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from Pillow.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folder `Tests/images`. They
are unchanged. The license is in `LICENSE`.
