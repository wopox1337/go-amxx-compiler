#!/bin/sh
# Translate the upstream zlib compressor with a portable Go ABI.
set -eu

if [ "$#" -ne 1 ]; then
    printf '%s\n' "Usage: $0 AMXMODX_CHECKOUT" >&2
    exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
upstream=$(cd "$1" && pwd)
revision=edfa842d75d261bce362d40642a8c9731f75529e
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
git -C "$upstream" archive "$revision" third_party/zlib | tar -xf - -C "$scratch"
cp "$root/go.mod" "$root/go.sum" "$scratch/"
GOBIN="$scratch" go install modernc.org/ccgo/v4@v4.39.4
cd "$scratch/third_party/zlib"

# The old Mac compatibility macro for fdopen collides with POSIX prototypes on
# current host preprocessors. The compressor does not use fdopen.
sed 's/^#  include "gzguts.h"/#  undef fdopen\
#  include "gzguts.h"/' zutil.c > zutil-prepared.c
mv zutil-prepared.c zutil.c

GOOS=linux GOARCH=amd64 "$scratch/ccgo" --package-name=deflate -I. -o codec.go \
    adler32.c compress.c crc32.c deflate.c trees.c zutil.c
sed -e '1s/for linux\/amd64/with a portable 64-bit C ABI/' \
    -e '/^\/\/go:build /d' \
    -e 's@"modernc.org/libc"@libc "github.com/wopox1337/go-amxx-compiler/internal/ccruntime"@' \
    codec.go > "$root/internal/deflate/codec.go"
gofmt -w "$root/internal/deflate/codec.go"
