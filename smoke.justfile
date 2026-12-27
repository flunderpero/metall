default_targets := "darwin/aarch64 darwin/x86_64 linux/aarch64 linux/x86_64 wasm32 wasm64"
default_filter := "print_str"

# Run E2E cases on the given targets.
all filter=default_filter *targets:
    #!/usr/bin/env bash
    set -uo pipefail
    host="$(go env GOOS)/$(go env GOARCH)"
    host="${host/arm64/aarch64}"
    host="${host/amd64/x86_64}"
    if [ "$host" != darwin/aarch64 ]; then
        echo "smoke needs a darwin/aarch64 host, this is $host"
        exit 1
    fi
    targets="{{targets}}"
    [ -n "$targets" ] || targets="{{default_targets}}"
    failed=()
    for target in $targets; do
        case "$target" in
            darwin/aarch64) cmd=(just -f smoke.justfile _run native "{{filter}}") ;;
            darwin/x86_64) cmd=(just darwin-x86_64 -f smoke.justfile _run native "{{filter}}") ;;
            linux/aarch64) cmd=(just linux-aarch64 run -f smoke.justfile _run native "{{filter}}") ;;
            linux/x86_64) cmd=(just linux-x86_64 run -f smoke.justfile _run native "{{filter}}") ;;
            wasm32|wasm64) cmd=(just -f smoke.justfile _run "$target" "{{filter}}") ;;
            *)
                echo "$target is none of: {{default_targets}}"
                exit 1
                ;;
        esac
        echo ">>> $target"
        if out="$("${cmd[@]}" 2>&1)" && ! grep -q "no tests to run" <<<"$out"; then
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

_run target filter:
    #!/usr/bin/env bash
    set -euo pipefail
    just llvm genflags
    METALL_E2E_TEST_TARGET={{target}} METALL_E2E_TEST_OPTLEVEL=none METALL_E2E_TEST_ASAN=off \
        go test ./metallc/internal/compiler -run "TestE2EMD/.*/.*/.*{{filter}}.*" -count 1
