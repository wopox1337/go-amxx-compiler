#!/bin/sh
# Regenerate the Go translation from the pinned upstream tree.
set -eu

if [ "$#" -ne 1 ]; then
    printf '%s\n' "Usage: $0 AMXMODX_CHECKOUT" >&2
    exit 2
fi

upstream=$(cd "$1" && pwd)
revision=edfa842d75d261bce362d40642a8c9731f75529e
if [ "$(git -C "$upstream" rev-parse HEAD)" != "$revision" ]; then
    printf 'Expected AMX Mod X revision %s\n' "$revision" >&2
    exit 2
fi

root=$(cd "$(dirname "$0")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
mkdir "$scratch/src"
# git archive reads the pinned commit regardless of changes in the checkout.
git -C "$upstream" archive "$revision" compiler/libpc300 | tar -xf - -C "$scratch/src"
cp "$root/go.mod" "$root/go.sum" "$scratch/src/"
GOBIN="$scratch" go install modernc.org/ccgo/v4@v4.39.4

(cd "$root" && go build -o "$scratch/corestate" ./internal/cmd/corestate)

cd "$scratch/src/compiler/libpc300"
iconv -f latin1 -t utf8 sclist.c > sclist.utf8
mv sclist.utf8 sclist.c

# The upstream compiler is built with a 32-bit C long. Pawn's public cell
# constants must keep those values when generating for 64-bit Go targets.
python3 - <<'PY'
from pathlib import Path

path = Path("sc1.c")
text = path.read_text()
text = text.replace('add_constant("cellmax",LONG_MAX', 'add_constant("cellmax",INT32_MAX')
text = text.replace('add_constant("cellmin",LONG_MIN', 'add_constant("cellmin",INT32_MIN')
# The read API reserves one extra byte for the trailing NUL.
text = text.replace("unsigned char tstring[128];", "unsigned char tstring[129];")
text = text.replace("pc_readsrc(fsrc,tstring,sizeof tstring);",
                    "pc_readsrc(fsrc,tstring,sizeof tstring-1);")
path.write_text(text)
PY

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
    goos=${target%/*}
    goarch=${target#*/}
    filename=core_${goos}_${goarch}.go
    platform_flags=
    if [ "$goos" = linux ]; then
        platform_flags=-DLINUX
    fi
    GOOS="$goos" GOARCH="$goarch" "$scratch/ccgo" \
        --package-name=engine --no-packed-warning \
        -DHAVE_STDINT_H -D_GNU_SOURCE -DNO_MAIN $platform_flags -I. -o "$filename" \
        sc1.c sc2.c sc3.c sc4.c sc5.c sc6.c sc7.c scvars.c scmemfil.c \
        scstate.c sclist.c sci18n.c libpawnc.c memfile.c sp_symhash.c
    python3 "$root/scripts/port-core.py" "$filename"
    "$scratch/corestate" "$filename"
    gofmt -w "$filename"
done

cp core_*.go "$root/internal/engine/"
