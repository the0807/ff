#!/usr/bin/env bash
# Builds every release file into dist/.
# Usage: scripts/build-release.sh <version>
set -euo pipefail

version="${1:?Usage: scripts/build-release.sh <version>}"
cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist

for platform in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; do
    CGO_ENABLED=0 GOOS="${platform%/*}" GOARCH="${platform#*/}" \
        go build -trimpath -ldflags "-s -w -X main.version=$version" -o "dist/ff_${platform/\//_}" .
done

cp uninstall.sh dist/

# The binaries contain these modules, whose licenses require this notice.
{
    printf '===== Go =====\n\n'
    # Homebrew keeps the license one level above GOROOT.
    goroot="$(go env GOROOT)"
    cat "$goroot/LICENSE" 2>/dev/null || cat "$goroot/../LICENSE"
    for os in darwin linux; do
        GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' .
    done | sort -u | while read -r module dir; do
        printf '\n===== %s =====\n\n' "$module"
        cat "$dir"/LICENSE*
    done
} > dist/THIRD_PARTY_LICENSES.txt

cd dist
if command -v sha256sum >/dev/null; then sha256sum -- *; else shasum -a 256 -- *; fi > ../checksums.tmp
mv ../checksums.tmp checksums.txt
