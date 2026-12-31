# OCRmyPDF Samples

These PDF files are test files of OCRmyPDF, a program that adds text to scanned
pages.

| File              | What it holds                                    |
| ----------------- | ------------------------------------------------ |
| `formxobject.pdf` | A form XObject from Apache FOP                   |
| `hugemono.pdf`    | A fax page with 35000 x 35000 pixels             |
| `kcs.pdf`         | A page from a fax machine                        |
| `tagged.pdf`      | A table of contents and a table with drawn lines |

A Markdown file next to a PDF is the text that `std.pdf` has to return for it.
Its pages are separated by `<!-- next page -->`.

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.
The suite `pdf: todo` has the files whose text is still wrong.

## Revision

The files are from `tests/resources` of https://github.com/ocrmypdf/OCRmyPDF at
the commit `571c3dd000ff79ff18be26897cfbeaf1329983a0`, unchanged.

The file `REUSE.toml` of the repository names their owner, James R. Barlow, and
their license, CC-BY-SA 4.0. `LICENSE` is that license from the same commit.
