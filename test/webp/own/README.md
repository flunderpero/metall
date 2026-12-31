# Own Samples

These WebP files were made for the tests. Together they use every feature of
the format that `cwebp`, libvpx, `webpmux` and Pillow can write.

| File                     | What it holds                                         | Made with      |
| ------------------------ | ----------------------------------------------------- | -------------- |
| `quality-*.webp`         | A lossy photo with the lowest to the highest quality  | `cwebp` 1.6    |
| `*filter*.webp`          | A lossy photo with each kind and strength of filter   | `cwebp` 1.6    |
| `one-segment.webp`       | A lossy photo with one quality for all blocks         | `cwebp` 1.6    |
| `size-*.webp`            | Lossy images that do not fill their last blocks       | `cwebp` 1.6    |
| `libvpx*.webp`           | The first frame of a VP8 video                        | FFmpeg, libvpx |
| `libvpx-8-parts.webp`    | The rows of blocks take turns between 8 parts         | FFmpeg, libvpx |
| `libvpx-segments.webp`   | Segments that change the quality instead of having it | FFmpeg, libvpx |
| `alpha*.webp`            | Lossy photos with every way to store the alpha        | `cwebp` 1.6    |
| `lossless*.webp`         | Lossless photos with every transform                  | `cwebp` 1.6    |
| `lossless-*-colors.webp` | Palettes with 1, 2, 4 and 8 bits, and one color       | `cwebp` 1.6    |
| `metadata.webp`          | EXIF data, a color profile and XMP data               | Pillow 12.3.0  |
| `animation.webp`         | Four frames, lossy and lossless                       | `webpmux` 1.6  |

## Where They Are Used

`lib/std/webp_test.met` reads them with `std.webp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test were made with `dwebp` 1.6 from the RGBA pixels that
it decodes. The ones of the frames were made with Pillow, which uses libwebp.

## How They Are Made

`python3 make.py` makes all of them from
`benchmarks/lang_comp/jpeg/photo.jpg`. Other versions of the programs can write
other files, so the checksums in the test have to be made again then.
