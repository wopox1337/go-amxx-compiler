# Tree-sitter AMXX Pawn

An experimental Tree-sitter grammar for `.sma` and `.inc` files in AMX Mod X.
It produces editor syntax trees; it does not compile Pawn or decide whether a
program is valid for a particular compiler version.

The grammar is derived from [tree-sitter-sourcepawn at
`2ef2d38`](https://github.com/nilshelmig/tree-sitter-sourcepawn/commit/2ef2d389c29b952f8b23909783f7d3c7972046f5).
It retains the original authors' MIT license. The separate `amxxpawn` language
name allows both grammars to be installed at once.

## What this preview covers

- Caret escapes in strings and characters, raw and packed strings, and
  common backslash escapes found after a control-character pragma.
- Legacy tags, public names prefixed with `@`, and continued macro directives.
- Fixed-size array returns, untyped variadic declarations, and switch ranges
  such as `case 0..6:`.
- `public stock const` declarations, ordinary identifiers named `String`, and
  packed cell-size expressions such as `(17 char)`.
- Empty dimension selectors in expressions such as `sizeof table[]` and
  macro calls in array initializers without assuming a macro expansion.
- Syntax trees for incomplete files, including malformed inactive branches.

The parser deliberately does not resolve includes, evaluate conditionals or
track the exact effect of arbitrary `#pragma ctrlchar` arguments. It accepts
both common escape conventions for structural editing; the compiler remains
authoritative. Tooling that rewrites source should use a lossless byte lexer for
trivia and uncertain ranges instead of treating recovered tree nodes as exact
source tokens. Strict `#pragma semicolon 1` is enforced by AMXX, not this parser.

## Run locally

Install [Tree-sitter CLI 0.25.10](https://github.com/tree-sitter/tree-sitter/releases/tag/v0.25.10),
Node.js and a C compiler. Run:

```sh
bash scripts/check.sh
tree-sitter parse test/fixtures/legacy.sma
```

The generated parser is intentionally not checked in. Use
`tree-sitter generate --abi 15` before embedding the C parser.

## Initial corpus comparison

The input was the 140 files under `plugins/` in [AMX Mod X
`edfa842`](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e/plugins).
Each file was parsed independently without preprocessing. Counts are files with
at least one Tree-sitter error or missing node.

| Grammar | Scripts | Includes | Total |
| --- | ---: | ---: | ---: |
| Upstream SourcePawn `2ef2d38` | 44 / 74 | 9 / 66 | 53 / 140 |
| AMXX Pawn preview | 3 / 74 | 2 / 66 | 5 / 140 |

This is a structural recovery metric, not a measure of full dialect
compatibility. Remaining examples include optional statement boundaries and
mode-dependent literals. The corpus is not redistributed here. To reproduce
the report with a local checkout of Tree-sitter 0.25.10 and the SDK:

```sh
tree-sitter generate --abi 15
ts=/path/to/tree-sitter/lib
sdk=/path/to/amxmodx/plugins
cc -D_DEFAULT_SOURCE -O2 -I"$ts/include" -I"$ts/src" -Isrc \
  scripts/corpus.c src/parser.c src/scanner.c "$ts/src/lib.c" -o /tmp/amxx-corpus
find "$sdk" -type f \( -name '*.sma' -o -name '*.inc' \) -print0 \
  | xargs -0 /tmp/amxx-corpus | awk -F '\t' '{n++; if ($1+$2>0) bad++} END {print bad "/" n}'
```
