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
mkdir -p "$scratch/docs"
cp docs/pawn-cli.md docs/pawnfmt-cli.md docs/pawnlint.md "$scratch/docs/"
docs='docs/pawn-cli.md docs/pawnfmt-cli.md docs/pawnlint.md'
native_commands='amxxpc compile pawn pawnfmt pawnlint'
wasi_commands='amxxpc pawn pawnfmt pawnlint'
targets='linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64'
for target in $targets; do
    CGO_ENABLED=0 GOOS="${target%/*}" GOARCH="${target#*/}" \
        go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' \
        ./cmd/amxxpc ./cmd/compile ./cmd/pawn ./cmd/pawnfmt ./cmd/pawnlint >> "$scratch/modules"
done

CGO_ENABLED=0 GOOS=wasip1 GOARCH=wasm \
    go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' \
    ./cmd/amxxpc ./cmd/pawn ./cmd/pawnfmt ./cmd/pawnlint >> "$scratch/modules"

notices="$scratch/THIRD-PARTY-NOTICES.txt"
printf '%s\n\n' 'Go standard library and runtime' > "$notices"
goroot=$(go env GOROOT)
if [ -f "$goroot/LICENSE" ]; then
    cat "$goroot/LICENSE" >> "$notices"
else
    cat "$goroot/../LICENSE" >> "$notices"
fi
printf '\nBundled zlib compressor (translated to Go)\n\n' >> "$notices"
cat internal/deflate/LICENSE.zlib >> "$notices"
sort -u "$scratch/modules" | while read -r module version directory; do
    if [ -z "$directory" ]; then
        continue
    fi
    for license in "$directory"/LICENSE* "$directory"/COPYING* "$directory"/NOTICE*; do
        if [ -f "$license" ]; then
            printf '\n%s %s — %s\n\n' "$module" "$version" "${license##*/}"
            cat "$license"
        fi
    done
done >> "$notices"

for target in $targets; do
    goos=${target%/*}
    goarch=${target#*/}
    name=amxxpc-$version-$goos-$goarch
    extension=
    if [ "$goos" = windows ]; then
        extension=.exe
    fi
    binaries=''
    for command in $native_commands; do
        CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
            go build -mod=readonly -trimpath -o "$scratch/$command$extension" "./cmd/$command"
        binaries="$binaries $command$extension"
    done
    if [ "$goos" = windows ]; then
        (cd "$scratch" && zip -q "$output/$name.zip" $binaries LICENSE NOTICE THIRD-PARTY-NOTICES.txt README.md $docs)
    else
        tar -C "$scratch" -czf "$output/$name.tar.gz" $binaries LICENSE NOTICE THIRD-PARTY-NOTICES.txt README.md $docs
    fi
done

wasi_binaries=''
for command in $wasi_commands; do
    CGO_ENABLED=0 GOOS=wasip1 GOARCH=wasm \
        go build -mod=readonly -trimpath -o "$scratch/$command.wasm" "./cmd/$command"
    wasi_binaries="$wasi_binaries $command.wasm"
done
cp scripts/run-wasi.mjs "$scratch/"
cp "$scratch/amxxpc.wasm" "$output/amxxpc-$version-wasip1-wasm.wasm"
tar -C "$scratch" -czf "$output/amxxpc-$version-wasip1-wasm.tar.gz" \
    $wasi_binaries run-wasi.mjs LICENSE NOTICE THIRD-PARTY-NOTICES.txt README.md $docs

cd "$output"
shasum -a 256 amxxpc-"$version"-* > SHA256SUMS
