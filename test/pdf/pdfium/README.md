# PDFium Samples

These PDF files are test files of PDFium, the PDF reader of Chrome.

| File                           | What it holds                                  |
| ------------------------------ | ---------------------------------------------- |
| `arabic.pdf`                   | Arabic                                         |
| `bigtable_mini.pdf`            | A Type 1C font from a scientific paper         |
| `bug_642.pdf`                  | A Type 3 font                                  |
| `bug_757705.pdf`               | Objects in streams                             |
| `bug_781804.pdf`               | A Type 0 font with CFF glyphs                  |
| `cropped_text.pdf`             | Text that a crop box cuts off                  |
| `encrypted.pdf`                | AES with 128 bits, passwords `1234` and `5678` |
| `encrypted_hello_world_r2.pdf` | RC4 with 40 bits, passwords `hôtel` and `âge`  |
| `encrypted_hello_world_r3.pdf` | RC4 with 128 bits, passwords `hôtel` and `âge` |
| `encrypted_hello_world_r5.pdf` | AES with 256 bits, passwords `hôtel` and `âge` |
| `encrypted_hello_world_r6.pdf` | AES with 256 bits, passwords `hôtel` and `âge` |
| `latin_extended.pdf`           | The letters of Latin Extended-A and B          |
| `vertical_text.pdf`            | Vertical lines with gaps between the letters   |

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from `testing/resources` of
https://pdfium.googlesource.com/pdfium at the commit
`eb6d9f29be15dc121c89314b6b408a8e0ff760ab`, unchanged.

`LICENSE` is the license file of PDFium at the same commit.
