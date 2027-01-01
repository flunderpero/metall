# SerenityOS Samples

These images are test files of LibGfx, the image library of SerenityOS.

| File                              | What it holds                                     |
| --------------------------------- | ------------------------------------------------- |
| `brush-transparent-color.iff`     | A brush with 3 planes and a transparent color     |
| `gradient.iff`                    | 8 colors, compressed                              |
| `incorrect-cmap-size.iff`         | Damaged, the palette is shorter than it says      |
| `incorrect-uncompressed-size.iff` | Damaged, it says that it has 65535 x 65535 pixels |
| `missing-body-chunk.iff`          | Damaged, there are no pixels                      |
| `serenity.lbm`                    | A FORM PBM with 256 colors                        |
| `small-24bit.iff`                 | 24 planes                                         |
| `test-stencil.iff`                | 8 planes and a mask                               |
| `truncated-bmhd-chunk.iff`        | Damaged, it ends in the description of the image  |

## Where They Are Used

`lib/std/ilbm_test.met` reads them with `std.ilbm`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are of the RGBA pixels that FFmpeg 9.1 decodes.

## Revision

The files are from https://github.com/SerenityOS/serenity, commit
`5cc6cf81f6d1b51b5622bddcebe1bdbd177fa3db`, from the folder
`Tests/LibGfx/test-inputs/ilbm`. They are unchanged. The license is in
`LICENSE`.
