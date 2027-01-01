# Own Samples

These files hold the same picture for the Commodore 64. They were made for the
tests, because the pictures that people made with these programs have no
license.

| File              | What it holds                                     |
| ----------------- | ------------------------------------------------- |
| `amica-paint.ami` | Amica Paint, with the table for the moving colors |
| `koala.koa`       | Koala Painter                                     |
| `koala-packed.gg` | Koala Painter, packed                             |

## Where They Are Used

`lib/std/image_c64_test.met` reads them with `std.image_c64`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksum in the test was made with RECOIL 7.0.1 from the PNG files that
`recoil2png` writes. It is the same for all three files.

## How They Are Made

`python3 make.py` makes all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. It needs only Pillow.
