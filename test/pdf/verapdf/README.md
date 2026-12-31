# veraPDF Samples

These PDF files are from the test corpus of veraPDF, a program that checks if a
file is PDF/A.

| File              | What it holds                   |
| ----------------- | ------------------------------- |
| `actual-text.pdf` | A text that replaces the glyphs |
| `cid-type0c.pdf`  | A Type 0 font with CFF glyphs   |
| `mm-type1.pdf`    | A multiple master font          |
| `truetype.pdf`    | A TrueType font                 |

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.

## Revision

The files are from https://github.com/veraPDF/veraPDF-corpus at the commit
`bb75f4f0073d9350dfd058c0162a367e6fadf25e`, unchanged. They have shorter names
here:

| File              | Name in the corpus                                                                                                               |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `actual-text.pdf` | `PDF_A-1a/6.3 Fonts/6.3.8 Unicode character maps/veraPDF test suite 6-3-8-t01-pass-f.pdf`                                        |
| `cid-type0c.pdf`  | `PDF_A-2b/6.2 Graphics/6.2.11 Fonts/6.2.11.4 Embedding/6.2.11.4.2 Subset embedding/veraPDF test suite 6-2-11-4-2-t02-pass-a.pdf` |
| `mm-type1.pdf`    | `PDF_A-2b/6.2 Graphics/6.2.11 Fonts/6.2.11.4 Embedding/6.2.11.4.1 General/veraPDF test suite 6-2-11-4-1-t01-fail-b.pdf`          |
| `truetype.pdf`    | `PDF_A-2b/6.2 Graphics/6.2.11 Fonts/6.2.11.4 Embedding/6.2.11.4.1 General/veraPDF test suite 6-2-11-4-1-t01-fail-c.pdf`          |

The corpus has no license file. Its README says that it is licensed under the
Creative Commons Attribution 4.0 International license (CC BY 4.0),
https://creativecommons.org/licenses/by/4.0/.
