# Watch a Pawn project

`pawnwatch` compiles explicit targets through the virtual compiler API.
It prints diagnostics and each successful artifact's name, size and SHA-256,
but never writes an artifact or changes a source file. The legacy `compile`
and `amxxpc` commands are unchanged.

```sh
go install ./cmd/pawnwatch
pawnwatch -config pawnproject.json
pawnwatch -config pawnproject.json -once
```

The default config filename is `pawnproject.json` in the current directory:

```json
{
  "workspace": ".",
  "sdk": "vendor/amxmodx/plugins/include",
  "poll": "250ms",
  "debounce": "200ms",
  "timestamp": "2024-01-02T03:04:05Z",
  "targets": [
    {
      "name": "practice_menu",
      "source": "scripting/practice_menu.sma",
      "include_dirs": ["scripting/include"],
      "output": "amxx",
      "debug": "symbols",
      "defines": {"PRACTICE": 1}
    }
  ]
}
```

- `workspace` defaults to the config directory. Optional `sdk` must directly
  contain SDK includes. Both directories stay beneath the config directory.
  Source and include paths use slashes and are relative to the workspace.
  SDK lookups come after the workspace paths; absolute paths and traversal
  are rejected.
- Target names are distinct Pawn-style identifiers. Output defaults to
  `amxx`; use `asm` or `lst` for assembly or a preprocessed listing. Debug
  values are `default`, `none`, `checks`, `symbols` and `no-optimize`.
  Optional booleans are `compact` and `warnings_as_errors`.
- Poll defaults to 250 ms and cannot be less than 10 ms. Debounce defaults
  to 200 ms; set `"0s"` to rebuild on the first poll that observes a change.
  An RFC 3339 timestamp fixes Pawn time macros and enables the
  [virtual build cache](build-cache.md). Without it, each triggered build
  uses the normal wall clock and does not reuse cached results.

The first pass builds each target. Subsequent polls check only observed
transitive lookups, including missing higher-priority include candidates.
A burst of edits is coalesced separately for each affected target, and a
reverted edit does not rebuild. A missing include or syntax error does not
stop other targets, and a failed target stays quiet until an observed input
changes. Polling reads and hashes observed paths without recursively
scanning the workspace.

Builds never write generated files, so they cannot trigger themselves.
Unrelated external artifacts are ignored. Restart to reload configuration.
This version does not save artifacts, schedule targets concurrently, nor
persist cache entries across sessions. Ctrl+C stops the watcher. With
`-once`, exit status is 0 for success, 1 for compile errors, and 2 for
configuration or operational errors; continuous mode reports compile
errors and keeps watching.
