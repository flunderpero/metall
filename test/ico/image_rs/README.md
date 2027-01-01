# image-rs Samples

These images are test files of `image`, the image library that most Rust
programs use.

| File                                            | What it holds                                   |
| ----------------------------------------------- | ----------------------------------------------- |
| `Bad_smile-incorrect-image-length.ico`          | Damaged, the picture is cut off                 |
| `bmp-24bpp-mask.ico`                            | 24 bits and a mask                              |
| `bmp-32bpp-alpha.ico`                           | 32 bits with alpha                              |
| `bmp-32bpp-conflicting-and-mask.ico`            | 32 bits, the mask does not fit to the alpha     |
| `lenient-bpp.ico`                               | A PNG file, the list has a wrong number of bits |
| `multiple_entries_with_different_bit_depth.ico` | 9 pictures with 4, 8 and 32 bits                |
| `png-32bpp-alpha.ico`                           | A PNG file with alpha                           |
| `png_l8.ico`                                    | A gray PNG file                                 |
| `png_rgb8.ico`                                  | A PNG file without alpha                        |
| `smile.ico`                                     | 2 pictures with 4 bits and a mask               |
| `truncated_mask_32bpp.ico`                      | 32 bits with alpha, the mask is cut off         |
| `two-entry-order-test.ico`                      | 2 pictures with the same size and the same bits |

## Where They Are Used

`lib/std/ico_test.met` reads them with `std.ico`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from Pillow.

## Revision

The files are from https://github.com/image-rs/image, commit
`4da0cb2d131d0497809edd8aab857403cae86aca`, from the folders
`tests/images/ico/images` and `tests/bad/ico`. They are unchanged. The licenses
are in `LICENSE-MIT` and `LICENSE-APACHE`.
