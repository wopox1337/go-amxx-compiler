#!/bin/sh
# Execute a Go-compiled plugin in the original 32-bit AMX virtual machine.
set -eu

if [ "$#" -ne 2 ]; then
    printf '%s\n' "Usage: $0 AMXMODX_CHECKOUT GO_AMXXPC" >&2
    exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
upstream=$(cd "$1/compiler/amxxpc" && pwd)
compiler=$(cd "$(dirname "$2")" && pwd)/$(basename "$2")
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM

"${CXX:-c++}" -m32 -std=c++11 -DAMX_ANSIONLY -DAMX_NODYNALOAD -DHAVE_STDINT_H \
    -I"$upstream" "$upstream/amx.cpp" "$root/internal/compat/testdata/vm_check.cpp" \
    -lz -o "$scratch/check"
cp "$root/internal/compat/testdata/vm_probe.sma" "$scratch/"
cd "$scratch"
for mode in -d0 -d3 -C+; do
    "$compiler" vm_probe.sma "$mode" -oresult
    ./check result.amxx
done
