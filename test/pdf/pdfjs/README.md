# pdf.js Samples

These PDF files are test files of pdf.js, the PDF reader of Firefox. Each one
is a small file that needs something special.

| File                          | What it holds                                      |
| ----------------------------- | -------------------------------------------------- |
| `90ms_rksj_h_sample.pdf`      | Japanese in Shift JIS                              |
| `helloworld-bad.pdf`          | A wrong table of objects                           |
| `issue11656.pdf`              | Hebrew                                             |
| `issue15893_reduced.pdf`      | RC4 with 128 bits, password `test`                 |
| `issue20453.pdf`              | Cyrillic                                           |
| `issue21579.pdf`              | AES with 256 bits, revision 5, password `pässwört` |
| `issue6010_2.pdf`             | AES with 256 bits, revision 6, password `æøå`      |
| `jbig2_file_header.pdf`       | A page that is a JBIG2 image                       |
| `jp2k-resetprob.pdf`          | A page that is a JPEG 2000 image                   |
| `noembed-eucjp.pdf`           | Japanese in EUC without an embedded font           |
| `noembed-identity-2.pdf`      | Japanese as glyph numbers without an embedded font |
| `poor_man_bold.pdf`           | Text that is drawn several times to look bold      |
| `pr6531_2.pdf`                | AES with 256 bits, owner password `asdfasdf`       |
| `vertical-text-selection.pdf` | Japanese in vertical lines                         |

A Markdown file next to a PDF is the text that `std.pdf` has to return for it.
Its pages are separated by `<!-- next page -->`.

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.
The suite `pdf: todo` has the files whose text is still wrong.

## Revision

The files are from `test/pdfs` of https://github.com/mozilla/pdf.js at the
commit `bfede9ba0d865d3cabd4e5778938c4864e224865`, unchanged.

`LICENSE` is the license file of pdf.js at the same commit.
