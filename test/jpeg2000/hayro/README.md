# hayro Samples

These JPEG 2000 images are test files of hayro-jpeg2000, the decoder of the PDF
renderer hayro. Almost all of them show the same small picture, and each one
needs another feature of the format. So most of them have the same checksum.

| Files                     | What they hold                                          |
| ------------------------- | ------------------------------------------------------- |
| `code_blocks_*`           | The styles of the blocks                                |
| `codestream_*`            | Sizes, positions, tiles, levels, bits and components    |
| `errors_*`, `malformed_*` | Values that are not allowed                             |
| `jp2_*`                   | YCbCr and alpha                                         |
| `mct_*`                   | Colors that are mixed to brightness and two differences |
| `packets_*`               | Orders, layers, markers and headers of the packets      |
| `palette_*`               | Images with a palette                                   |
| `quantization_*`          | Lossy images                                            |
| `roi_*`                   | A region with a higher quality                          |
| `tile_parts_*`            | Tiles in several parts, and files that are cut off      |
| `wavelet_*`               | An image that starts in the middle of a precinct        |

## Where They Are Used

`lib/std/jpeg2000_test.met` reads them with `std.jpeg2000`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from `hayro-jpeg2000/tests/streams` of
https://github.com/LaurenzV/hayro at the commit
`dc59f7e0e688eabb51dc659efdd70f8f140677b8`, unchanged. The checksums in the test
were compared with the pictures in `hayro-jpeg2000/tests/references`.

hayro has two licenses to choose from. `LICENSE-APACHE` and `LICENSE-MIT` are
its license files at the same commit.
