# cmark Regression Examples

`regression.json` holds 36 inputs that cmark once got wrong. cmark is the
reference parser for CommonMark, written in C. Each example is a piece of
Markdown and the HTML it stands for.

## Where They Are Used

`lib/std/markdown_test.met` runs them against `std.markdown`. It is part of
`just test-lib`. The examples are skipped on wasm, which cannot read the file.

The test excludes some examples. The reasons are next to their numbers in the
test.

## Revision

The examples come from `test/regression.txt` of
https://github.com/commonmark/cmark at the commit
`67e04302ad37a169f76fc2460ad54ccf6577f85f`.

The JSON has the form of `test/markdown/commonmark/spec.json`. It holds what
`test/spec_tests.py --dump-tests` of cmark writes for the source file.

`LICENSE` is the file `COPYING` of that commit.
