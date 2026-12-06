#!/bin/sh
# Build the original C/C++ compiler at the revision used for compatibility tests.
set -eu

if [ "$#" -lt 2 ] || [ "$#" -gt 3 ]; then
    printf '%s\n' "Usage: $0 AMXMODX_CHECKOUT OUTPUT_DIRECTORY [windows/amd64]" >&2
    exit 2
fi

upstream=$(cd "$1" && pwd)
target=${3:-native}
revision=edfa842d75d261bce362d40642a8c9731f75529e
if [ "$(git -C "$upstream" rev-parse HEAD)" != "$revision" ]; then
    printf 'Expected AMX Mod X revision %s\n' "$revision" >&2
    exit 2
fi

mkdir -p "$2"
build=$(cd "$2" && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
printf '#define AMXX_VERSION "1.10.0"\n' > "$scratch/amxmodx_version.h"

# Build from the pinned revision even when the checkout has local edits.
git -C "$upstream" archive "$revision" compiler third_party/zlib | tar -xf - -C "$scratch"
if [ "$target" = windows/amd64 ]; then
    # MinGW provides stdint.h and does not need the legacy MSVC typedefs.
    sed 's/^#ifdef WIN32/#if defined(_MSC_VER)/' "$scratch/compiler/amxxpc/Binary.h" > "$scratch/Binary.h"
    mv "$scratch/Binary.h" "$scratch/compiler/amxxpc/Binary.h"

    cd "$scratch/compiler/libpc300"
    "${CC:-x86_64-w64-mingw32-clang}" -shared -std=gnu99 \
        -Wno-int-conversion -Wno-implicit-function-declaration \
        -DNO_MAIN -DPAWNC_DLL -DHAVE_STDINT_H -Dstricmp=_stricmp -I. \
        sc1.c sc2.c sc3.c sc4.c sc5.c sc6.c sc7.c scvars.c scmemfil.c \
        scstate.c sclist.c sci18n.c pawncc.c libpawnc.c prefix.c memfile.c sp_symhash.c \
        -o "$build/amxxpc32.dll"

    for file in adler32 compress crc32 deflate trees zutil; do
        "${CC:-x86_64-w64-mingw32-clang}" -std=gnu99 -Wno-deprecated-non-prototype -c \
            "$scratch/third_party/zlib/$file.c" -o "$scratch/$file.o"
    done
    cd "$scratch/compiler/amxxpc"
    "${CXX:-x86_64-w64-mingw32-clang++}" -std=c++11 -static \
        -DAMX_ANSIONLY -DAMX_ALIGN -DHAVE_STDINT_H -D_MBCS \
        -I"$scratch/third_party" -I"$scratch" amxxpc.cpp amx.cpp Binary.cpp \
        "$scratch"/*.o -o "$build/amxxpc.exe"
    exit
fi
if [ "$target" != native ]; then
    printf 'Unsupported reference target %s\n' "$target" >&2
    exit 2
fi

abi_flags=
platform_flags=
case $(uname -s) in
    Darwin)
        library=amxxpc32.dylib
        library_flags=-dynamiclib
        loader_flags=
        # The official compiler uses an ILP32 ABI even though this local
        # macOS toolchain uses LP64. Preserve the two public cell constants.
        sed -i '' -e 's/"cellmax",LONG_MAX/"cellmax",INT32_MAX/' \
            -e 's/"cellmin",LONG_MIN/"cellmin",INT32_MIN/' \
            "$scratch/compiler/libpc300/sc1.c"
        ;;
    Linux)
        library=amxxpc32.so
        library_flags=-shared
        loader_flags=-ldl
        platform_flags=-DLINUX
        abi_flags=-m32
        ;;
    *) printf '%s\n' 'The reference build supports Linux and macOS.' >&2; exit 2 ;;
esac

cd "$scratch/compiler/libpc300"
"${CC:-cc}" $abi_flags $library_flags -std=gnu99 -fPIC -O0 -g \
    -Wno-implicit-function-declaration -Wno-int-conversion \
    -DNO_MAIN -DPAWNC_DLL -DHAVE_STDINT_H -D_GNU_SOURCE $platform_flags -I. \
    sc1.c sc2.c sc3.c sc4.c sc5.c sc6.c sc7.c scvars.c scmemfil.c \
    scstate.c sclist.c sci18n.c pawncc.c libpawnc.c prefix.c memfile.c sp_symhash.c \
    -lm -o "$build/$library"

for file in adler32 compress crc32 deflate trees zutil; do
    "${CC:-cc}" $abi_flags -std=gnu99 -DHAVE_UNISTD_H -include stdio.h -c \
        "$scratch/third_party/zlib/$file.c" -o "$scratch/$file.o"
done
cd "$scratch/compiler/amxxpc"
"${CXX:-c++}" $abi_flags -std=c++11 -O0 -g -DAMX_ANSIONLY -DAMX_ALIGN -DHAVE_STDINT_H -I"$scratch/third_party" -I"$scratch" \
    amxxpc.cpp amx.cpp Binary.cpp "$scratch"/*.o $loader_flags -o "$build/amxxpc"
