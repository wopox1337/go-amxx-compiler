#!/bin/sh
# Combine Go tests and instrumented CLI subprocesses into one statement profile.
set -eu

if [ "$#" -ne 1 ]; then
    printf '%s\n' "Usage: $0 COVERPROFILE" >&2
    exit 2
fi
profile=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
root=$(cd "$(dirname "$0")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
mkdir "$scratch/unit" "$scratch/commands" "$scratch/bin"

cd "$root"
export CGO_ENABLED=0
extension=$(go env GOEXE)
go build -cover -coverpkg=./... -o "$scratch/bin/" ./cmd/amxxpc ./cmd/compile
export AMXX_GO_COMPILER="$scratch/bin/amxxpc$extension"
export AMXX_GO_BATCH="$scratch/bin/compile$extension"
export GOCOVERDIR="$scratch/commands"

go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./... > "$scratch/packages"
while IFS= read -r package; do
    [ -n "$package" ] || continue
    directory=$(go list -f '{{.Dir}}' "$package")
    test_binary="$scratch/test$extension"
    go test -c -coverpkg=./... -o "$test_binary" "$package"
    # Concurrent subprocess exits can race to publish the same coverage metadata.
    (cd "$directory" && "$test_binary" -test.gocoverdir="$scratch/unit" -test.parallel=1)
done < "$scratch/packages"

go tool covdata textfmt -i="$scratch/unit,$scratch/commands" -o="$profile"
go tool cover -func="$profile" | tail -n 1
