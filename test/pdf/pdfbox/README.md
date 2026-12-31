# PDFBox Samples

These PDF files are test files of Apache PDFBox, a PDF library for Java.

| File                                     | What it holds                                            |
| ---------------------------------------- | -------------------------------------------------------- |
| `BidiSample.pdf`                         | Arabic and Latin text next to each other                 |
| `GlyphLayoutDIN91379.pdf`                | All letters of DIN 91379, many with an accent of its own |
| `PDFBOX-2984-rotations.pdf`              | Text and pages that are turned                           |
| `PDFBOX-6249-cns1-nonembedded-latin.pdf` | Chinese without an embedded font                         |
| `PasswordSample-128bit.pdf`              | RC4 with 128 bits, passwords `user` and `owner`          |
| `PasswordSample-256bit.pdf`              | AES with 256 bits, passwords `user` and `owner`          |
| `PasswordSample-40bit.pdf`               | RC4 with 40 bits, passwords `user` and `owner`           |
| `rotation.pdf`                           | A page in landscape                                      |
| `with_outline.pdf`                       | Headings of three sizes                                  |

A Markdown file next to a PDF is the text that `std.pdf` has to return for it.
Its pages are separated by `<!-- next page -->`.
`rotations.md` belongs to `PDFBOX-2984-rotations.pdf`.

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.
The suite `pdf: todo` has the files whose text is still wrong.

## Revision

The files are from https://github.com/apache/pdfbox at the commit
`18b106af8df0e452425b668a59582753926dcbcd`, unchanged.
`GlyphLayoutDIN91379.pdf` is from `pdfbox-layout-awt`, and the others are from
`pdfbox/src/test/resources`.

`LICENSE.txt` and `NOTICE.txt` are the files of the repository at the same commit.
