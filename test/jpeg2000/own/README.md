# Own Samples

These JPEG 2000 images were made for the tests. They come from the encoders
that most people use today.

| File                    | What it holds                                  | Made with        |
| ----------------------- | ---------------------------------------------- | ---------------- |
| `apple.jp2`             | Lossy                                          | sips, macOS 27.2 |
| `column-lossy.j2k`      | A single column at an odd position             | OpenJPEG 2.5.4   |
| `ffmpeg.jp2`            | Lossy, YCbCr with half the size                | FFmpeg 9.1       |
| `jasper.jp2`            | Lossy                                          | JasPer 4.3.0     |
| `openjpeg-layers.jp2`   | Lossy, three layers, markers at all packets    | OpenJPEG 2.5.4   |
| `openjpeg-lossless.jp2` | The original photo                             | OpenJPEG 2.5.4   |
| `openjph.j2c`           | High-Throughput JPEG 2000, not supported       | OpenJPH 0.33.0   |
| `order-*.j2k`           | The five orders of the packets, with 4 tiles   | OpenJPEG 2.5.4   |
| `precinct-middle.j2k`   | A tile that starts in the middle of a precinct | OpenJPEG 2.5.4   |

## Where They Are Used

`lib/std/jpeg2000_test.met` reads them with `std.jpeg2000`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## How They Are Made

The photo is `benchmarks/lang_comp/jpeg/photo.jpg`. It is picture 23 of the
Kodak Lossless True Color Image Suite, which Kodak released for unrestricted
use. `photo.ppm` and the other files are parts of it.

```
magick photo.jpg -crop 96x64+430+140 +repage photo.ppm
magick photo.ppm photo.png
magick photo.ppm -crop 48x40+20+12 +repage small.ppm
magick photo.ppm -crop 32x32+30+20 +repage square.ppm
magick photo.ppm -crop 16x16+40+20 +repage tiny.ppm
magick photo.ppm -crop 1x64+40+0 +repage column.ppm

sips -s format jp2 -s formatOptions 60 photo.png --out apple.jp2
opj_compress -i column.ppm -o column-lossy.j2k -I -r 1 -n 2 -d 1,0
ffmpeg -i photo.ppm -vf scale=out_range=full:out_color_matrix=bt601,format=yuv420p \
    -color_range pc -c:v jpeg2000 -q:v 4 -bitexact ffmpeg.jp2
jasper --input photo.ppm --output jasper.jp2 --output-format jp2 \
    --output-option mode=real --output-option rate=0.15
opj_compress -i photo.ppm -o openjpeg-layers.jp2 -r 24,12,6 -I -SOP -EPH -c '[64,64]' -b 32,32
opj_compress -i photo.ppm -o openjpeg-lossless.jp2
ojph_compress -i tiny.ppm -o openjph.j2c -reversible true
opj_compress -i small.ppm -o order-lrcp.j2k -p LRCP -n 4 -r 8,3,1 -c '[32,16],[16,32]' \
    -b 16,16 -d 5,3 -T 2,1 -t 37,29
opj_compress -i square.ppm -o precinct-middle.j2k -p PCRL -n 3 -d 16,16 -c '[32,32],[8,8]' -b 8,8
```

The other orders are made with `RLCP`, `RPCL`, `PCRL` and `CPRL`.

OpenJPEG writes the values of a single lossy column at an odd position with half
their size. So `column-lossy.j2k` does not look like the photo, and every decoder
shows the same wrong colors.
