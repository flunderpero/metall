# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File             | What it holds                                       |
| ---------------- | --------------------------------------------------- |
| `01r_00.pcx`     | Damaged, a row has fewer bytes than the image needs |
| `odd_stride.pcx` | 256 colors, a row has an odd number of bytes        |
| `p_4_planes.pcx` | One pixel with 16 colors in 4 planes                |
| `pil184.pcx`     | Black and white                                     |

## Where They Are Used

`lib/std/pcx_test.met` reads them with `std.pcx`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with FFmpeg 9.1. Pillow 12.3.0 gives the
same ones.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folder `Tests/images`.
They are unchanged. The license is in `LICENSE`.
