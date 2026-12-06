#!/bin/sh
# Build the release archives and their SHA-256 manifest.
set -eu

if [ "$#" -ne 2 ]; then
    printf '%s\n' "Usage: $0 VERSION OUTPUT_DIRECTORY" >&2
    exit 2
fi
version=$1
case "$version" in
    ''|*[!0-9A-Za-z._-]*) printf '%s\n' 'Invalid package version.' >&2; exit 2 ;;
esac
mkdir -p "$2"
output=$(cd "$2" && pwd)
root=$(cd "$(dirname "$0")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM

cd "$root"
cp LICENSE NOTICE README.md "$scratch"
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do
    goos=${target%/*}
    goarch=${target#*/}
    name=amxxpc-$version-$goos-$goarch
    extension=
    if [ "$goos" = windows ]; then
        extension=.exe
    fi
    for command in amxxpc compile; do
        CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
            go build -trimpath -o "$scratch/$command$extension" "./cmd/$command"
    done
    if [ "$goos" = windows ]; then
        (cd "$scratch" && zip -q "$output/$name.zip" amxxpc.exe compile.exe LICENSE NOTICE README.md)
    else
        tar -C "$scratch" -czf "$output/$name.tar.gz" amxxpc compile LICENSE NOTICE README.md
    fi
done

cd "$output"
shasum -a 256 amxxpc-"$version"-* > SHA256SUMS
