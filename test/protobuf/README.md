# Protocol Buffers Tests

`protobuf_test.met` generates Metall modules from the `.proto` files in these
folders, runs them and compares the result with `protoc` if it is installed.

| Folder           | Content                                                    |
| ---------------- | ---------------------------------------------------------- |
| `google/`        | Files that Google ships with `protoc` 37.0, unchanged.     |
| `not_supported/` | `struct.proto` of Google. Its messages contain themselves. |
| `cling_sync/`    | The formats of cling-sync, `lib/` and `workspace/`.        |
| `imports/`       | Files written for this test. They import each other.       |
| `gen/`           | The generated modules. The test keeps them up to date.     |

`LICENSE` is the license of Google's files.
