# The justfile of the compiler under test. go.justfile hands its own name on.
main := env("METALL_JUSTFILE", "justfile")

default_targets := "darwin/aarch64 darwin/x86_64 linux/aarch64 linux/x86_64 wasm32 wasm64"
default_filter := "print_str"

# Run E2E cases on the given targets.
all filter=default_filter *targets:
    #!/usr/bin/env bash
    set -uo pipefail
    host="$(uname -sm)"
    if [ "$host" != "Darwin arm64" ]; then
        echo "smoke needs a darwin/aarch64 host, this is $host"
        exit 1
    fi
    targets="{{targets}}"
    [ -n "$targets" ] || targets="{{default_targets}}"
    failed=()
    for target in $targets; do
        case "$target" in
            darwin/aarch64) cmd=(just -f {{main}} _smoke-case native "{{filter}}") ;;
            darwin/x86_64) cmd=(just -f {{main}} darwin-x86_64 _smoke-case native "{{filter}}") ;;
            linux/aarch64) cmd=(just -f {{main}} linux-aarch64 run _smoke-case native "{{filter}}") ;;
            linux/x86_64) cmd=(just -f {{main}} linux-x86_64 run _smoke-case native "{{filter}}") ;;
            wasm32|wasm64) cmd=(just -f {{main}} _smoke-case "$target" "{{filter}}") ;;
            *)
                echo "$target is none of: {{default_targets}}"
                exit 1
                ;;
        esac
        echo ">>> $target"
        if out="$("${cmd[@]}" 2>&1)"; then
            continue
        fi
        echo "$out"
        failed+=("$target")
    done
    if [ ${#failed[@]} -ne 0 ]; then
        echo "FAILED: ${failed[*]}"
        exit 1
    fi
    echo "All targets ran successfully"
