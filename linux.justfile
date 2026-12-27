# go.justfile names itself here, and then its recipes run in the container.
# Without it `just` gets no `-f`, so that `args` can name another justfile.
main := env("METALL_JUSTFILE", "")
just := if main == "" { "just" } else { "just -f " + main }

_host_arch := `uname -m`
_detected_arch := if _host_arch == "x86_64" { "amd64" } else if _host_arch == "aarch64" { "arm64" } else { _host_arch }
host_arch := env_var_or_default('METALL_ARCH', _detected_arch)

image := "metall-linux-" + host_arch
platform := "linux/" + host_arch
build_dir := ".build/linux-" + host_arch

# .build is a symlink into a sibling checkout when this is a git worktree, so
# the whole LLVM build is shared rather than built per worktree. A mount of
# the checkout alone would leave that link dangling; mounting the directory
# above it keeps it pointing at something.
_root := parent_directory(justfile_directory())
_workdir := "/src/" + file_name(justfile_directory())

# On a Linux host only `keep-id` lets the host user write to the mount. On macOS
# every user can, and `keep-id` makes about 3 of 100 containers fail to start.
_user_args := if os() == "macos" { "--user $(id -u):$(id -g)" } else { "--userns=keep-id" }

# Default: list available recipes.
default:
    @just --justfile {{justfile()}} --list

_build_image:
    #!/usr/bin/env bash
    set -euo pipefail
    echo ">>> Building {{image}} image ({{platform}})"
    podman build --platform "{{platform}}" -t "{{image}}" -f - <<'DOCKERFILE'
    FROM docker.io/library/debian:bookworm
    # Debian 12. The binary's glibc floor is the build host's glibc (2.36 here), so
    # the base is a deliberate pick: recent enough that bookworm's cmake (3.25) and
    # binutils (2.40) build LLVM 22 with no workarounds, not so new that the floor
    # needlessly climbs. Only go (too old in Debian) and just (not packaged) are
    # fetched as upstream binaries.
    ARG GO_VERSION=1.25.11
    ARG JUST_VERSION=1.54.0
    # build-essential (gcc/g++/libc6-dev) builds the static LLVM and the cgo C++
    # shim, cmake + ninja drive it, python3 is required by LLVM, xz-utils unpacks
    # the LLVM source tarball, git lets `go build`/`go test` read VCS status.
    RUN apt-get update \
        && apt-get install -y --no-install-recommends \
            curl ca-certificates git xz-utils build-essential cmake ninja-build python3 \
        && apt-get clean && rm -rf /var/lib/apt/lists/*
    RUN set -eux; \
        go_arch="$(dpkg --print-architecture)"; tool_arch="$(uname -m)"; \
        curl -fsSLo /tmp/go.tgz "https://go.dev/dl/go${GO_VERSION}.linux-${go_arch}.tar.gz"; \
        tar -C /usr/local -xzf /tmp/go.tgz; \
        curl -fsSLo /tmp/just.tgz "https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-${tool_arch}-unknown-linux-musl.tar.gz"; \
        tar -C /usr/local/bin -xzf /tmp/just.tgz just; \
        rm -f /tmp/*.tgz
    ENV PATH=/usr/local/go/bin:$PATH
    # valgrind runs the constant time test. It cannot start a program without
    # the symbols of the dynamic loader, which are in libc6-dbg.
    RUN apt-get update \
        && apt-get install -y --no-install-recommends valgrind libc6-dbg \
        && apt-get clean && rm -rf /var/lib/apt/lists/*
    # The glob tests compare our matches with the ones of git. Debian's git 2.39
    # lets "lib**/x" match "lib/a/x", which git fixed in 2.52.
    ARG GIT_VERSION=2.98.0
    RUN set -eux; \
        apt-get update; \
        apt-get install -y --no-install-recommends zlib1g-dev; \
        apt-get clean; rm -rf /var/lib/apt/lists/*; \
        curl -fsSLo /tmp/git.txz "https://mirrors.edge.kernel.org/pub/software/scm/git/git-${GIT_VERSION}.tar.xz"; \
        mkdir /tmp/git; tar -C /tmp/git -xJf /tmp/git.txz --strip-components=1; \
        make -C /tmp/git -j"$(nproc)" prefix=/usr/local NO_RUST=1 NO_CURL=1 NO_EXPAT=1 NO_OPENSSL=1 NO_GETTEXT=1 NO_PERL=1 NO_PYTHON=1 NO_TCLTK=1 install; \
        rm -rf /tmp/git /tmp/git.txz
    # node runs the programs that the tests build for WebAssembly.
    ARG NODE_VERSION=25.9.0
    RUN set -eux; \
        node_arch="$(dpkg --print-architecture | sed s/amd64/x64/)"; \
        curl -fsSLo /tmp/node.txz "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-${node_arch}.tar.xz"; \
        mkdir /usr/local/node; tar -C /usr/local/node -xJf /tmp/node.txz --strip-components=1; \
        rm -f /tmp/node.txz
    ENV PATH=/usr/local/node/bin:$PATH
    DOCKERFILE

# Run `just <args>` inside the linux podman container. metallc links LLVM in
# process, so run `just linux-{{host_arch}} build-llvm` once before testing.
# The container runs as the host user, because root ignores permission bits and
# the tests for them would check nothing. That user has no home in the image.
run *args: _build_image
    #!/usr/bin/env bash
    set -euo pipefail
    # Persist Go module + build caches under `{{build_dir}}/` (gitignored) so
    # repeat runs don't re-download modules or cold-compile everything.
    mkdir -p {{build_dir}}/go-mod {{build_dir}}/go-build
    echo ">>> Running just {{args}} ({{platform}})"
    podman run --rm --platform "{{platform}}" \
        {{_user_args}} \
        -e HOME=/tmp \
        -v "{{_root}}:/src" \
        -w "{{_workdir}}" \
        -e "GOMODCACHE={{_workdir}}/{{build_dir}}/go-mod" \
        -e "GOCACHE={{_workdir}}/{{build_dir}}/go-build" \
        -e METALL_TEST_JOBS \
        "{{image}}" \
        {{just}} {{args}}

enter: _build_image
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p {{build_dir}}/go-mod {{build_dir}}/go-build
    bash_mounts=()
    for f in .bashrc .bash_aliases .bash_profile; do
        if [ -f "$HOME/$f" ]; then
            bash_mounts+=(-v "$HOME/$f:/root/$f:ro")
        fi
    done
    echo ">>> Entering {{image}} ({{platform}})"
    podman run --rm -it --platform "{{platform}}" \
        -v "{{_root}}:/src" \
        -w "{{_workdir}}" \
        -e "GOMODCACHE={{_workdir}}/{{build_dir}}/go-mod" \
        -e "GOCACHE={{_workdir}}/{{build_dir}}/go-build" \
        -e METALL_TEST_JOBS \
        "${bash_mounts[@]}" \
        "{{image}}" \
        bash
