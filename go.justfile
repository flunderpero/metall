# The recipes of the Go compiler. This file goes away with it. Every recipe
# calls the recipes of this file and not those of `justfile`:
#
#   just -f go.justfile precommit

# Build with the Go version the modules declare, whatever the machine has
# installed.
# Go's own toolchain selection only ever switches up, so a newer
# system Go silently becomes the one every recipe uses, and the linter cannot
# read its export data. Keep in step with the go line of metallc/go.mod.
export GOTOOLCHAIN := "go1.25.5"

# The justfiles beside this one call the recipes of the file that is named here.
export METALL_JUSTFILE := "go.justfile"

# The folder of the programs that the recipes build. The Linux container works
# in the same checkout as macOS, so Linux has a folder of its own.
bin := env("METALL_BIN", if os() == "macos" { ".tmp" } else { ".tmp/" + os() + "-" + arch() })

# A recipe that runs `just` again hands its folder on.
export METALL_BIN := bin

precommit:
    just -f treesitter/justfile
    just -f go.justfile llvm build
    just -f go.justfile go-mod
    just -f go.justfile fmt
    just -f go.justfile lint
    just -f go.justfile _build-metallc
    just -f go.justfile _precommit-tests
    just -f go.justfile test-compiler-speed
    just -f go.justfile examples
    just -f go.justfile benchmarks compile-check

[parallel]
_precommit-tests: (_test-with-prefix "safe" "native" "off") (_test-with-prefix "none" "wasm32" "off")

# Run `just test` and start every line of its output with the opt level and
# the target.
_test-with-prefix opt target asan:
    #!/usr/bin/env bash
    set -o pipefail
    just -f go.justfile test {{opt}} {{target}} {{asan}} 2>&1 | awk '{ print "[{{opt}} {{target}}] " $0; fflush() }'

# The text searches are the same for both compilers, so they are in `justfile`.
lint:
    go tool golangci-lint run ./metallc/...
    just -f justfile lint

fmt:
    go tool golangci-lint fmt ./metallc/...

# Run all tests.
#   opt:    none, safe, fast - see `CompilerOpts`
#   target: native, wasm32, wasm64
#   asan:   on, off - run the native E2E tests with the address sanitizer
test opt="none" target="native" asan="on": (test-go opt target asan) (test-lib opt target) (test-constant-time opt target)

# Run Go tests.
#   opt:    none, safe, fast - run the E2E tests with this opt-level, see `CompilerOpts`
#   target: native, wasm32, wasm64 - run the E2E tests for this target
#   asan:   on, off - run the native E2E tests with the address sanitizer
test-go opt="none" target="native" asan="on":
    {{ if opt != "" { "METALL_E2E_TEST_OPTLEVEL=" + opt } else { "" } }} {{ if target != "" { "METALL_E2E_TEST_TARGET=" + target } else { "" } }} METALL_E2E_TEST_ASAN={{asan}} go test ./metallc/... -count 1 -parallel ${METALL_TEST_JOBS:-{{num_cpus()}}}

# Check that no phase of the compiler is very slow or grows much faster than
# the program. Prints how long each phase takes at every opt level.
#
# The output of every run is kept in .tmp/compiler-speed. The limits only catch
# a phase that is several times too slow, so compare two files to find less.
test-compiler-speed:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p .tmp/compiler-speed
    METALL_TEST_COMPILER_SPEED=1 go test ./metallc/internal/compiler -run TestCompilerSpeed -count 1 -v \
        | tee ".tmp/compiler-speed/$(date +%Y-%m-%d_%H%M%S)_$(git rev-parse --short HEAD).txt"

# Build the compiler for the recipes that call it in a loop. `go run` checks
# every source file again on each call, which takes 0.1 s.
_build-metallc:
    mkdir -p {{bin}}
    go build -buildvcs=false -o {{bin}}/metallc-go ./metallc

# The justfiles in `examples` ask for the compiler by this name. They use `go run`.
_build-if-missing:

# Run every *_test.met in lib, test and examples.
# Half of the cores run one file each, because precommit runs two suites at the
# same time. METALL_TEST_JOBS sets another number, also for `test-go`.
#   opt: none, safe, fast - see `CompilerOpts`
test-lib opt="none" target="native": _build-metallc
    #!/usr/bin/env bash
    set -uo pipefail

    dir=$(mktemp -d)
    trap 'rm -rf "$dir"' EXIT
    # The constant time tests run under valgrind, see `test-constant-time`.
    # The backend tests link LLVM, see `test-backend` in `justfile`.
    # Only this loop prints, so the output of two files never gets mixed up.
    if find lib test examples -name '*_test.met' ! -name 'constant_time*' \
        ! -name backend_test.met | sort \
        | xargs -n 1 -P ${METALL_TEST_JOBS:-$(( ({{num_cpus()}} + 1) / 2 ))} just -f go.justfile _test-lib-file {{opt}} {{target}} "$dir" \
        | while read -r out; do cat "$out"; echo ""; done
    then
        echo "All tests passed"
    else
        echo "At least one test FAILED"
        exit 1
    fi

# Run one test file, write its output to a file in dir and print the name of
# that file.
[no-exit-message]
_test-lib-file opt target dir file:
    #!/usr/bin/env bash
    set -uo pipefail

    out="{{dir}}/$(echo "{{file}}" | tr / _)"
    case "{{target}}:$(basename "{{file}}")" in
        wasm*:thread_test.met|wasm*:wycheproof_test.met|wasm*:mdtest_test.met \
        |wasm*:mdtest_run_test.met|wasm*:host_test.met|wasm*:metallc_test.met \
        |wasm*:parse_test.met|wasm*:check_test.met|wasm*:driver_test.met \
        |wasm*:mdtest_stages_test.met|wasm*:check_export_test.met|wasm*:mono_test.met)
            echo ">>> {{file}} (skipped on {{target}})" > "$out"
            echo "$out"
            exit 0
            ;;
    esac
    # The Go compiler does not finish its lifetime analysis on the large test
    # files of the compiler in lib/metall.
    case "{{file}}" in
        lib/metall/*) export METALL_SKIP_LIFETIME=1 ;;
    esac
    echo ">>> {{file}}" > "$out"
    METALL_WASM_RUN_TEST_PANICS=1 \
        {{bin}}/metallc-go run --opt {{opt}} --target {{target}} "{{file}}" >> "$out" 2>&1
    status=$?
    echo "$out"
    if [ $status -ne 0 ] || grep -q "FAILED" "$out"; then
        exit 1
    fi

# Check that the crypto modules of lib/std do not jump on a secret or use one
# as a memory address. Only the native architecture is checked. Valgrind
# does the checking and exists for Linux only, so this is skipped on every
# other system. It is also skipped at opt none, where every `+`, `-` and `*`
# on a secret keeps its jump to a panic.
#   opt:    safe, fast - see `CompilerOpts`
#   target: native
test-constant-time opt="safe" target="native":
    #!/usr/bin/env bash
    set -uo pipefail

    dir=test/constant_time
    if [ "$(uname -s)" != "Linux" ] || [ "{{opt}}" = "none" ] || [ "{{target}}" != "native" ]; then
        echo ">>> $dir (skipped at opt {{opt}} on $(uname -s) {{target}})"
        exit 0
    fi
    if ! command -v valgrind >/dev/null; then
        echo "valgrind is not installed"
        exit 1
    fi
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    cc -O2 -fPIC -c -o "$tmp/valgrind.o" "$dir/valgrind.c" || exit 1
    failed=0
    for name in constant_time_test constant_time_fast_only_test; do
        file="$dir/$name.met"
        if [ "$name" = "constant_time_fast_only_test" ] && [ "{{opt}}" != "fast" ]; then
            echo ">>> $file (skipped at opt {{opt}})"
            echo ""
            continue
        fi
        echo ">>> $file"
        go run ./metallc/... build --opt {{opt}} -link "$tmp/valgrind.o" -o "$tmp/$name" "$file" || exit 1
        # Capture to a file, see `test-lib`. Valgrind writes its reports to a
        # log of its own. The log is shown only when a test fails, because
        # the jumps that a test expects are in it too. `--num-callers=1`
        # gives a jump one entry, whatever called the function it is in.
        # Without `--error-limit=no` valgrind stops after 1000 entries.
        valgrind --quiet --error-limit=no --num-callers=1 --show-error-list=yes --log-file="$tmp/valgrind.log" "$tmp/$name" 2>&1 | tee "$tmp/out"
        if [ "${PIPESTATUS[0]}" -ne 0 ] || grep -q "FAILED" "$tmp/out"; then
            failed=1
            cat "$tmp/valgrind.log"
        fi
        echo ""
    done
    if [ $failed -ne 0 ]; then
        echo "At least one test FAILED"
        exit 1
    fi
    echo "All tests passed"

benchmarks *args:
    just -f benchmarks/justfile {{args}}

# Run all examples/*.met (except *_macro.met).
#   opt:    none, safe, fast - see `CompilerOpts`
#   target: native, wasm32, wasm64 - run the examples for this target
examples opt="none" target="native": _build-metallc
    #!/usr/bin/env bash
    set -euo pipefail

    # Export-flavored examples have a runner paired with the .met:
    #   <name>.c   -> native: compile to .o + .h, link against the C runner.
    #   <name>.mts -> wasm:   compile to .wasm + .ts, run the TS runner via node.
    # All artifacts (.o, .h, .wasm, .ts) land next to the source in examples/.
    for file in examples/*.met; do
        if [[ "$file" == *_macro.met ]]; then continue; fi
        base="${file%.met}"
        c_file="$base.c"
        mts_file="$base.mts"
        has_runner=false
        if [ "{{target}}" = "native" ] && [ -f "$c_file" ]; then
            echo ">>> $file + $c_file ({{target}})"
            obj="$base.o"
            header="$base.h"
            bin="$(mktemp -t "$(basename "$base").XXXXXX")"
            trap 'rm -f "$bin"' EXIT
            {{bin}}/metallc-go build --opt {{opt}} -c -emit-header-file -o "$obj" "$file"
            # `export` is the user-side workflow: link the emitted .o with the
            # system C compiler, exactly as a user of the library would.
            cc_args=(-I "$(dirname "$header")" -o "$bin" "$c_file" "$obj")
            if [ "$(uname -s)" = "Darwin" ]; then
                cc_args+=(-isysroot "$(xcrun --show-sdk-path)")
            fi
            cc "${cc_args[@]}"
            "$bin"
            rm -f "$bin"
            trap - EXIT
            has_runner=true
        elif [ "{{target}}" != "native" ] && [ -f "$mts_file" ]; then
            echo ">>> $file + $mts_file ({{target}})"
            wasm="$base.wasm"
            {{bin}}/metallc-go build --opt {{opt}} --target {{target}} --emit-typescript -o "$wasm" "$file"
            (cd "$(dirname "$mts_file")" && node "$(basename "$mts_file")")
            has_runner=true
        fi
        if $has_runner; then
            continue
        fi
        if [ -f "$c_file" ] || [ -f "$mts_file" ]; then
            echo ">>> $file ({{target}}) (skipped: no runner for target)"
            continue
        fi
        echo ">>> $file ({{target}})"
        {{bin}}/metallc-go run --opt {{opt}} --target {{target}} "$file"
    done

# Run the compiler.
metallc *args:
    go run ./metallc/... {{args}}

linux-aarch64 *args:
    METALL_ARCH=arm64 just -f linux.justfile {{args}}

linux-x86_64 *args:
    METALL_ARCH=amd64 just -f linux.justfile {{args}}

# Run a test under a CPU model of QEMU, see qemu.justfile.
qemu *args:
    just -f qemu.justfile {{args}}

# Run `just <args>` for x86_64 macOS. The compiler is cross-built and runs
# under Rosetta, so `darwin-x86_64 test` is the whole suite on that arch.
darwin-x86_64 *args:
    #!/usr/bin/env bash
    set -euo pipefail
    export GOARCH=amd64 CGO_ENABLED=1
    just -f go.justfile llvm genflags
    just -f go.justfile {{args}}

# Run one E2E case on every supported target (see smoke.justfile). Takes the
# filter that picks the case, defaulting to one that covers the pipeline.
smoke *args:
    just -f smoke.justfile all {{args}}

# Run the E2E cases with `filter` in their title, for `smoke`.
_smoke-case target filter:
    #!/usr/bin/env bash
    set -euo pipefail
    just -f go.justfile llvm genflags
    out="$(METALL_E2E_TEST_TARGET={{target}} METALL_E2E_TEST_OPTLEVEL=none METALL_E2E_TEST_ASAN=off \
        go test ./metallc/internal/compiler -run "TestE2EMD/.*/.*/.*{{filter}}.*" -count 1 2>&1)" || { echo "$out"; exit 1; }
    echo "$out"
    if grep -q "no tests to run" <<< "$out"; then
        exit 1
    fi

# Run an LLVM toolchain recipe (like build) from llvm.justfile.
llvm *args:
    just -f llvm.justfile {{args}}

# Run a release recipe (build, check, tag, upload, all) from release.justfile.
release *args:
    just -f release.justfile {{args}}

go-mod:
    cd metallc && go mod tidy
    cd tools && go mod tidy
    go work sync
