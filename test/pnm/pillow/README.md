# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                | What it holds                                           |
| ------------------- | ------------------------------------------------------- |
| `16_bit_binary.pgm` | Gray with 16 bits                                       |
| `hopper_1bit.pbm`   | A photo in black and white                              |
| `negative_size.ppm` | Damaged, the height and the largest value make no sense |

## Where They Are Used

`lib/std/pnm_test.met` reads them with `std.pnm`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with Netpbm 10.86, from the pixels that
`pamdepth` writes with a largest value of 255 or 65535.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folder `Tests/images`.
They are unchanged. The license is in `LICENSE`.
