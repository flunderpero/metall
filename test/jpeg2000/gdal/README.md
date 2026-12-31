# GDAL Samples

These JPEG 2000 images are test files of GDAL, a library for maps. They were
written by many programs.

| File                                   | What it holds                               | Written by   |
| -------------------------------------- | ------------------------------------------- | ------------ |
| `3_13bit_and_1bit.jp2`                 | Colors with 13 bits and an alpha with 1 bit | ECW 3.3      |
| `513x513.jp2`                          | Tiles that are one pixel wide or high       | OpenJPEG 2.3 |
| `byte.jp2`                             | Gray, lossless                              | Kakadu 3.4   |
| `byte_image_origin_not_zero.jp2`       | An image that does not start at 0           | OpenJPEG 2.3 |
| `byte_one_poc.j2k`                     | A change of the order of the packets        | unknown      |
| `byte_tlm_plt.jp2`                     | The lengths of the tiles and the packets    | unknown      |
| `byte_with_xmp.jp2`                    | A box with metadata                         | ECW 3.3      |
| `dimensions_above_31bit.jp2`           | 4294967295 by 4294967295 pixels             | unknown      |
| `float32_ieee754_split_reversible.jp2` | Components with 1, 8 and 23 bits            | LizardTech   |
| `int16.jp2`                            | Signed samples, lossy                       | Kakadu 3.4   |
| `int16_lossless.jp2`                   | Signed samples, lossless                    | Kakadu 6.4   |
| `rgb16_ecwsdk.jp2`                     | 16 bits, without a marker for the end       | ECW 3.1      |
| `rgbwcmyk01_YeGeo_kakadu.jp2`          | Bars of colors                              | Kakadu 6.1   |
| `single_block_32769_16385.jp2`         | One huge tile                               | OpenJPEG 2.3 |
| `small_200ppcm.jp2`                    | A box with the resolution                   | Kakadu 6.2   |
| `small_world_truncated.jp2`            | A file that is cut off                      | OpenJPEG 2.5 |
| `stefan_full_rgba_alpha_1bit.jp2`      | An alpha with 1 bit                         | unknown      |
| `uint32_2x2_lossless_nbits_20.j2k`     | Samples with 20 bits                        | unknown      |

## Where They Are Used

`lib/std/jpeg2000_test.met` reads them with `std.jpeg2000`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from `autotest/gdrivers/data/jpeg2000` of
https://github.com/OSGeo/gdal at the commit
`e95d26b2e292a35054c93f869cfb23b2d272b58d`, unchanged.

`LICENSE.TXT` is the license file of GDAL at the same commit.
