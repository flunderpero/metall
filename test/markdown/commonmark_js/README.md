# commonmark.js Regression Examples

`regression.json` holds 49 inputs that commonmark.js once got wrong.
commonmark.js is the reference parser for CommonMark, written in JavaScript.
Each example is a piece of Markdown and the HTML it stands for.

## Where They Are Used

`lib/std/markdown_test.met` runs them against `std.markdown`. It is part of
`just test-lib`. The examples are skipped on wasm, which cannot read the file.

The test excludes some examples. The reasons are next to their numbers in the
test.

## Revision

The examples come from `test/regression.txt` of
https://github.com/commonmark/commonmark.js at the commit
`5698703660e3b56e568687a260529abcdaf6731c`.

The JSON has the form of `test/markdown/commonmark/spec.json`. It holds what
`test/spec_tests.py --dump-tests` of cmark writes for the source file.

`LICENSE` is the license file of that commit.
