#!/bin/sh
# Test locally built release assets on the Linux amd64 packaging runner.
set -eu

if [ "$#" -ne 2 ]; then
    printf '%s\n' "Usage: $0 VERSION OUTPUT_DIRECTORY" >&2
    exit 2
fi
version=$1
case "$version" in
    ''|*[!0-9A-Za-z._-]*) printf '%s\n' 'Invalid package version.' >&2; exit 2 ;;
esac
output=$(cd "$2" && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
root="amxxpc-$version"
common='LICENSE NOTICE README.md THIRD-PARTY-NOTICES.txt docs/pawn-cli.md docs/pawnfmt-cli.md docs/pawnlint.md'
native='amxxpc compile pawn pawnfmt pawnlint'
wasi='amxxpc.wasm pawn.wasm pawnfmt.wasm pawnlint.wasm run-wasi.mjs'

manifest="$output/SHA256SUMS"
(
    cd "$output"
    shasum -a 256 -c SHA256SUMS
)
printf '%s\n' "$root-linux-amd64.tar.gz" "$root-linux-arm64.tar.gz" \
    "$root-darwin-amd64.tar.gz" "$root-darwin-arm64.tar.gz" "$root-windows-amd64.zip" \
    "$root-wasip1-wasm.tar.gz" "$root-wasip1-wasm.wasm" | LC_ALL=C sort > "$scratch/expected"
awk '{print $2}' "$manifest" | LC_ALL=C sort > "$scratch/actual"
diff -u "$scratch/expected" "$scratch/actual"

expected() { printf '%s\n' "$@" | LC_ALL=C sort > "$scratch/expected"; }
actual() { LC_ALL=C sort > "$scratch/actual"; }
for platform in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do
    expected $native $common
    tar -tzf "$output/$root-$platform.tar.gz" | actual
    diff -u "$scratch/expected" "$scratch/actual"
done
expected amxxpc.exe compile.exe pawn.exe pawnfmt.exe pawnlint.exe $common
unzip -Z1 "$output/$root-windows-amd64.zip" | actual
diff -u "$scratch/expected" "$scratch/actual"
expected $wasi $common
tar -tzf "$output/$root-wasip1-wasm.tar.gz" | actual
diff -u "$scratch/expected" "$scratch/actual"

mkdir "$scratch/native" "$scratch/wasi"
tar -xzf "$output/$root-linux-amd64.tar.gz" -C "$scratch/native"
tar -xzf "$output/$root-wasip1-wasm.tar.gz" -C "$scratch/wasi"
cmp "$output/$root-wasip1-wasm.wasm" "$scratch/wasi/amxxpc.wasm"
cd "$scratch"
printf '%s\n' 'public probe() {' 'return 42;' '}' > plugin.sma
cp plugin.sma original.sma
printf '%s\n' '#pragma semicolon 1' 'enum Badge:BadgeCount { FirstBadge };' \
    'public badge(value) { return _:Badge:Badge:value; }' > tagged.sma
printf '%s\n' '{"rules":{"tags.repeated-cast":"warning"}}' > lint.json

run_wasi() {
    module=$1
    shift
    node --no-warnings ./wasi/run-wasi.mjs "./wasi/$module.wasm" "$@"
}
compare_finding() {
    want=$1
    command=$2
    shift 2
    n=0 w=0
    "./native/$command" "$@" > native.stdout 2> native.stderr || n=$?
    run_wasi "$command" "$@" > wasi.stdout 2> wasi.stderr || w=$?
    test "$n" = "$want"
    test "$w" = "$want"
    cmp native.stdout wasi.stdout
    cmp native.stderr wasi.stderr
}
compare_finding 1 pawnfmt --check plugin.sma
compare_finding 1 pawnlint -config lint.json -format json tagged.sma
compare_finding 1 pawn check plugin.sma
cmp original.sma plugin.sma
./native/pawn build plugin.sma -d0 -onative.amxx
run_wasi pawn build plugin.sma -d0 -owasi.amxx
cmp native.amxx wasi.amxx
