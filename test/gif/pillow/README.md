# Pillow Samples

These images are test files of Pillow, the image library that most Python
programs use.

| File                             | What it holds                                            |
| -------------------------------- | -------------------------------------------------------- |
| `background_outside_palette.gif` | The background color is not in the palette               |
| `decompression_bomb.gif`         | Damaged, the size of the frame is wrong                  |
| `decompression_bomb_extents.gif` | The second frame is 65535 pixels away from the image     |
| `dispose_bgnd.gif`               | An animation, frames get transparent                     |
| `dispose_bgnd_transparency.gif`  | The same with transparent pixels                         |
| `dispose_none.gif`               | An animation, frames stay                                |
| `dispose_prev.gif`               | An animation, frames are taken back                      |
| `dispose_prev_first_frame.gif`   | The same for the first frame                             |
| `duplicate_number_of_loops.gif`  | It says twice how often it is played                     |
| `first_frame_transparency.gif`   | Transparent pixels in the only frame                     |
| `issue_2811.gif`                 | The codes start with 10 bits, 9 would be enough          |
| `missing_background.gif`         | An animation, small frames get transparent               |
| `multiple_comments.gif`          | An animation with a comment for each frame               |
| `no_palette.gif`                 | Damaged, there is no palette                             |
| `no_palette_after_rgb.gif`       | Damaged, only the first frame has a palette              |
| `no_palette_with_background.gif` | The background color is 255, but there are only 2 colors |
| `star.gif`                       | An animation, each frame gets transparent                |
| `test_extents.gif`               | The second frame is partly outside of the image          |
| `test_extents_transparency.gif`  | Damaged, there are other bytes between the frames        |
| `text_mono.gif`                  | A line of text in 2 colors                               |
| `transparent_dispose.gif`        | An animation with transparent pixels                     |
| `zero_width.gif`                 | Damaged, the image has no width                          |

## Where They Are Used

`lib/std/gif_test.met` reads them with `std.gif`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are not from Pillow. It makes the image larger if a
later frame does not fit, and it fills a disposed area with a color. Browsers do
neither of it.

## Revision

The files are from https://github.com/python-pillow/Pillow, commit
`348a2eef5b5d4e77770ed74f363ff81fc2ee1341`, from the folders `Tests/images`
and `Tests/images/avif`. They are unchanged. The license is in `LICENSE`.
