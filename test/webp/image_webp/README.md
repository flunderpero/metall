# image-webp Samples

These images are test files of the Rust crate `image-webp`.

| File                                 | What it holds                                        |
| ------------------------------------ | ---------------------------------------------------- |
| `color_index.webp`                   | Built by hand for a bug with palettes                |
| `dark.webp`                          | One lossy pixel                                      |
| `lossless_indexed_1bit_palette.webp` | A palette from GIMP with 1 bit per pixel             |
| `lossless_indexed_2bit_palette.webp` | A palette from GIMP with 2 bits per pixel            |
| `dispose_background.webp`            | An animation where each frame removes the one before |
| `reset_animation.webp`               | An animation that leaves a part of the image empty   |

## Where They Are Used

`lib/std/webp_test.met` reads them with `std.webp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from https://github.com/image-rs/image-webp, commit
`62b4b3a8c4a0fee4b2ccab7852cd9800acb268ad`, directories `tests/images/animated`
and `tests/images/regression`. They are unchanged. The crate has the MIT or the
Apache 2.0 license, and the MIT license is in `LICENSE-MIT`.
