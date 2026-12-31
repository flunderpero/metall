# qpdf Samples

These PDF files are test files of qpdf, a program that changes the structure of
PDF files.

| File                     | What it holds                                            |
| ------------------------ | -------------------------------------------------------- |
| `11-pages.pdf`           | A document with 11 pages                                 |
| `V4-aes.pdf`             | AES with 128 bits, opens without a password              |
| `append-xref-loop.pdf`   | Tables of objects that refer to each other               |
| `bad6.pdf`               | A page that was updated, with a wrong place in the table |
| `bad8.pdf`               | An updated file that does not say where its table is     |
| `direct-pages.pdf`       | Pages that are no objects of their own                   |
| `enc-r6-view-master.pdf` | AES with 256 bits, passwords `view` and `master`         |
| `incremental-1.pdf`      | A file that was updated                                  |
| `page-no-content.pdf`    | A page without content                                   |
| `png-filters.pdf`        | Images with the filters of PNG                           |

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from `qpdf/qtest/qpdf` of https://github.com/qpdf/qpdf at the
commit `f09fc6833a3863f4f1a10b572b1930c527a75b00`, unchanged.
`enc-r6-view-master.pdf` has the name `enc-XI-R6,V5,U=view,O=master.pdf` there.

`LICENSE.txt` and `NOTICE.md` are the files of the repository at the same commit.
