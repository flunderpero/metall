# image-gif Samples

These images are test files of image-gif, the GIF library that most Rust
programs use.

| File                                 | What it holds                                  |
| ------------------------------------ | ---------------------------------------------- |
| `2x2.gif`                            | 2 by 2 pixels                                  |
| `alpha_gif_a.gif`                    | Transparent pixels                             |
| `anim-gr.gif`                        | An animation, a frame is shown for 100 seconds |
| `beacon.gif`                         | An animation with 6 by 6 pixels                |
| `beacon_icc.gif`                     | The same with a color profile                  |
| `beacon_xmp.gif`                     | The same with XMP data                         |
| `issue-101-infinite-empty-loop.gif`  | Damaged, it ends in a frame                    |
| `issue-117-out-of-range.gif`         | Damaged, there is no palette                   |
| `issue-208-block-type.gif`           | A block that GIF does not define               |
| `issue-209-extension-block-type.gif` | The same with 1 pixel                          |
| `issue-96-small-codesize-2.gif`      | Damaged, it ends in a frame                    |
| `issue-96-small-codesize.gif`        | Damaged, there is no palette                   |
| `sample_1.gif`                       | 10 by 10 pixels                                |
| `set_hsts.gif`                       | 1 transparent pixel, as web pages use it       |

## Where They Are Used

`lib/std/gif_test.met` reads them with `std.gif`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from https://github.com/image-rs/image-gif, commit
`a5f89ddc2b29424334244c97456b4a26e208aa7d`, from the folders `tests/samples`,
`tests/regression`, `tests/crashtest` and `tests/stall`. They are unchanged. The
licenses are in `LICENSE-MIT` and `LICENSE-APACHE`.
