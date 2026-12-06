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
