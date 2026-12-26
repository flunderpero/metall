# cmark-gfm Examples

These files hold examples from cmark-gfm, the Markdown parser of GitHub. Each
one is a piece of Markdown and the HTML it stands for.

| File              | Examples | What it holds                                      |
| ----------------- | -------- | -------------------------------------------------- |
| `spec.json`       | 24       | The examples of the GFM spec for the extensions    |
| `extensions.json` | 30       | More examples for the extensions                   |
| `regression.json` | 26       | Inputs that cmark-gfm once got wrong               |

The extensions are tables, task lists, strikethrough, links without angle
brackets and the filter for tags like `<script>`.

The GFM spec has 648 more examples. They are the examples of CommonMark 0.29.
`test/markdown/commonmark/spec.json` holds a newer version of them, so they
are left out here.

## Where They Are Used

`lib/std/markdown_test.met` runs them against `std.markdown`. It is part of
`just test-lib`. The examples are skipped on wasm, which cannot read the files.

The test excludes some examples. The reasons are next to their numbers in the
test.

## Revision

The examples come from https://github.com/github/cmark-gfm at the commit
`7fe8904ee31fa24b772ae565c4908b1394850de6`.

| File              | Source                |
| ----------------- | --------------------- |
| `spec.json`       | `test/spec.txt`       |
| `extensions.json` | `test/extensions.txt` |
| `regression.json` | `test/regression.txt` |

The JSON has the form of `test/markdown/commonmark/spec.json`. It holds what
`test/spec_tests.py --dump-tests` of cmark-gfm writes for the source file,
with two differences:

- `spec.json` holds only the examples that need an extension.
- The two task list examples of the spec are kept. cmark-gfm marks them as
  `disabled` and does not dump them.

`extensions` lists the extensions that cmark-gfm turns on for an example.

`LICENSE` is the file `COPYING` of that commit. The spec and the extension
examples are released under CC-BY-SA 4.0, as their file headers say.
