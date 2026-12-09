#!/bin/sh
# Execute compiled plugins in the original 32-bit AMX virtual machine.
# Optionally compare the same public returns against the original compiler
# Go is required to build the fixture-only post-return optimizer check.
# by setting AMXX_VM_REFERENCE to its executable. On hosts that cannot run
# i386 directly, set AMXX_VM_RUNNER to an emulator such as qemu-i386.
set -eu

if [ "$#" -ne 2 ]; then
    printf '%s\n' "Usage: $0 AMXMODX_CHECKOUT GO_AMXXPC" >&2
    exit 2
fi
root=$(cd "$(dirname "$0")/.." && pwd)
sdk=$(cd "$1" && pwd)
upstream="$sdk/compiler/amxxpc"
compiler=$(cd "$(dirname "$2")" && pwd)/$(basename "$2")
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM

"${CXX:-c++}" -m32 -std=c++11 -DAMX_ANSIONLY -DAMX_NODYNALOAD -DHAVE_STDINT_H \
    -I"$upstream" "$upstream/amx.cpp" "$root/internal/compat/testdata/vm_check.cpp" \
    -lz -o "$scratch/check"
reference=
if [ -n "${AMXX_VM_REFERENCE:-}" ]; then
    reference=$(cd "$(dirname "$AMXX_VM_REFERENCE")" && pwd)/$(basename "$AMXX_VM_REFERENCE")
fi
for source in vm_probe.sma vm_inventory.sma vm_enum_initializers.sma vm_optimizer_effects.sma \
    vm_optimizer_source_origin.sma vm_optimizer_raw_reload.inc vm_zero_push_probe.sma \
    vm_zero_push_before.inc vm_zero_push_after.inc; do
    cp "$root/internal/compat/testdata/$source" "$scratch/"
done
cd "$scratch"

# amxxpc may need its shared library beside the executable.
build() (
    dir=$(dirname "$1")
    export LD_LIBRARY_PATH="$dir${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
    "$@"
)
run_vm() {
    if [ -n "${AMXX_VM_RUNNER:-}" ]; then
        "$AMXX_VM_RUNNER" ./check "$@"
    else
        ./check "$@"
    fi
}
check() {
    compare=$1
    shift
    build "$compiler" "$fixture" "$mode" -oresult ${fixture_define:+"$fixture_define"}
    run_vm result.amxx "$@" > got.log
    cat got.log
    if [ "$compare" = yes ] && [ -n "$reference" ]; then
        rm result.amxx
        build "$reference" "$fixture" "$mode" -oresult ${fixture_define:+"$fixture_define"}
        run_vm result.amxx "$@" > want.log
        diff -u want.log got.log
    fi
    rm result.amxx
}

for mode in -d0 -d1 -d2 -d3 -C+; do
    fixture=vm_probe.sma
    # This fixture includes Go's documented local-constant shadowing fix;
    # the original compiler intentionally does not produce the same result.
    check no
    fixture=vm_inventory.sma
    check yes inventory_points 0 0 inventory_points 5 21 inventory_points 15 30 inventory_format 3 531
    fixture=vm_enum_initializers.sma
    check yes enum_initializer 0 -7 enum_initializer 1 0 enum_initializer 2 0 \
        enum_initializer 3 30 enum_initializer 4 -7 enum_initializer 5 6
    fixture=vm_optimizer_effects.sma
    check yes --effects
    fixture=vm_optimizer_source_origin.sma
    check yes optimizer_source_origin 0 3 optimizer_source_origin 1 7
    fixture_define=ADD_RELOAD=1
    check yes optimizer_source_origin 0 3 optimizer_source_origin 1 7
    unset fixture_define
done

# Hand-written fixture pair only. Keep the compiler path ordinary.
# Both variants execute the pinned interpreter with the same native and
# mutation trace, keeping the cold alternate branch in the test as well.
for alignment in -A4 -A16; do
    build "$compiler" vm_zero_push_probe.sma -d0 -C- "$alignment" -oresult
    run_vm result.amxx --zero-push > zero-push-before.log
    rm result.amxx
    build "$compiler" vm_zero_push_probe.sma -d0 -C- "$alignment" -oresult USE_IMMEDIATE_PUSH=1
    run_vm result.amxx --zero-push > zero-push-after.log
    diff -u zero-push-before.log zero-push-after.log
    printf '%s\n' "Matched original VM zero-push traces at $alignment"
    cat zero-push-after.log
    rm result.amxx
done

# Use only the scratch directory on WASI, where the parent SDK is not preopened.
# The same unmodified stock source is executed with both compiler outputs;
# the format and HUD natives are fixture witnesses, not a DoD server.
mkdir -p stock
cp "$sdk/plugins/dod/stats.sma" stock/stats.sma
cp -R "$sdk/plugins/include" stock/include
for alignment in -A4 -A16; do
    build "$compiler" stock/stats.sma -istock/include -d0 -C- "$alignment" -ostock/result
    run_vm stock/result.amxx --stock-dod > stock/go.log
    cat stock/go.log
    if [ -n "$reference" ]; then
        rm stock/result.amxx
        build "$reference" stock/stats.sma -istock/include -d0 -C- "$alignment" -ostock/result
        run_vm stock/result.amxx --stock-dod > stock/reference.log
        diff -u stock/reference.log stock/go.log
        printf '%s\n' "Matched original VM stock DoD round_end traces at $alignment"
    fi
    rm stock/result.amxx
done

# The optimizer prototype is never selected by the CLI. This test invokes its
# explicitly observed, plain-image path and executes both artifacts here.
(cd "$root" && AMXX_UPSTREAM="$sdk" AMXX_RETURN_JUMP_VM_CHECK="$scratch/check" go test ./internal/engine -run '^(TestOptimizerReturnJumpBenchmark|TestStockZeroPushLayout)$' -count=1 -v)
(cd "$root" && AMXX_UPSTREAM="$sdk" AMXX_RETURN_JUMP_VM_CHECK="$scratch/check" go test ./compiler -run '^TestCompileExperimentalOriginalVM$' -count=1 -v)
