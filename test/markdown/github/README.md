# Cases Checked Against GitHub

`cases.json` holds 495 pieces of Markdown and the HTML that `std.markdown`
writes for them. Each case was checked against GitHub. GitHub turns the
Markdown into the same HTML.

| Section       | Cases |
| ------------- | ----- |
| Bare urls     | 192   |
| Strikethrough | 67    |
| Tables        | 123   |
| Task lists    | 54    |
| Lists         | 22    |
| Quotes        | 2     |
| Code          | 3     |
| HTML          | 10    |
| Links         | 21    |
| Emphasis      | 1     |

The cases are short inputs for the parts of GitHub Flavored Markdown that the
other suites under `test/markdown/` cover with few examples. The section
"Lists" holds list items that start with a blank line, and tabs after a marker.

The cases from number 449 on are of another kind. Each of them is the
smallest input for one rule of the parser that no other example needed. They
were found by deleting one statement or one condition of the parser at a time.
A deletion that no test noticed showed such a rule.

## Where They Are Used

`lib/std/markdown_test.met` runs them against `std.markdown`. It is part of
`just test-lib`. The cases are skipped on wasm, which cannot read the file.

## How They Were Made

The inputs were written for this suite. They are not taken from GitHub.

GitHub's answer is what `POST /markdown` of its REST API returned on
2026-12-24, and on 2026-12-25 for the cases from number 449 on. The mode was
`markdown`, and `gfm` for the task lists, because only that mode writes
checkboxes.

GitHub adds markup that a Markdown parser does not write. The comparison
ignored it:

- attributes other than `href`, `src`, `alt`, `title`, `align`, `start` and
  `checked`
- the anchor link in a heading and the link around an image
- the elements around a heading, a table or a code block
- the elements inside a code block
- the amount of white space outside of code blocks

A case is in the file only if GitHub's HTML was the same as ours after that.
The JSON has the form of `test/markdown/commonmark/spec.json`, without the
line numbers.
