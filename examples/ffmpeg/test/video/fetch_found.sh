#!/usr/bin/env bash
# Download the clips of found.txt into found/. A clip that is there already is skipped.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p found

fetch() {
    local name="$1" bytes="$2" sha256="$3" path="$4"
    if [[ -f "found/$name" ]]; then
        return
    fi
    curl -fsSL --retry 3 --range "0-$((bytes - 1))" -o "found/$name.part" "https://fate-suite.ffmpeg.org/$path"
    echo "$sha256  found/$name.part" | shasum -a 256 -c - >/dev/null
    mv "found/$name.part" "found/$name"
}
export -f fetch

grep -v '^#' found.txt | awk '{ print $1, $6, $7, $8 }' | xargs -P 6 -L 1 bash -euo pipefail -c 'fetch "$@"' _
