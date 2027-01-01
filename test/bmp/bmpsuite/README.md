# BMP Suite Samples

These images are from BMP Suite by Jason Summers. It has a file for nearly every
variant of the format. All of them show the same picture.

| File                | What it holds                                       |
| ------------------- | --------------------------------------------------- |
| `badheadersize.bmp` | Damaged, no header has this size                    |
| `badrle4bis.bmp`    | Damaged, the compressed pixels leave the image      |
| `badwidth.bmp`      | Damaged, the width is negative                      |
| `pal1bg.bmp`        | 1 bit, the colors are not black and white           |
| `pal1huffmsb.bmp`   | 1 bit with Huffman codes, this is not supported     |
| `pal1p1.bmp`        | 1 bit, the palette has only one color               |
| `pal2color.bmp`     | 2 bits                                              |
| `pal4.bmp`          | 4 bits                                              |
| `pal4rle.bmp`       | 4 bits, compressed                                  |
| `pal4rlecut.bmp`    | 4 bits, the compressed rows end too early           |
| `pal4rletrns.bmp`   | 4 bits, the compressed image leaves out pixels      |
| `pal8badindex.bmp`  | 8 bits, some colors are not in the palette          |
| `pal8nonsquare.bmp` | 8 bits, the pixels are not square                   |
| `pal8os2sp.bmp`     | 8 bits, the first header with fewer than 256 colors |
| `pal8os2v2-16.bmp`  | 8 bits, the short header of OS/2                    |
| `pal8rle.bmp`       | 8 bits, compressed                                  |
| `pal8rletrns.bmp`   | 8 bits, the compressed image leaves out pixels      |
| `pal8topdown.bmp`   | 8 bits, the first row is at the top                 |
| `pal8v5.bmp`        | 8 bits, the longest header                          |
| `rgb16-231.bmp`     | 16 bits, only 6 of them are used                    |
| `rgb24jpeg.bmp`     | A JPEG file inside, this is not supported           |
| `rgb24png.bmp`      | A PNG file inside, this is not supported            |
| `rgba32h56.bmp`     | 32 bits with alpha, a header of 56 bytes            |
| `rletopdown.bmp`    | 8 bits, compressed, the first row is at the top     |
| `shortfile.bmp`     | Damaged, the pixels are cut off                     |

## Where They Are Used

`lib/std/bmp_test.met` reads them with `std.bmp`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

The checksums in the test are from the PNG files that BMP Suite has for each
image in its folder `html`. For pixels that are left out they are from the
variants where these pixels are transparent. `pal8badindex.bmp` and
`rletopdown.bmp` have no such PNG file, so their checksums are from Pillow. The
one of `shortfile.bmp` is from the PNG file for `pal1.bmp`. The pixels that the
file does not have are black there.

## Revision

The files are from version 2.8,
https://entropymine.com/jason/bmpsuite/releases/bmpsuite-2.8.zip, from the
folders `g`, `q` and `b`. They are unchanged.

The images are in the public domain, except for color profiles inside of them.
None of these files has one. This is in `readme.txt`, which also has the license
of the program that makes the files. The program is not here.
