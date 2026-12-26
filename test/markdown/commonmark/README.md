# CommonMark Examples

`spec.json` holds the 652 examples of the CommonMark spec, version 0.31.2.
Each one is a piece of Markdown and the HTML it stands for.

## Where They Are Used

`lib/std/markdown_test.met` runs them against `std.markdown`. It is part of
`just test-lib`. The examples are skipped on wasm, which cannot read the file.

The test excludes a few examples because `std.markdown` deviates from the
standard on purpose. The reasons are next to their numbers in the test.

## Revision

The file is https://spec.commonmark.org/0.31.2/spec.json, unchanged.

`LICENSE` is the license file of https://github.com/commonmark/commonmark-spec
at the tag `0.31.2`. The examples are part of the spec, which is
Copyright (C) 2014-16 John MacFarlane and released under CC-BY-SA 4.0.
