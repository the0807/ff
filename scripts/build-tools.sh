#!/usr/bin/env bash
# Puts fd, rg, bat and eza for a platform, with their licenses, into
# .cache/tools/<os>_<arch>/. Finished platforms are kept for the next run.
# Usage: scripts/build-tools.sh <os>/<arch>
# Needs curl, python3 and cargo, and rustup for macOS.
set -euo pipefail

EZA_VERSION=0.23.5
EZA_SOURCE_SHA=334199a8059861f81a2d3d888a45f44fa55f82dade2412e752144a404d7ae9af

platform="${1:?Usage: scripts/build-tools.sh <os>/<arch>}"
cd "$(dirname "$0")/.."

key="$( (echo "$EZA_VERSION"; cat scripts/tools.txt scripts/build-tools.sh scripts/crate-licenses.py) | cksum | cut -d ' ' -f 1)"
out=".cache/tools/${platform/\//_}"
if [ "$(cat "$out/key" 2>/dev/null)" = "$key" ]; then exit 0; fi
rm -rf "$out"
mkdir -p "$out/licenses"

sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d ' ' -f 1; }

download() { # URL SHA-256 FILE
    curl -fsSL --retry 3 "$1" -o "$3"
    if [ "$(sha256 "$3")" != "$2" ]; then
        echo "Checksum mismatch: $1" >&2
        exit 1
    fi
}

# --- Official binaries ---
while read -r name tool_platform sha url; do
    if [ "$tool_platform" != "$platform" ]; then continue; fi
    mkdir "$out/$name.d"
    download "$url" "$sha" "$out/$name.tar.gz"
    tar -xzf "$out/$name.tar.gz" -C "$out/$name.d"
    cp "$(find "$out/$name.d" -type f -name "$name")" "$out/$name"
    {
        printf '\n===== %s (%s) =====\n' "$name" "$url"
        find "$out/$name.d" -type f \( -name COPYING -o -name 'LICENSE*' -o -name UNLICENSE \) | sort |
            while read -r file; do echo; cat "$file"; done
    } > "$out/licenses/$name.txt"
    rm -rf "$out/$name.d" "$out/$name.tar.gz"
done < <(grep -v '^#' scripts/tools.txt)

# bat's archive does not contain its NOTICE file.
cat >> "$out/licenses/bat.txt" <<'NOTICE'

Copyright (c) 2018-2021 bat-developers (https://github.com/sharkdp/bat).

bat is made available under the terms of either the MIT License or the Apache
License 2.0, at your option.
NOTICE

# --- eza: license notices, and the macOS binary built from source ---
source_dir="$out/eza-$EZA_VERSION"
download "https://static.crates.io/crates/eza/eza-$EZA_VERSION.crate" "$EZA_SOURCE_SHA" "$out/eza.crate"
tar -xzf "$out/eza.crate" -C "$out"
case "$platform" in
    darwin/arm64) target=aarch64-apple-darwin ;;
    darwin/amd64) target=x86_64-apple-darwin ;;
    linux/arm64) target=aarch64-unknown-linux-gnu ;;
    linux/amd64) target=x86_64-unknown-linux-musl ;;
esac
if [ ! -f "$out/eza" ]; then
    rustup target add "$target" >/dev/null 2>&1
    # ff does not use eza's git support, the only default feature.
    cargo install --path "$source_dir" --locked --no-default-features \
        --target "$target" --root "$out/eza.d" --quiet --no-track
    cp "$out/eza.d/bin/eza" "$out/eza"
fi
{
    printf '\n===== eza %s =====\n' "$EZA_VERSION"
    printf 'Unmodified. Source code: https://github.com/eza-community/eza/tree/v%s\n\n' "$EZA_VERSION"
    cat "$source_dir/LICENSE.txt"
    python3 scripts/crate-licenses.py "$source_dir" "$target"
} >> "$out/licenses/eza.txt"
rm -rf "$out/eza.d" "$source_dir" "$out/eza.crate"

for tool in fd rg bat eza; do
    [ -f "$out/$tool" ] || { echo "$tool is missing for $platform" >&2; exit 1; }
done
echo "$key" > "$out/key"
