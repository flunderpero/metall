# Build FFmpeg from source as static libraries, for this machine or for wasm.
#
#     just -f ffmpeg.justfile build native
#     just -f ffmpeg.justfile build wasm32
#
# Both get the same sources and the same settings, so they read the same formats.
# They have every decoder of FFmpeg, and only the encoders that src/video.met
# needs. Nothing here is under the GPL. FFmpeg is under the LGPL 2.1, and the other
# libraries allow nearly everything.
#
# dav1d is the decoder for AV1, because FFmpeg has none of its own. Many old
# formats need zlib, and a Matroska file can be compressed with bzip2. OpenH264 is
# the encoder for H.264. The better known x264 is under the GPL.
#
# This needs a C compiler, make, python3 and ninja, like the build of LLVM.

ffmpeg_version := "9.1"
dav1d_version := "1.6.0"
openh264_version := "2.7.0"
zlib_version := "1.4"
bzip2_version := "1.0.8"
meson_version := "1.13.1"
pkgconf_version := "3.0.12"
nasm_version := "3.02"
wasi_sdk_version := "35"

root := justfile_directory()
host := os() + "-" + arch()

# The oldest macOS that the libraries run on. This is also the default of metallc.
macos_version := "11.0"

# Print where the libraries for a target are. The working copy can be shared
# between macOS and a Linux container, so the name says the system.
@dir target:
    echo "{{root}}/.build/ffmpeg-{{if target == "wasm32" { "wasm32" } else { host } }}"

# Print where the C compiler for wasm is.
@wasi-sdk-dir:
    echo "{{root}}/.build/wasi-sdk-{{host}}"

build target:
    #!/usr/bin/env bash
    set -euo pipefail
    target="{{target}}"
    prefix="$(just -f "{{justfile()}}" dir "$target")"
    # A change of one of these files builds everything again.
    stamp="$(cat ffmpeg.justfile ffmpeg.patch openh264_runtime.c | shasum -a 256)"
    if [[ "$(cat "$prefix/VERSION" 2>/dev/null || true)" == "$stamp" ]]; then
        echo "FFmpeg {{ffmpeg_version}} for $target is already built"
        exit
    fi
    work="{{root}}/.build/compile-$(basename "$prefix")"
    rm -rf "$prefix" "$work"
    mkdir -p "$prefix/lib" "$prefix/include" "$work"
    jobs="$(getconf _NPROCESSORS_ONLN)"

    # Run a command and show the end of its output only if it fails.
    quietly() {
        "$@" > "$work/log" 2>&1 || { tail -n 40 "$work/log"; exit 1; }
    }
    unpack() {
        mkdir -p "$work/$1"
        tar -xf "{{root}}/.build/$2" -C "$work/$1" --strip-components=1
    }
    just -f "{{justfile()}}" _fetch
    unpack zlib "zlib-{{zlib_version}}.tar.xz"
    unpack bzip2 "bzip2-{{bzip2_version}}.tar.gz"
    unpack dav1d "dav1d-{{dav1d_version}}.tar.xz"
    unpack openh264 "openh264-{{openh264_version}}.tar.gz"
    unpack pkgconf "pkgconf-{{pkgconf_version}}.tar.xz"
    unpack ffmpeg "ffmpeg-{{ffmpeg_version}}.tar.xz"
    patch -d "$work/ffmpeg" -p1 < ffmpeg.patch
    meson() {
        quietly "{{root}}/.build/meson-{{meson_version}}.pyz" "$@"
    }

    cc=cc cxx=c++ ar=ar ranlib=ranlib
    cflags=(-O2 -fPIC)
    meson_args=()
    ffmpeg_args=()
    openh264_args=()
    openh264_cflags=""
    if [[ "$target" == wasm32 ]]; then
        just -f "{{justfile()}}" _wasi-sdk
        bin="$(just -f "{{justfile()}}" wasi-sdk-dir)/bin"
        cc="$bin/wasm32-wasip1-clang" cxx="$bin/wasm32-wasip1-clang++" ar="$bin/llvm-ar" ranlib="$bin/llvm-ranlib"
        cflags=(-O2 -msimd128 -mbulk-memory -mnontrapping-fptoint)
        # Meson declares a function wrongly when it looks for it, and wasm refuses that.
        printf '%s\n' "[binaries]" "c = '$cc'" "ar = '$ar'" "[host_machine]" "system = 'wasi'" \
            "cpu_family = 'wasm32'" "cpu = 'wasm32'" "endian = 'little'" "[properties]" \
            "has_function_clock_gettime = true" "has_function_posix_memalign = true" > "$work/wasm.ini"
        meson_args+=(--cross-file "$work/wasm.ini")
        # OpenH264 does not know wasm. Its code for Fuchsia needs nothing but POSIX.
        openh264_args+=(OS=linux ARCH=wasm32 USE_STACK_PROTECTOR=No)
        openh264_cflags="-D__Fuchsia__ -D_WASI_EMULATED_GETPID -D_WASI_EMULATED_SIGNAL"
        ffmpeg_args+=(--enable-cross-compile --arch=wasm32 --target-os=none --nm="$bin/llvm-nm"
            --strip="$bin/llvm-strip" --disable-pthreads --disable-runtime-cpudetect)
    elif [[ "{{os()}}" == macos ]]; then
        export MACOSX_DEPLOYMENT_TARGET="{{macos_version}}"
    fi

    # The fast code for x86 is written for this assembler.
    if [[ "$target" == native && "{{arch()}}" == x86_64 ]]; then
        unpack nasm "nasm-{{nasm_version}}.tar.xz"
        cd "$work/nasm"
        quietly ./configure
        quietly make -j"$jobs" nasm
        export PATH="$work/nasm:$PATH"
    fi

    # FFmpeg finds dav1d with this.
    cd "$work/pkgconf"
    meson setup build -Ddefault_library=static
    quietly ninja -C build pkgconf

    cd "$work/zlib"
    quietly "$cc" "${cflags[@]}" -c adler32.c crc32.c inffast.c inflate.c inftrees.c trees.c deflate.c \
        zutil.c compress.c uncompr.c
    "$ar" crs "$prefix/lib/libz.a" *.o
    cp zlib.h zconf.h "$prefix/include/"

    cd "$work/bzip2"
    quietly "$cc" "${cflags[@]}" -c blocksort.c huffman.c crctable.c randtable.c \
        compress.c decompress.c bzlib.c
    "$ar" crs "$prefix/lib/libbz2.a" *.o
    cp bzlib.h "$prefix/include/"

    cd "$work/dav1d"
    if [[ "$target" == wasm32 ]]; then
        # Without this, Meson adds `-pthread`, and that needs shared memory on wasm.
        sed -i.orig "s/dependency('threads')/declare_dependency()/" meson.build
    fi
    meson setup build "${meson_args[@]}" --prefix="$prefix" --libdir=lib --buildtype=release \
        -Dc_args="${cflags[*]} -D_GNU_SOURCE" -Ddefault_library=static -Denable_tools=false -Denable_tests=false \
        -Dlogging=false
    quietly ninja -C build install

    # See openh264_runtime.c for the C++ runtime.
    cd "$work/openh264"
    CFLAGS="${cflags[*]} $openh264_cflags" \
        CXXFLAGS="-fno-exceptions -fno-rtti -fno-threadsafe-statics -fno-sized-deallocation" \
        quietly make -j"$jobs" CC="$cc" CXX="$cxx" AR="$ar" "${openh264_args[@]}" PREFIX="$prefix" \
        STATIC_LDFLAGS=-lm install-static
    quietly "$cc" "${cflags[@]}" -c -o runtime.o "{{root}}/openh264_runtime.c"
    "$ar" rs "$prefix/lib/libopenh264.a" runtime.o

    # wasm/host.c opens the files on wasm, but the `file` protocol has to exist.
    # The formats for playlists ask whether FFmpeg knows it.
    mkdir "$work/out"
    cd "$work/out"
    export PKG_CONFIG_LIBDIR="$prefix/lib/pkgconfig"
    quietly ../ffmpeg/configure --prefix="$prefix" --cc="$cc" --ar="$ar" --ranlib="$ranlib" "${ffmpeg_args[@]}" \
        --pkg-config="$work/pkgconf/build/pkgconf" --pkg-config-flags=--static \
        --extra-cflags="${cflags[*]} -I$prefix/include" --extra-ldflags="-L$prefix/lib" --enable-pic \
        --disable-autodetect --disable-programs --disable-doc --disable-debug --disable-network \
        --disable-avdevice --disable-everything \
        --enable-demuxers --enable-decoders --enable-parsers --enable-bsfs --enable-protocol=file \
        --enable-zlib --enable-bzlib --enable-libdav1d \
        --enable-libopenh264 --disable-decoder=libopenh264 --enable-encoder=libopenh264,aac --enable-muxer=mp4 \
        --enable-filter=bwdif,scale,format,pad,setsar,hflip,vflip,transpose,settb,aresample,aformat,asetnsamples
    grep "^License:" "$work/log"
    quietly make -j"$jobs"
    quietly make install-libs install-headers
    echo "$stamp" > "$prefix/VERSION"
    cd "{{root}}"
    rm -rf "$work"

_fetch:
    #!/usr/bin/env bash
    set -euo pipefail
    fetch() {
        local file=".build/$1" sha256="$2" url="$3"
        [[ -f "$file" ]] || curl -fsSL --retry 3 -o "$file" "$url"
        echo "$sha256  $file" | shasum -a 256 -c -
    }
    mkdir -p .build
    fetch "ffmpeg-{{ffmpeg_version}}.tar.xz" 1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433 \
        "https://ffmpeg.org/releases/ffmpeg-{{ffmpeg_version}}.tar.xz"
    fetch "dav1d-{{dav1d_version}}.tar.xz" bf6e056c1260cd0de03bacc41a49c738809750c7c3544ec2629070dc512562b7 \
        "https://downloads.videolan.org/pub/videolan/dav1d/{{dav1d_version}}/dav1d-{{dav1d_version}}.tar.xz"
    fetch "openh264-{{openh264_version}}.tar.gz" 5178775c8b440073e70920e97d195efff721c0e56d0a78cc82c919e95d54924d \
        "https://github.com/cisco/openh264/archive/refs/tags/v{{openh264_version}}.tar.gz"
    fetch "zlib-{{zlib_version}}.tar.xz" 4f11c512053d7bab8d9e9b89bde3575add3e4c50a383b42ef6cb837035fc5a7c \
        "https://github.com/madler/zlib/releases/download/v{{zlib_version}}/zlib-{{zlib_version}}.tar.xz"
    fetch "bzip2-{{bzip2_version}}.tar.gz" ab5a03176ee106d3f0fa90e381da478ddae405918153cca248e682cd0c4a2269 \
        "https://sourceware.org/pub/bzip2/bzip2-{{bzip2_version}}.tar.gz"
    fetch "meson-{{meson_version}}.pyz" 732bf2282e1ac61a96ba36e539ea11bb3784b25839490e78741287e931964906 \
        "https://github.com/mesonbuild/meson/releases/download/{{meson_version}}/meson.pyz"
    chmod +x ".build/meson-{{meson_version}}.pyz"
    fetch "pkgconf-{{pkgconf_version}}.tar.xz" 0f97be8a3e716e5fb8b9269dc66585a5904a51e85086c160d37d4d5f7cd1c2df \
        "https://distfiles.ariadne.space/pkgconf/pkgconf-{{pkgconf_version}}.tar.xz"
    if [[ "{{arch()}}" == x86_64 ]]; then
        fetch "nasm-{{nasm_version}}.tar.xz" 87336eba53b4acfe917424ab5d500d2b0054d9f5148d35c2273ccf2cfb712f0d \
            "https://www.nasm.us/pub/nasm/releasebuilds/{{nasm_version}}/nasm-{{nasm_version}}.tar.xz"
    fi

# Download the wasi-sdk. That is clang with a C library for wasm.
_wasi-sdk:
    #!/usr/bin/env bash
    set -euo pipefail
    case "{{host}}" in
    macos-aarch64) name=arm64-macos sha256=257b6c4cf1fa06006418c59e7c53a5ccf7d7020a8f18698ddef5550c17db3109 ;;
    macos-x86_64) name=x86_64-macos sha256=6499bc021cfe4d9130505ea54e3fa2334c994db8839051fb400eefbbe55f3b52 ;;
    linux-aarch64) name=arm64-linux sha256=9f80f1cf1a9fcbcd205a9ac1f0a73b3e979b1f21a91838969429a4fd6401c76d ;;
    linux-x86_64) name=x86_64-linux sha256=92848e3c1e3ba924d88489232ab916af7e7ff143ae9dd5f0e437ee0ba4e88d72 ;;
    esac
    dir="$(just -f "{{justfile()}}" wasi-sdk-dir)"
    if [[ "$(cat "$dir/VERSION" 2>/dev/null || true)" == "{{wasi_sdk_version}}" ]]; then
        exit
    fi
    mkdir -p .build
    file=".build/wasi-sdk-{{wasi_sdk_version}}.0-$name.tar.gz"
    [[ -f "$file" ]] || curl -fL --retry 3 -o "$file" \
        "https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-{{wasi_sdk_version}}/$(basename "$file")"
    echo "$sha256  $file" | shasum -a 256 -c -
    rm -rf "$dir"
    mkdir -p "$dir"
    tar -xf "$file" -C "$dir" --strip-components=1
    echo "{{wasi_sdk_version}}" > "$dir/VERSION"

clean:
    rm -rf .build
