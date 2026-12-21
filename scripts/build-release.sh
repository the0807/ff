#!/usr/bin/env bash
# Builds the release files into dist/.
# Usage: scripts/build-release.sh <version> [<os>/<arch>...]
# Builds every platform by default. See build-tools.sh for what it needs.
set -euo pipefail

version="${1:?Usage: scripts/build-release.sh <version> [<os>/<arch>...]}"
shift
if [ $# = 0 ]; then set -- darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; fi
cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist

pids=()
for platform in "$@"; do
    scripts/build-tools.sh "$platform" &
    pids+=($!)
done
for pid in "${pids[@]}"; do wait "$pid"; done

for platform in "$@"; do
    name="${platform/\//_}"
    stage="dist/$name"
    mkdir -p "$stage/bin"
    CGO_ENABLED=0 GOOS="${platform%/*}" GOARCH="${platform#*/}" \
        go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$stage/ff" .
    for tool in fd rg bat eza; do cp ".cache/tools/$name/$tool" "$stage/bin/"; done
    cp uninstall.sh "$stage/"
    chmod 755 "$stage/ff" "$stage/uninstall.sh" "$stage"/bin/*

    # Every program in the archive requires its license notice.
    {
        printf 'ff contains or ships with the following software.\n\n===== Go =====\n\n'
        # Homebrew keeps the license one level above GOROOT.
        goroot="$(go env GOROOT)"
        cat "$goroot/LICENSE" 2>/dev/null || cat "$goroot/../LICENSE"
        GOOS="${platform%/*}" go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . |
            sort -u | while read -r module dir; do
                printf '\n===== %s =====\n\n' "$module"
                cat "$dir"/LICENSE*
            done
        cat ".cache/tools/$name/licenses"/*.txt
    } > "$stage/THIRD_PARTY_LICENSES.txt"

    # COPYFILE_DISABLE keeps macOS metadata files out of the archive.
    COPYFILE_DISABLE=1 tar --no-xattrs -czf "dist/ff_$name.tar.gz" -C "$stage" \
        ff bin uninstall.sh THIRD_PARTY_LICENSES.txt
    rm -rf "$stage"
done

cd dist
if command -v sha256sum >/dev/null; then sha256sum -- *; else shasum -a 256 -- *; fi > ../.cache/checksums.txt
mv ../.cache/checksums.txt checksums.txt
