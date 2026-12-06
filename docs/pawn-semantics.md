# Raw Pawn semantic index

The Go package `internal/semantic` builds an abstract tree and a source-navigation
index from the [lossless CST](pawn-cst.md). This is the first source-model slice,
not the AMXX compiler's preprocessed symbol table. External tools should use
[the public Go API](pawn-go-api.md).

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
  also checks its compiler symbol table. The index never imports CLI
  predefines automatically. See optional compiler-symbol inputs below.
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

## Trace supported macro expansions

Enable `Options.TraceMacroExpansions` to trace selected value references.
`Reference.Expansion` links to an entry in `Model.Expansions`. The default
remains off. With conditional selection enabled, inactive calls are skipped.

A complete trace can reconstruct exact replacement bytes with
`Model.ExpandedText`. Each contiguous piece points to its original file and
byte range. Copied argument bytes also point to the `%digit` site in the
replacement; each invocation frame records the macro definition, its parent,
the call fragments, and the bound arguments. A nested call can contain bytes
from an include's replacement and the plugin's arguments.

The supported input is single-line expression text: object macros, aliases,
canonical `F(%0,%1)` patterns (unique digits, no spaces in the pattern),
balanced argument groups, and nested replacements supported by the same
rules. Argument whitespace is retained. Stringization, quotes, comments, line
joins, alternate patterns, expansions inside an existing token, and cases that
need unavailable surrounding source remain out of scope. Tracing is bounded to
128 sites, 32 frames per site, and 2,048 bytes per intermediate fragment.
An unknown trace may retain confirmed frames but has no final pieces.

This is not a full preprocessed translation unit or a proof that a plugin
compiles. The shared fixture checks that the reconstructed replacement is
identical to a line in the compiler's preprocessed listing:

```sh
go test ./internal/semantic -run '^TestExpansionCompilerListingParity$'
AMXX_REFERENCE=/path/to/pinned/amxxpc go test ./internal/semantic -run '^TestExpansionCompilerListingParity$'
```

## Optional compiler-symbol evidence for conditions

An analyzing caller can pass `Options.ConditionInputs` together with
`EvaluateConditions`. At file scope, `Constants` describes numeric compiler
symbols from the invocation, such as `compiler.Request.Defines` or
`NAME=value` on the CLI. These are not text macros, and a visible macro
takes precedence. `Absent` is an explicit guarantee from the caller that a
compiler symbol is absent at the query site across all compiler passes. It
does **not** mean “not found in the raw files.” An unresolved include, unknown
macro, or conflicting earlier declaration prevents using that absence claim.

With `EarlierGlobals: true`, the index also recognizes unambiguous earlier
`new NAME;` and `const NAME = 7;` at file scope, provided the declaration
cannot have been changed by a macro. `defined(NAME)` can use either form;
a bare value read can use the decimal constant. The condition's ordered
evidence links back to a source declaration or identifies the caller fact.
Locals, later declarations, other initializers, unresolved scopes, and
ambiguous source branches remain unknown, rather than approximating the
compiler's symbol table.

The same fixture verifies selection in the Go compiler and optionally the
pinned AMXX compiler's preprocessed listing:

```sh
go test ./internal/semantic -run '^TestConditionSymbolEvidenceAndListingParity$'
AMXX_REFERENCE=/path/to/pinned/amxxpc go test ./internal/semantic -run '^TestConditionSymbolEvidenceAndListingParity$'
```
