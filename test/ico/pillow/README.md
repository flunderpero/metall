# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                     | What it holds                                      |
| ------------------------ | -------------------------------------------------- |
| `decompression_bomb.ico` | It says that it has 65535 x 32767 pixels           |
| `deerstalker.cur`        | A cursor with 32 bits                              |
| `hopper.ico`             | 8 bits and a mask                                  |
| `hopper_draw.ico`        | A PNG file with alpha                              |
| `hopper_mask.ico`        | 1 bit and a mask                                   |
| `mask_1.cur`             | Damaged, the list says that the cursor has 8 bytes |
| `no_cursors.cur`         | Damaged, there is no picture                       |

## Where They Are Used

`lib/std/ico_test.met` reads them with `std.ico`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from Pillow.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folder `Tests/images`. They
are unchanged. The license is in `LICENSE`.
