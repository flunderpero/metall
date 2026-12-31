# pypdf Samples

These PDF files are from the sample files of pypdf, a PDF library for Python.
They were made for tests with many different programs.

| File                              | What it holds                                           |
| --------------------------------- | ------------------------------------------------------- |
| `annotated_pdf.pdf`               | Text with annotations from FPDF                         |
| `crazyones-pdfa.pdf`              | PDF/A from LaTeX with headings                          |
| `google-doc-document.pdf`         | A table with merged cells from Google Docs              |
| `grayscale-image.pdf`             | A page that is an image with a palette                  |
| `habibi.pdf`                      | A line with an Arabic and a Latin word                  |
| `imagemagick-ASCII85Decode.pdf`   | A page that is an image in ASCII85                      |
| `imagemagick-CCITTFaxDecode.pdf`  | The same image as fax data                              |
| `imagemagick-images.pdf`          | The same image with several filters and as JPEG         |
| `imagemagick-lzw.pdf`             | The same image as LZW                                   |
| `libre-office-link.pdf`           | A link from LibreOffice                                 |
| `libre-office-writer.pdf`         | A long paragraph from LibreOffice                       |
| `libreoffice-form.pdf`            | A form whose fields the reader has to draw              |
| `libreoffice-writer-password.pdf` | The same with RC4 and 128 bits, password `openpassword` |
| `minimal-document.pdf`            | Text from LaTeX                                         |
| `multicolumn.pdf`                 | Two columns and a table from LaTeX                      |
| `pdfkit.pdf`                      | A heading and bold text from Qt                         |
| `pdflatex-4-pages.pdf`            | Four pages of text from LaTeX                           |
| `pdflatex-outline.pdf`            | A table of contents and headings from LaTeX             |
| `reportlab-overlay.pdf`           | A page from ReportLab on top of another one             |
| `tagged.pdf`                      | Three pages with tags for the structure                 |

A Markdown file next to a PDF is the text that `std.pdf` has to return for it.
Its pages are separated by `<!-- next page -->`.

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.
The suite `pdf: todo` has the files whose text is still wrong.

## Revision

The files are from https://github.com/py-pdf/sample-files at the commit
`ef81aaf7595f8662f063375a9cd5cb6671ffb295`, unchanged. `libre-office-writer.pdf`
has the name `002-trivial-libre-office-writer.pdf` there.

`LICENSE` is the license file of the repository at the same commit. The files
are released under CC-BY-SA 4.0.
