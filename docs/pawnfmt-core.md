# Pawn formatter core

The core reformats whitespace in raw AMX Mod X Pawn without expanding
macros or executing the compiler. It uses the [lossless CST](pawn-cst.md)
to distinguish statement blocks and enums from packed-character indexing,
tag lists, initializers, and expressions.

```go
result, err := pawnfmt.Format("plugin.sma", source, pawnfmt.Options{
    Indent: pawnfmt.Spaces,
    Width:  2,
    Braces: pawnfmt.SpaceBraces,
})
```

The default is four spaces per level and unchanged inline brace spacing.
Space widths from 1 to 16 are accepted. Tab indentation uses one literal
tab per level; the editor controls its display width. Statements nested in
a block and unbraced control-flow bodies get one extra level. Brace-only
lines align with their owning block. The optional brace setting inserts one
space before eligible inline opening braces but does not move them to other
lines. It is disabled when the raw file contains a macro definition or
include, since a macro can depend on the exact text at an inline brace gap.

## Safety boundary

- Edits change only leading spaces/tabs or an eligible horizontal brace gap.
  They do not change physical lines, including CRLF, a missing final newline,
  and the line values seen by `__LINE__` (even through macro expansion).
- Directives, conditional arms, lexer-uncertain lines, recovery regions, and
  continued lines are untouched. Unresolved includes make the escape mode
  uncertain until the source itself sets it definitively; there is no
  automatic exception for familiar include names. This deliberately limits
  the first formatter version on include-heavy sources.
- Multiline comments and literals stay byte-identical. Manually aligned
  expression and parameter continuations, semicolon choices, and existing
  brace line positions stay as written. Indentation warnings can change:
  Pawn measures alignment using its own configured tab width.
- Before returning edits, the formatter reparses the proposal. Non-spacing
  lexer items, physical line numbers, flags, directives, and structural
  nodes (including implicit terminators) must still agree. If the check
  fails, it returns the original bytes with `Withheld` set. A formatted
  result is not proof of compilability; compiler switches, expanded macros
  from an external prefix, and branch selection are outside the raw CST.

`Result.Edits` gives the original half-open byte ranges and replacement
strings for editors, check mode, or diagnostics. `pawnfmt.Preset` supplies
the options for the [documented style profiles](pawnfmt-cli.md#styles)
without changing the parse options. Configuration file discovery, spaces
between other punctuation, and full formatting after include resolution
are separate work.

```sh
go test ./internal/pawnfmt
go test ./internal/pawnfmt -run '^$' -fuzz FuzzFormatIdempotent -fuzztime 15s
AMXX_REFERENCE=/path/to/stock/amxxpc go test ./internal/pawnfmt -run TestFormattingPreservesStockImage
```

## Golden and compiler parity suite

The original fixtures in `internal/pawnfmt/testdata/golden` cover an AMXX
menu callback, optional and required semicolons, both escape modes, continued
macros, unknown conditional branches, `__LINE__`, packed access, inline
`else if` versus a nested next-line `if`, and malformed input. Each fixture
runs with LF, CRLF with BOM, and CRLF/CR without a final line break. The
matrix checks the golden bytes, raw token spellings and flags, edit ranges,
and a second pass with zero edits.

To also compare the pinned Linux C compiler's artifacts:

```sh
AMXX_REFERENCE=/path/to/stock/amxxpc \
AMXX_UPSTREAM=/path/to/amxmodx \
AMXX_UPSTREAM_182=/path/to/sdk182 \
AMXX_UPSTREAM_190=/path/to/sdk190 \
go test ./internal/pawnfmt -run 'TestGoldenStockImageMatrix|TestUpstreamStockImageCorpus' -v
```

The standalone fixtures exercise debug levels `-d0`, `-d2`, and `-d3`;
the mode fixture compiles both conditional arms. One pinned compiler builds
the menu with each supplied SDK. Comparison requires identical AMXX
containers except for [legacy surplus after the debug
tables](https://github.com/alliedmodders/amxmodx/issues/922). If those bytes
differ, the executable image, memory size, and every debug record still need
to match byte-for-byte.

The optional upstream corpus reads three plugins directly from your pinned
checkout, without vendoring them. Unresolved includes may correctly cause
zero edits, while the authored menu fixture deliberately sets the control
character after its include so it exercises actual plugin edits.


## Opt-in strict layout

The `strict` preset is separate from the default whitespace-only formatter.
It additionally normalizes layout and adds semicolons where the raw
parser recorded implicit statement terminators. It compares the full CST
before and after, ignoring trivia positions and allowing only those
implicit-to-explicit terminator changes. Directives and comment contents
remain unchanged. Any unresolved include, unknown preprocessing context,
malformed source, or line-sensitive construct such as `__LINE__` withholds
the file. The pinned AMXX include evidence can allow a leading
`#include <amxmodx>`. Strict mode deliberately does not enforce spacing in
every multiline expression or rename identifiers.
