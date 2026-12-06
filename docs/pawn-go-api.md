# Analyze Pawn source from Go

Import `github.com/wopox1337/go-amxx-compiler/pawn` for source navigation
without running a compiler. The package works from native Go and WASI.
Actual compilation and compiler diagnostics belong to the separate
`compiler` package.

```go
index := pawn.Analyze(pawn.Source{
    Name: "plugin.sma",
    Text: "#include \"helper.inc\"\npublic run() { return twice(FLAG); }",
}, pawn.Options{
    TraceMacroExpansions: true,
    ResolveInclude: func(req pawn.IncludeRequest) (pawn.Source, bool) {
        return pawn.Source{
            Name: "sdk/helper.inc",
            Text: "#define FLAG 5\nstock twice(value) { return value + value; }",
        }, req.Path == "helper.inc"
    },
})
for _, ref := range index.References {
    if ref.Name == "twice" && ref.Status == pawn.Resolved {
        decl, _ := index.Declaration(ref.Candidates[0])
        spelling, _ := index.SourceText(decl.Location)
        fmt.Println(index.Files[decl.Location.File-1].Source.Name, spelling)
    }
    if ref.Name == "FLAG" {
        replacement, ok := index.ExpandedText(ref.Expansion)
        fmt.Println(replacement, ok)
    }
}
```

This prints `sdk/helper.inc twice` and `5 true`. The analyzer performs
no I/O. Without a resolver it records include dependencies but does not open
them. A caller-supplied resolver should return consistent canonical names
so that recursive includes can be detected.

- Snapshots are caller-owned, with no mutable state shared with the internal
  analyzer, its inputs, or other snapshots. Text strings store original
  bytes, including BOM, CRLF and invalid UTF-8.
- Spans are half-open byte ranges, not character or UTF-16 ranges. The
  concrete tree references tokens with zero-based indexes, including
  trivia and a zero-width EOF. Semantic IDs are one-based indexes, valid
  only within the returned snapshot. Zero means no link.
- The AST exposes scopes, candidate declarations and tag identities.
  `Resolved` describes a unique source candidate, not a compiler-checked
  binding. Read `MacroStatus`, guards and condition evidence before using
  the candidate. `Unknown` means the model lacks sufficient context.
- Conditional selection and macro tracing are opt-in. The original source
  is always retained. `ExpandedText` succeeds only for complete supported
  replacements; unknown cases do not invent text or bindings. Recovered
  syntax does not prove validity or guarantee a safe rename.
- Treat new kinds, statuses and evidence as possible additive API evolution.

See [source semantics](pawn-semantics.md) for precise support and limitations.
Run `go test ./pawn` for the external-package contracts and runnable example.
