# Run tests under a CPU that QEMU emulates.
#
# The CPU of a machine has one fixed set of features, and so has Rosetta. QEMU
# has models of many CPUs, and a model refuses an instruction that it does not
# have. So a test that passes here shows that the code asks for every CPU
# feature that it uses.

# The justfile of the compiler that builds the test. go.justfile hands its own
# name on.
main := env("METALL_JUSTFILE", "justfile")

image := "metall-qemu"

# Default: list available recipes.
default:
    @just --justfile {{justfile()}} --list

_build_image:
    #!/usr/bin/env bash
    set -euo pipefail
    echo ">>> Building {{image}} image"
    podman build -t "{{image}}" -f - <<'DOCKERFILE'
    FROM docker.io/library/debian:trixie
    # Debian 13 has QEMU 10. Its `max` CPU for x86_64 has SHA, ADX and VAES.
    # A test loads the libc6 of its own architecture. It is built on Debian 12,
    # so the libc6 here must not be older than that one.
    RUN dpkg --add-architecture amd64 && dpkg --add-architecture arm64 \
        && apt-get update \
        && apt-get install -y --no-install-recommends qemu-user libc6:amd64 libc6:arm64 \
        && apt-get clean && rm -rf /var/lib/apt/lists/*
    DOCKERFILE

# List the CPU models that QEMU has for `arch`.
#   arch: x86_64, aarch64
cpus arch: _build_image
    podman run --rm "{{image}}" qemu-{{arch}} -cpu help

# Build one test file for `arch` and run it under the CPU model `cpu`.
#
# The test is built in the Linux container of `arch`, for the oldest CPU of
# that architecture. So an illegal instruction here always comes from code
# that picks its instructions when the program runs.
#   arch: x86_64, aarch64
#   cpu:  a name of `just qemu cpus <arch>`. On x86_64 `,+name` and `,-name`
#         add and drop single features, for example "qemu64,+aes".
#   opt:  none, safe, fast - see `CompilerOpts`
run arch cpu opt file: _build_image
    #!/usr/bin/env bash
    set -uo pipefail
    bin=".tmp/qemu/{{arch}}/$(basename "{{file}}" .met)"
    mkdir -p ".tmp/qemu/{{arch}}"
    just -f {{main}} linux-{{arch}} run metallc build --opt {{opt}} \
        --cpu {{ if arch == "x86_64" { "x86-64" } else { "generic" } }} -o "$bin" "{{file}}" || exit 1
    echo ">>> Running {{file}} (qemu-{{arch}} -cpu {{cpu}})"
    # Without the limit QEMU writes a core file of 11 MB for every case of
    # `test.panics`.
    podman run --rm --ulimit core=0 \
        -v "{{justfile_directory()}}:/src" -w /src \
        "{{image}}" \
        qemu-{{arch}} -cpu "{{cpu}}" "$bin" 2>&1 | tee "$bin.out"
    status=$?
    if [ $status -ne 0 ] || grep -q "FAILED" "$bin.out"; then
        exit 1
    fi
