# Protocol Buffers Tests

The tests generate Metall modules from the `.proto` files in these folders, run
them and compare the result with `protoc` if it is installed.
`protobuf_generate_test.met` uses `features/`, and `protobuf_test.met` uses the
other folders.

| Folder           | Content                                                    |
| ---------------- | ---------------------------------------------------------- |
| `google/`        | Files that Google ships with `protoc` 37.0, unchanged.     |
| `not_supported/` | `struct.proto` of Google. Its messages contain themselves. |
| `cling_sync/`    | The formats of cling-sync, `lib/` and `workspace/`.        |
| `imports/`       | Files written for this test. They import each other.       |
| `features/`      | One file with every kind of field, enum and name.          |
| `gen/`           | The generated modules. The tests keep them up to date.     |

`LICENSE` is the license of Google's files.
