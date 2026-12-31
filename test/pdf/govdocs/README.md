# Documents of the US Government

These PDF files are documents that federal agencies of the United States have
published. They show what the programs of that time wrote.

| File         | What it holds                                                                           | Program             |
| ------------ | --------------------------------------------------------------------------------------- | ------------------- |
| `000013.pdf` | Federal Register of March 14, 2003, notices of the National Park Service, three columns | Acrobat Distiller 4 |
| `000020.pdf` | Federal Mine Safety and Health Review Commission, decision of February 23, 1993, typed  | Acrobat PDFWriter 4 |
| `806141.pdf` | Comptroller of the Currency, Interpretive Letter 1045 of December 5, 2005, footnotes    | Acrobat Distiller 6 |
| `806277.pdf` | Congressional Budget Office, cost estimate for S. 1046 of September 12, 2007, a table   | Acrobat Distiller 7 |

A Markdown file next to a PDF is the text that `std.pdf` has to return for it.
Its pages are separated by `<!-- next page -->`.

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.
The suite `pdf: todo` has the files whose text is still wrong.

## Revision

The files are from GovDocs1, a collection of files from web sites of the US
government, https://digitalcorpora.org/corpora/file-corpora/files/. They are
unchanged and have the name that they have there.

A work of the United States Government has no copyright in the United States
(17 U.S.C. 105). All four files were written by federal employees as part of
their duties.
