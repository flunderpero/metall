# The Go compiler that starts a build and the Go programs of the benchmarks use
# the Go version that the modules declare. Go's own selection only switches up,
# so a newer system Go would silently take its place. Keep in step with the go
# line of metallc/go.mod.
export GOTOOLCHAIN := "go1.25.5"

# The folder of the programs that the recipes build. The Linux container works
# in the same checkout as macOS, so Linux has a folder of its own.
bin := env("METALL_BIN", if os() == "macos" { ".tmp" } else { ".tmp/" + os() + "-" + arch() })

# A recipe that runs `just` again hands its folder on.
export METALL_BIN := bin

# The Go compiler cannot read the files in `override`, so they are not in `lib`.
# The second folder is enough when the Go compiler is gone.
includes := "-I lib/metall/override -I lib"

precommit:
    just -f treesitter/justfile
    just llvm build
    just lint
    just build
    just test-self-build
    just _precommit-tests
    just examples
    just benchmarks compile-check

[parallel]
_precommit-tests: (_test-with-prefix "safe" "native" "off") (_test-with-prefix "none" "wasm32" "off")

# Run `just test` and start every line of its output with the opt level and
# the target.
_test-with-prefix opt target asan:
    #!/usr/bin/env bash
    set -o pipefail
    just test {{opt}} {{target}} {{asan}} 2>&1 | awk '{ print "[{{opt}} {{target}}] " $0; fflush() }'

lint: lint-fixme lint-no-excluded-tests

# We never want to commit anything with a "fixme" comment.
lint-fixme:
    ! git --no-pager grep -i -n --untracked "fixme" -- :^.golangci.yaml :^.spell :^justfile :^AGENTS.md ':(exclude,glob)**/*vendor*/**'

# `!only` runs one case and skips its neighbours, so a marker left behind
# silently stops testing everything around it. The md harness implements
# the marker, once in Go and once in Metall, and metallc/doc writes about it.
# None of them is a suite skipping its own cases.
lint-no-excluded-tests:
    ! git --no-pager grep -i -n --untracked "!only" -- :^justfile :^AGENTS.md :^metallc/internal/test/ :^metallc/doc/ :^lib/metall/mdtest.met :^lib/metall/mdtest_test.met ':(exclude,glob)**/*vendor*/**'

# Build the compiler, and the program that runs the markdown suites. Every other
# recipe uses what is there, so run this after a change of the compiler.
#
# The Go compiler builds the first compiler, because no stored one exists yet.
# It skips its own check of references, which does not end on this source.
# The suites run with the stages that are inside of `mdtest_run`, so that program
# has to come from the same source as the compiler.
build:
    just -f go.justfile _build-metallc
    METALL_SKIP_LIFETIME=1 {{bin}}/metallc-go run -tag go_compiler lib/metall/build.met \
        -opt fast -o {{bin}}/metallc-stage1 --compiler {{bin}}/metallc-go
    {{bin}}/metallc-stage1 run {{includes}} lib/metall/build.met \
        -opt fast -o {{bin}}/metallc --compiler {{bin}}/metallc-stage1
    {{bin}}/metallc build {{includes}} -o {{bin}}/mdtest_run lib/metall/mdtest_run.met

# Build the compiler only if it is missing. An old one stays.
_build-if-missing:
    @[ -x {{bin}}/metallc ] && [ -x {{bin}}/mdtest_run ] || just build

# Check that the compiler builds itself with the same bytes again. A compiler
# that translates its own source wrongly can still pass every other test.
# On macOS the name of a program is in its bytes, so both have the same name.
test-self-build: _build-if-missing
    mkdir -p {{bin}}/self-build
    {{bin}}/metallc run {{includes}} lib/metall/build.met \
        -opt fast -o {{bin}}/self-build/metallc --compiler {{bin}}/metallc
    cmp {{bin}}/metallc {{bin}}/self-build/metallc

# Run the compiler.
[positional-arguments]
metallc *args: _build-if-missing
    #!/usr/bin/env bash
    case "${1:-}" in
        build|run|dump)
            command=$1
            shift
            exec {{bin}}/metallc "$command" {{includes}} "$@"
            ;;
    esac
    exec {{bin}}/metallc "$@"

# Run all tests.
#   opt:    none, safe, fast
#   target: native, wasm32, wasm64
#   asan:   on, off - run the native programs of the suites with the address sanitizer
test opt="none" target="native" asan="on": (test-suites opt target asan) (test-lib opt target) (test-backend opt target) (test-constant-time opt target)

# Run the markdown suites.
#   opt, target, asan: see `test`
test-suites opt="none" target="native" asan="on": _build-if-missing
    {{bin}}/mdtest_run --compiler {{bin}}/metallc {{replace(includes, "-I", "--include")}} \
        --opt {{opt}} --target {{target}} --asan {{asan}} --failures all

# Run every *_test.met in lib, test and examples.
# Half of the cores run one file each, because precommit runs two suites at the
# same time. METALL_TEST_JOBS sets another number. A job can need 3 GB, because
# the compiler takes that much for a test of its own source.
#   opt:    none, safe, fast
#   target: native, wasm32, wasm64
test-lib opt="none" target="native": _build-if-missing
    #!/usr/bin/env bash
    set -uo pipefail

    dir=$(mktemp -d)
    trap 'rm -rf "$dir"' EXIT
    # The constant time tests run under valgrind, see `test-constant-time`.
    # The backend tests link LLVM, see `test-backend`.
    # Only this loop prints, so the output of two files never gets mixed up.
    if find lib test examples -name '*_test.met' ! -name 'constant_time*' \
        ! -name backend_test.met | sort \
        | xargs -n 1 -P ${METALL_TEST_JOBS:-$(( ({{num_cpus()}} + 1) / 2 ))} just _test-lib-file {{opt}} {{target}} "$dir" \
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
        # It needs macros, which only the Go compiler has.
        *:protobuf_macro_test.met)
            echo ">>> {{file}} (skipped, it needs macros)" > "$out"
            echo "$out"
            exit 0
            ;;
    esac
    echo ">>> {{file}}" > "$out"
    METALL_WASM_RUN_TEST_PANICS=1 \
        {{bin}}/metallc run {{includes}} --opt {{opt}} --target {{target}} "{{file}}" >> "$out" 2>&1
    status=$?
    echo "$out"
    if [ $status -ne 0 ] || grep -q "FAILED" "$out"; then
        exit 1
    fi

# Run the tests of the compiler that link LLVM. `test-lib` runs the others.
#   opt:    none, safe, fast
#   target: native
test-backend opt="none" target="native": _build-if-missing
    #!/usr/bin/env bash
    set -uo pipefail

    if [ "{{target}}" != "native" ]; then
        echo ">>> lib/metall/backend_test.met (skipped on {{target}})"
        exit 0
    fi
    echo ">>> lib/metall/backend_test.met"
    {{bin}}/metallc run {{includes}} lib/metall/build.met \
        -opt {{opt}} -o {{bin}}/backend_test --compiler {{bin}}/metallc lib/metall/backend_test.met || exit 1
    out=$({{bin}}/backend_test 2>&1)
    status=$?
    echo "$out"
    if [ $status -ne 0 ] || grep -q "FAILED" <<< "$out"; then
        exit 1
    fi

# Check that the crypto modules of lib/std do not jump on a secret or use one
# as a memory address. Only the native architecture is checked. Valgrind
# does the checking and exists for Linux only, so this is skipped on every
# other system. It is also skipped at opt none, where every `+`, `-` and `*`
# on a secret keeps its jump to a panic.
#   opt:    safe, fast
#   target: native
test-constant-time opt="safe" target="native": _build-if-missing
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
        {{bin}}/metallc build {{includes}} --opt {{opt}} -link "$tmp/valgrind.o" -o "$tmp/$name" "$file" || exit 1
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

# Run all examples/*.met. The two files of the macro example are left out. They
# need macros, which only the Go compiler has.
#   opt:    none, safe, fast
#   target: native, wasm32, wasm64 - run the examples for this target
examples opt="none" target="native": _build-if-missing
    #!/usr/bin/env bash
    set -euo pipefail

    # Export-flavored examples have a runner paired with the .met:
    #   <name>.c   -> native: compile to .o + .h, link against the C runner.
    #   <name>.mts -> wasm:   compile to .wasm + .ts, run the TS runner via node.
    # All artifacts (.o, .h, .wasm, .ts) land next to the source in examples/.
    for file in examples/*.met; do
        if [[ "$file" == *macro.met ]]; then continue; fi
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
            {{bin}}/metallc build {{includes}} --opt {{opt}} -c -emit-header-file -o "$obj" "$file"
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
            {{bin}}/metallc build {{includes}} --opt {{opt}} --target {{target}} --emit-typescript -o "$wasm" "$file"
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
        {{bin}}/metallc run {{includes}} --opt {{opt}} --target {{target}} "$file"
    done

# The machine of podman has 8 GB, and a job of `test-lib` can need 3 GB.
linux_jobs := env("METALL_TEST_JOBS", "2")

linux-aarch64 *args:
    METALL_ARCH=arm64 METALL_TEST_JOBS={{linux_jobs}} just -f linux.justfile {{args}}

linux-x86_64 *args:
    METALL_ARCH=amd64 METALL_TEST_JOBS={{linux_jobs}} just -f linux.justfile {{args}}

# Run a test under a CPU model of QEMU, see qemu.justfile.
qemu *args:
    just -f qemu.justfile {{args}}

# Run `just <args>` for x86_64 macOS under Rosetta. Its compiler lies in a
# folder of its own, or a later recipe would take it for the one of this machine.
darwin-x86_64 *args:
    #!/usr/bin/env bash
    set -euo pipefail
    export GOARCH=amd64 CGO_ENABLED=1 METALL_BIN={{bin}}/darwin-x86_64
    just llvm genflags
    just {{args}}

# Run one case of the suites on every supported target (see smoke.justfile).
# Takes the filter that picks the case, defaulting to one that covers the pipeline.
smoke *args:
    just -f smoke.justfile all {{args}}

# Run the cases of the suite `e2e` with `filter` in their name, for `smoke`.
# A filter has `_` for a space, because it goes through several calls of `just`.
_smoke-case target filter: _build-if-missing
    {{bin}}/mdtest_run --compiler {{bin}}/metallc {{replace(includes, "-I", "--include")}} \
        --target {{target}} --filter "{{replace(filter, "_", " ")}}" --failures e2e

# Run an LLVM toolchain recipe (like build) from llvm.justfile.
llvm *args:
    just -f llvm.justfile {{args}}
