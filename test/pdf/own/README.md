# Own Samples

These PDF files were made for the tests. They show what the programs write that
most people use today.

| File                 | What it holds                               | Made with                       |
| -------------------- | ------------------------------------------- | ------------------------------- |
| `chrome-article.pdf` | Two columns, a footnote, a list and code    | Chrome 159, from `article.html` |
| `chrome-invoice.pdf` | A German invoice with a table and a link    | Chrome 159, from `invoice.html` |
| `chrome-offer.pdf`   | A table whose cells have several lines      | Chrome 159, from `offer.html`   |
| `chrome-report.pdf`  | Two columns with a short heading below them | Chrome 159, from `report.html`  |
| `macos-letter.pdf`   | A French letter                             | macOS 27.2, from `quartz.js`    |

A Markdown file next to a PDF is the text that `std.pdf` has to return for it.
Its pages are separated by `<!-- next page -->`.

## Where They Are Used

`lib/std/pdf_test.met` reads them with `std.pdf`. It is part of
`just test-lib`. The samples are skipped on wasm, which cannot read the files.
The suite `pdf: todo` has the files whose text is still wrong.

## How They Are Made

```
chrome --headless --no-pdf-header-footer --print-to-pdf=chrome-article.pdf article.html
osascript -l JavaScript quartz.js macos-letter.pdf
```

The fonts are Open Sans and JetBrains Mono. Both have the SIL Open Font License,
which allows a document to embed them.
