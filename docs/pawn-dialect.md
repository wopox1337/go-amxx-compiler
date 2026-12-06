# Pawn dialect and lossless syntax contract

This is the input contract for the lexer, CST, formatter, linter, and language server. It is not a new compiler grammar. The default dialect is AMX Mod X 1.10 as shipped at [upstream `edfa842`](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e), with intentional changes from this repository tracked separately. The [compatibility release](https://github.com/wopox1337/go-amxx-compiler/releases/tag/v0.2.0) is the original-behavior anchor. The compiler consumes a *preprocessed* stream; the tools must represent the original editable source, including text the compiler did not see.

## Token boundaries

| Input | Contract |
| --- | --- |
| Names and keywords | Match case-sensitively. Provide a dialect keyword table from [the pinned lexer](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/compiler/libpc300/sc2.c), not a SourcePawn/C keyword list. Preserve the full spelling even when the compiler warns and truncates a long name. Preserve public names prefixed with `@`; a standalone `@` or `_` is not an ordinary identifier. |
| Tags, labels and colons | Keep a colon distinct from the adjacent name, preserving their exact adjacency. A parser can interpret `Float:value`, an enum tag, `_:expr`, or a label contextually. Do not decide that every colon is a tag: cases, conditional expressions, and `::` have their own roles. |
| Operators and punctuation | Match the longest applicable spelling first, including `>>>=`, `>>>`, `...`, `..`, and `::`. Retain explicit semicolons as tokens. Do not concatenate across whitespace, comments, or physical line joins to manufacture a raw token. Parser/preprocessor overlays may see different token boundaries. |
| Numeric literals | Distinguish integer and rational spellings, keep the full spelling, and leave semantic conversion and overflow policy to the compiler/dialect. The baseline integer scanner recognizes decimal, binary (`0b`), and hexadecimal (`0x`) spellings, including underscores. Rational literals require digits on both sides of the dot. The leading unary sign is a separate operator. `#pragma rational` changes the interpretation of rational values, not the underlying source spelling. |
| Strings and characters | Preserve the entire literal, including quotes and prefixes. For the AMXX default, double-quoted strings are unpacked; `!"..."` is packed, the control-character prefix denotes raw spelling, and combined prefixes are possible. A single-quoted character has its own token category, even though the compiler produces an integer. Recognize actual literal escapes before interpreting comment-like text inside. Do not merge concatenated source segments. |

Pawn semantics must not be inferred from similar-looking SourcePawn, C, or Go forms. In particular `Float:` is a Pawn cell tag, `@name` has AMXX/Pawn semantics, `[]` and `{}` accesses can differ for packed characters, and macros are pattern replacements, not the C macro model. Treat Nova and other compiler forks as explicit profiles only once their individual differences are verified. Version-specific SDK symbols are not lexer keywords.

## Physical lines, directives, and mutable modes

- Retain the original bytes of each directive, including its `#`, arguments, comments, and physical line ends. Distinguish a logical directive with continuation from separate physical lines. A backslash continuation is not the literal-control-character setting; do not strip it or convert it to a caret.
- Preserve include spellings (`"local.inc"`, `<sdk>`, and optional include forms), macro patterns and replacement text (including `%1` parameters), inactive conditional branches, unfamiliar pragmas, and malformed/incomplete directive lines. Neither the lexer nor a CST pass resolves includes, executes directives, expands macros, or discards inactive text. A separate compilation-aware overlay may do so with explicit inputs.
- AMXX starts with caret escapes (e.g. `^"`, `^n`) by default. CLI escape options or an effective `#pragma ctrlchar` can change this. An empty `#pragma ctrlchar` restores the invocation's starting control character, not invariably caret. A lexical pass may track a locally recognizable, definitely active setting. If a change depends on an include or uncertain conditional branch, preserve the bytes and surface uncertainty; do not rewrite sensitive literals using a guessed mode.
- `#pragma semicolon 0` allows context-dependent newline termination; `#pragma semicolon 1` requires explicit statement separators where the compiler grammar calls for them. The initial setting can also vary by invocation. Never synthesize raw semicolon tokens or delete line endings. A virtual parser terminator is a separate zero-width event at a physical source boundary; a join, continuation, or incomplete expression is not automatically a statement break.
- Support for an active compiler pragma (e.g. this project's scoped warning controls) is separate from recognizing and preserving its spelling. Unknown directives must remain round-trippable and may be diagnosed by a selected compiler profile. Never move a pragma, newline, or macro fragment if its semantic effect is unknown.

## Ranges, trivia, and errors

1. Source is a named byte buffer. All raw spans are zero-based, half-open byte ranges `[start,end)` in that buffer, never offsets into a normalized or preprocessed copy. Require `0 <= start <= end <= len(source)`. A composite raw range spans the original bytes, not a reconstruction. Cross-file expansion provenance uses separate file/range pairs.
2. Nonempty raw tokens and trivia, in source order, partition the whole buffer with no gaps or overlaps. Concatenating their raw slices must reproduce it byte-for-byte, including BOM if present, CRLF, tabs, whitespace, comments, unknown bytes and missing final newline. Emit EOF as a zero-width item at `len(source)`. A CST may attach trivia but must store or reference each raw range exactly once; synthetic/missing nodes do not contribute bytes.
3. Keep distinct trivia classes for whitespace, physical line breaks, line comments, block comments, and line continuations. Recognize CRLF as one physical line break occupying two bytes. Compiler-reported or remapped source positions are not raw spans: diagnostics and protocols translate through the source line map. Map editor UTF-16 columns separately; byte columns and UTF-16 columns are not interchangeable. Invalid UTF-8 bytes must remain present independently of a presentation-layer replacement character.
4. Unknown or unterminated input becomes an error/unknown token or trivia fragment with a bounded raw span. Lexing must make progress and end at EOF even on arbitrary incomplete editor buffers. A formatter must preserve uncertain regions or decline to format; it must not “fix” them by dropping bytes. Lint should not ascribe active semantics to unexpanded or unresolved branches.

## Acceptance and fixtures

Run `go test ./internal/compat -run '^TestPawnDialectFixtures$'` (optionally with `AMXX_REFERENCE` pointing to the pinned original compiler). The fixtures in [`internal/compat/testdata/dialect`](../internal/compat/testdata/dialect) establish the compiler side: caret quotes vs comment markers, packed/raw literals, tags and public names, continued macro patterns, include-controlled branches, control-character changes/reset with CRLF, and strict versus optional semicolons.

The lexer and CST issues must reuse these raw fixtures for exact-byte reconstruction, plus independent arbitrary-byte, BOM, missing-final-newline and malformed examples. For range tests, the UTF-8 bytes of `aπ\r\nZ` place `π` at `[1,3)`, CRLF at `[3,5)`, and `Z` at `[5,6)`. EOF is `[6,6)`. This tests byte offsets independently of whether that source compiles. [`raw-ranges.json`](../internal/compat/testdata/dialect/raw-ranges.json) supplies byte anchors that additionally cover a BOM, a trailing invalid UTF-8 byte, and no final newline. Its partitions are byte assertions, not a required final grouping of syntax tokens.

## Why raw Pawn tokens do not come from Tree-sitter

Use the Go lexer for exact bytes and trivia. It has no C dependency and uses the
same contract on native Go and WASI. Evaluate Tree-sitter separately for editor
structure and error recovery; a recovered syntax tree does not determine whether
a formatter may rewrite a byte range.

We checked the upstream [SourcePawn grammar at `2ef2d38`](https://github.com/nilshelmig/tree-sitter-sourcepawn/commit/2ef2d389c29b952f8b23909783f7d3c7972046f5)
with [Tree-sitter 0.25.10](https://github.com/tree-sitter/tree-sitter/releases/tag/v0.25.10)
against the pinned AMXX SDK in [AMX Mod X at `edfa842`](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e/plugins).
It produced at least one ERROR or missing node in 44 of 74 scripts and 9 of 66
includes, parsing each file as raw source. These are recovery counts, not counts
of unsupported language features. The two compiler-accepted fixtures
`caret_optional.sma` and `escape_and_include.sma` also produce errors: the latter
first flags the caret-escaped quote after a definite `#pragma ctrlchar` reset.
The actively rejected strict-semicolon fixture parses without an error, so raw
grammar success is not a substitute for AMXX compilation.

Tree-sitter remains a candidate for structural navigation if its spans are
validated against the Pawn lexer and the target corpus. Neither mode directives
nor inactive bytes should be rewritten just because a structural parser
recovers a nearby declaration.
