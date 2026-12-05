#!/bin/sh
# Build the original C/C++ compiler at the revision used for compatibility tests.
set -eu

if [ "$#" -ne 2 ]; then
    printf '%s\n' "Usage: $0 AMXMODX_CHECKOUT OUTPUT_DIRECTORY" >&2
    exit 2
fi

upstream=$(cd "$1" && pwd)
revision=edfa842d75d261bce362d40642a8c9731f75529e
if [ "$(git -C "$upstream" rev-parse HEAD)" != "$revision" ]; then
    printf 'Expected AMX Mod X revision %s\n' "$revision" >&2
    exit 2
fi

mkdir -p "$2"
build=$(cd "$2" && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
mkdir "$scratch/zlib"
printf '#include <zlib.h>\n' > "$scratch/zlib/zlib.h"
printf '#define AMXX_VERSION "1.10.0"\n' > "$scratch/amxmodx_version.h"

case $(uname -s) in
    Darwin) library=amxxpc32.dylib; library_flags=-dynamiclib; loader_flags= ;;
    Linux) library=amxxpc32.so; library_flags=-shared; loader_flags=-ldl ;;
    *) printf '%s\n' 'The reference build supports Linux and macOS.' >&2; exit 2 ;;
esac

cd "$upstream/compiler/libpc300"
"${CC:-cc}" $library_flags -std=gnu99 -fPIC -O0 -g \
    -Wno-implicit-function-declaration -Wno-int-conversion \
    -DNO_MAIN -DPAWNC_DLL -DHAVE_STDINT_H -D_GNU_SOURCE -I. \
    sc1.c sc2.c sc3.c sc4.c sc5.c sc6.c sc7.c scvars.c scmemfil.c \
    scstate.c sclist.c sci18n.c pawncc.c libpawnc.c prefix.c memfile.c sp_symhash.c \
    -lm -o "$build/$library"

cd "$upstream/compiler/amxxpc"
"${CXX:-c++}" -std=c++11 -O0 -g -DAMX_ANSIONLY -DAMX_ALIGN -I"$scratch" \
    amxxpc.cpp amx.cpp Binary.cpp -lz $loader_flags -o "$build/amxxpc"
