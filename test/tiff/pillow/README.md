# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                                                 | What it holds                                       |
| ---------------------------------------------------- | --------------------------------------------------- |
| `16bit.MM.deflate.tif`                               | Gray with 16 bits, the high byte first, Deflate     |
| `16bit.s.tif`                                        | Not supported, the numbers have a sign              |
| `child_ifd_jpeg.tiff`                                | One pixel, a tag has a small image as a JPEG file   |
| `crash-86214e58da443d2b80820cff9677a38a33dcbbca.tif` | Damaged tiles with JPEG                             |
| `crash-f46f5b2f43c370fe65706c11449f567ecc345e74.tif` | Damaged strips with JPEG                            |
| `g4-fillorder-test.tif`                              | A group 4 fax, the lowest bit of a byte comes first |
| `g4_orientation_5.tif`                               | A group 4 fax that is turned and mirrored           |
| `hopper_webp.tif`                                    | Not supported, the compression is WebP              |
| `libtiff_segfault.tif`                               | Damaged, it asks for a huge image                   |
| `multipage-lastframe.tif`                            | One page with a palette of 2 colors                 |
| `multipage_multiple_frame_loop.tiff`                 | The second page says that the first one follows     |
| `multipage_out_of_order.tiff`                        | Three pages, their order in the file is another one |
| `multipage_single_frame_loop.tiff`                   | The page says that it follows itself                |
| `oom-225817ca0f8c663be7ab4b9e717b02c661e66834.tif`   | Damaged, the list of tags is cut off                |
| `overlapping_tag_offsets.tiff`                       | Two pages with one pixel, their tags share bytes    |
| `pil136.tiff`                                        | RGB, the colors are multiplied with alpha           |
| `seek_too_large.tif`                                 | Not supported, a BigTIFF file                       |
| `tiff_strip_planar_la.tif`                           | Two pixels, the alpha is in a plane of its own      |
| `tiff_wrong_bits_per_sample_2.tiff`                  | RGB, but it has the depths of 4 numbers             |
| `uint16_1_4660.tif`                                  | Gray with 16 bits, all pixels are the same          |

## Where They Are Used

`lib/std/tiff_test.met` reads them with `std.tiff`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from the pixels that Pillow 12.3.0 decodes. The one
of `pil136.tiff` is from ImageMagick, because Pillow does not round when it
divides the colors by alpha. The two pixels of `tiff_strip_planar_la.tif` were
read from the file by hand.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folder `Tests/images`. They
are unchanged. The license is in `LICENSE`.
