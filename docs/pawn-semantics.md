# Raw Pawn semantic index

The Go package `internal/semantic` builds an abstract tree and a source-navigation
index from the [lossless CST](pawn-cst.md). This is the first source-model slice,
not the AMXX compiler's preprocessed symbol table.

```go
index := semantic.Analyze(semantic.Source{Name: "plugin.sma", Bytes: input},
    semantic.Options{ResolveInclude: func(req semantic.IncludeRequest) (semantic.Source, bool) {
        source, ok := workspace.Lookup(req.From, req.Path, req.LocalSearch)
        return source, ok
    }})
```

The caller supplies the workspace/SDK lookup. It decides which include paths
are valid for the selected compiler version and how to search them. The index
does not read disk, use the network, or expand macros. A resolver should return
a canonical, stable `Source.Name` for the same source. Only straightforward
literal include operands reach the resolver; a nonliteral, malformed, or
continued operand may remain opaque.

## Read the index

- Each source occurrence retains its lossless CST and a smaller AST. An AST
  node links to its scope, guard, declarations, and references. All source
  locations use byte offsets into that occurrence. Follow `File.IncludedBy`
  through `Model.Includes` to see the exact path to a declaration in an include.
  Two include occurrences can have the same canonical source name but different
  guards and locations in the include graph. Recursive and over-budget include
  edges are recorded without descending into them.
- Value names, tags, and labels live in separate namespaces. The index tracks
  function/parameter, block, and `for` scopes, local declaration order, global
  and file-local static declarations, and a forward paired with a definition
  in the same guard. A tag has a case-sensitive identity even without an
  explicit declaration; a named enum or rational pragma can supply a jump
  target. This does not infer a Pawn value's type.
- `Resolved` means a unique raw candidate relative to the reference's guard.
  `Conditional` means that compatible arms may produce different results.
  `Ambiguous` means several candidates survive the modeled lexical lookup.
  `Unknown` includes cases where missing input prevents a conclusion.
  `Unresolved` means no candidate was found in the modeled sources, not
  that AMXX would diagnose an undefined symbol.
- Inspect `MacroStatus` **separately** before treating a value binding as the
  actual code. Plain identifier macros, `#undef`, include order, and guarded
  definitions are indexed in raw source order. Each macro candidate leads to
  the raw pattern and replacement span. A patterned candidate is not proof
  that the invocation matched; no expanded text or expansion stack is invented.
- IDs are one-based indexes for one analysis and deterministic for identical
  inputs. They are not persistent IDs across edits. Treat the returned model
  and input byte slices as immutable. Prefer locations and names when
  correlating results with a subsequent parse.

## Opt in to conditional selection

By default the index does not evaluate conditions. Enable
`Options.EvaluateConditions` for a conservative active-arm view:

- `Guard.Activity` marks known active, known inactive, and unknown arms.
  It is selection if the directive is reached, not proof that the plugin
  compiles. The complete raw tree survives. A known inactive arm is excluded
  from active symbol lookups, but remains available for source navigation.
- `Model.Conditions` records each `#if` and `#elseif` decision with exact
  location, plus ordered identifier reads and candidate macro definitions.
  A scalar alias read has its location in the referring replacement and can
  lead to a definition in a different included file.
- The evaluator understands nonnegative integer literals within the signed
  32-bit cell range, unary `!`, `~`, and `-`, parentheses, comparisons
  (including Pawn chains), bitwise `&`, `^`, and `|`, and boolean operations.
  It follows source-ordered integer macros, single-token aliases, and
  `#undef`. A `defined(NAME)` test can prove true from a visible macro
  (including a pattern); no visible macro does not prove false, because Pawn
  also checks its compiler symbol table. It does not import CLI predefines.
- The resolver is called only for known-active literal includes in this mode.
  Include edges in inactive arms are `IncludeInactive`; unresolved possible
  edges are `IncludeDeferred`. A missing or deferred include can make a later
  macro read unknown. A reachable `#endinput` makes the rest of that file
  opaque; a possible `#error` or `#endscript` also limits unit-wide claims.
- The evaluator bails out on malformed conditionals, unsupported literals
  or operators, unresolved reads, recursive aliases, and length/depth limits.
  It does not reinterpret a multi-token replacement as if Pawn inserted
  parentheses, nor infer a boolean result by short-circuiting across an
  unknown substitution.

It is not safe to emit a compiler-equivalent finding or perform a rename
solely based on this index. A compilation-aware overlay still needs exact
nested and argument macro expansion provenance, compiler-level symbol inputs
to conditions, and semantics for operator overloads, automata, inferred tags,
and declarations created by preprocessing. CST recovery remains visible.

Run `go test ./internal/semantic` for source-model fixtures. The conditional
fixture is also compiled and verified against the actual AMXX exports:

```sh
go test ./internal/compat -run '^TestActiveArmCompilerParity$'
AMXX_REFERENCE=/path/to/pinned/amxxpc go test ./internal/compat -run '^TestActiveArmCompilerParity$'
```
