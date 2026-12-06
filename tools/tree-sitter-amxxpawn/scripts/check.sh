#!/usr/bin/env bash
# Required: Tree-sitter CLI 0.25.10, Node.js and a C compiler.
set -euo pipefail
cd "$(dirname -- "${BASH_SOURCE[0]}")/.."
cli="${TREE_SITTER:-tree-sitter}"
"$cli" generate --abi 15
"$cli" parse -q test/fixtures/legacy.sma test/fixtures/ctrlchar.sma test/fixtures/api.inc test/fixtures/range.sma test/fixtures/packing.sma test/fixtures/array-shapes.sma
output=$("$cli" parse test/fixtures/recovery.sma 2>&1) && {
  printf 'Expected the inactive malformed branch to remain visible as a recovery node.\n' >&2
  exit 1
}
grep -Eq '(MISSING|ERROR)' <<<"$output"
grep -q 'function_definition' <<<"$output"
echo 'AMXX Pawn grammar smoke passed.'
