# Pillow Samples

These JPEG 2000 images are test files of Pillow, the image library for Python.

| File                                                 | What it holds                                        |
| ---------------------------------------------------- | ---------------------------------------------------- |
| `00r0_gray_l.jp2`                                    | A small gray image                                   |
| `00r1_graya_la.jp2`                                  | Gray and an alpha with another width                 |
| `16bit.cropped.jp2`                                  | Gray with 16 bits                                    |
| `9bit.j2k`                                           | Gray with 9 bits                                     |
| `balloon_eciRGBv2_aware.jp2`                         | A color profile, cut off behind it, written by Aware |
| `crash-ccca68ff40171fdae983d924e127a721cab2bd50.j2k` | A damaged header, found by a fuzzer                  |
| `rgb_trns_ycbc.jp2`                                  | Colors with an alpha                                 |
| `zero_height.j2k`                                    | A height of 0                                        |

## Where They Are Used

`lib/std/jpeg2000_test.met` reads them with `std.jpeg2000`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from `Tests/images` of https://github.com/python-pillow/Pillow at
the commit `f34db3e58d77755d15f5b88ea15b45c5520427dc`, unchanged.

`LICENSE` is the license file of Pillow at the same commit.
