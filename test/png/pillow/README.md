# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                                      | What it holds                                               |
| ----------------------------------------- | ----------------------------------------------------------- |
| `1_trns.png`                              | 1 bit, one color is transparent                             |
| `blend_op_over.png`                       | An animation, a transparent frame covers a green one        |
| `blend_op_over_near_transparent.png`      | An animation of 128 frames, most are nearly transparent     |
| `broken.png`                              | The start of the file is wrong                              |
| `bw_gradient.png`                         | Gray from black to white                                    |
| `chunk_no_fdat.png`                       | An animation, a frame has no pixels                         |
| `dispose_op_background.png`               | An animation, a frame gets transparent                      |
| `dispose_op_background_before_region.png` | The same, and the next frame is smaller                     |
| `dispose_op_background_region.png`        | An animation, a part of the picture gets transparent        |
| `dispose_op_none_region.png`              | An animation, a small frame stays                           |
| `dispose_op_previous.png`                 | An animation, a frame gets what was there before            |
| `dispose_op_previous_first.png`           | The same for the first frame, which gets transparent        |
| `dispose_op_previous_region.png`          | The same for a part of the picture                          |
| `i_trns.png`                              | Gray with 16 bits, one color is transparent                 |
| `icc_profile.png`                         | A color profile                                             |
| `l_trns.png`                              | Gray with 8 bits, one color is transparent                  |
| `mode_16bit.png`                          | An animation with 16 bits                                   |
| `mode_grayscale_alpha.png`                | An animation, gray with alpha                               |
| `mode_palette.png`                        | An animation with a palette                                 |
| `mode_palette_alpha.png`                  | An animation with a palette and alpha                       |
| `p_16.png`                                | Stripes of few colors                                       |
| `p_trns_single.png`                       | A palette with one transparent color                        |
| `padded_idat.png`                         | More data than pixels                                       |
| `pillow-logo.png`                         | The logo of Pillow, with a color profile and XMP data       |
| `png_decompression_dos.png`               | A compressed text that takes much more memory than the file |
| `rgb_trns.png`                            | RGB, one color is transparent                               |
| `sequence_gap.png`                        | An animation, a chunk has the wrong number                  |
| `sequence_reorder.png`                    | An animation, two chunks have each other's number           |
| `single_frame_default.png`                | An animation with a single picture                          |
| `split_fdat.png`                          | An animation, the pixels of a frame are in two chunks       |
| `syntax_num_frames_high.png`              | An animation with fewer frames than it says                 |
| `test_text.png`                           | A line of Arabic text                                       |
| `tiff_16bit_RGB_target.png`               | A photo                                                     |
| `uncompressed_la.png`                     | Gray with alpha                                             |
| `unknown_compression_method.png`          | A color profile with a compression that PNG does not define |
| `xmp_tags_orientation_exiftool.png`       | XMP data with an orientation                                |

## Where They Are Used

`lib/std/png_test.met` reads them with `std.png`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums of the frames in the test were made with FFmpeg. Pillow itself
returns something else for frames with partial alpha.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`f34db3e58d77755d15f5b88ea15b45c5520427dc`, from the folders `Tests/images`,
`Tests/images/apng` and `docs/resources`. They are unchanged. The license is in
`LICENSE`.
