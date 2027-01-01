# Own Samples

These PNM files were made for the tests. They hold the same small photo in
every kind of the format that Netpbm, ImageMagick and FFmpeg write.

| File                      | What it holds                           | Made with     |
| ------------------------- | --------------------------------------- | ------------- |
| `ffmpeg.pbm`              | Black and white                         | FFmpeg 9.1    |
| `ffmpeg-16.*`             | Gray and colors with 16 bits            | FFmpeg 9.1    |
| `imagemagick.pbm`         | Black and white                         | ImageMagick 7 |
| `imagemagick-comment.ppm` | Colors, a comment looks like a size     | ImageMagick 7 |
| `imagemagick-text.*`      | Text, black and white or gray           | ImageMagick 7 |
| `imagemagick-text-16.ppm` | Text with colors and 16 bits            | ImageMagick 7 |
| `netpbm.pbm`              | Black and white                         | Netpbm 10.86  |
| `netpbm-max-*`            | The largest value is 31, 100 or 1023    | Netpbm 10.86  |
| `netpbm-text.pbm`         | Text without spaces between the pixels  | Netpbm 10.86  |
| `netpbm-text-max-*`       | The same as `netpbm-max-*`, but as text | Netpbm 10.86  |

## Where They Are Used

`lib/std/pnm_test.met` reads them with `std.pnm`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with Netpbm 10.86, from the pixels that
`pamdepth` writes with a largest value of 255 or 65535.

## How They Are Made

`python3 make.py` makes all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. Other versions of the programs can write
other files, so the checksums in the test have to be made again then.
