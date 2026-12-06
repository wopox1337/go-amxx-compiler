# Raw Pawn concrete syntax

`internal/syntax.Parse(name, source, options)` turns the lossless Go lexer
into an editable concrete syntax tree. The parser does not run the compiler
or load SDK files. This is the tree for a formatter, editor, or future
semantic pass, not an alternative test for whether a plugin compiles.

- `Tree.Lexed` contains the original buffer, lexer items, physical line map,
  directive ranges, and lexical diagnostics. Treat this buffer as immutable
  while using the tree.
- The root covers the entire file. In source order, `TokenNode` leaves
  reference each indexed lexer item exactly once, including BOM, comments,
  whitespace, invalid UTF-8, continuations, and EOF. Other node spans are
  half-open byte ranges covering their children contiguously. Concatenating
  the raw slices of token leaves reproduces the exact original bytes.
- Function declarations, parameters, variable declarations, enum members,
  blocks, common control-flow statements, and expressions have structural
  nodes. Use raw token spellings, not normalized strings. A comparison chain
  such as `0 <= id < max` is one node with ordered operands, not two nested
  C-style binary comparisons. Packed-character `{}` accesses, tagged values,
  named arguments, and source string concatenation retain their delimiters.
- Directives own their raw logical lines. `#if` groups have distinct branch
  nodes, but no arm is declared active. A macro is not expanded, and a
  directive embedded midway through a declaration or expression can interrupt
  its structural recovery rather than being moved, interpreted, or discarded.
- A missing delimiter is a zero-width `MissingNode`. An accepted optional
  separator is an `ImplicitEndNode`, never an inserted semicolon. Stray or
  malformed input can produce `ErrorNode` or lexer flags; the original bytes
  still belong to ordinary token leaves. Depth and operator-chain limits
  allow the parser to recover on unusually nested editor input.
- The parser's local model recognizes definite `#pragma semicolon 0/1`.
  Unresolved includes and branch-dependent changes suppress assumptions about
  strict semicolon requirements. `Lexed.Items` independently mark uncertain
  escape modes. Raw parsing cannot settle mode changes introduced by a macro
  or determine what a construct means after includes and expansions.

Do not reformat a region merely because it has a structural node. In
particular, treat error nodes, uncertain tokens, directives, inactive or
unknown branches, and implicit terminators as preservation boundaries until
a caller can prove that its edit is safe. Compiler diagnostics and bytecode
are unchanged. See [the dialect contract](pawn-dialect.md) for the pinned
Pawn version and raw fixture definitions.

```sh
go test ./internal/syntax
go test ./internal/syntax -run='^$' -fuzz=FuzzCSTLossless -fuzztime=15s
```
