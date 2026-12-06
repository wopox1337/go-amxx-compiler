# pawnlint core

The core applies rules to a raw Pawn concrete syntax tree. It is an internal Go package for the future CLI/editor integrations, not a new command in this change. It makes no compiler changes and does not search the filesystem, expand macros, resolve includes or evaluate preprocessor branches.

## Configuration

```json
{
  "rules": {
    "style.todo-comment": "info"
  },
  "overrides": [
    { "files": "examples/**/*.sma", "rules": { "style.todo-comment": "warning" } },
    { "files": "examples/generated/**", "rules": { "style.todo-comment": "off" } }
  ]
}
```

Rule IDs use lowercase `category.rule-name` and do not depend on diagnostic text. Severity is `off`, `info`, `warning` or `error`. Resolution is rule default, then project setting, then matching overrides in order (last assignment to that rule wins). The demonstration rule `style.todo-comment` is off by default. When enabled it reports leading `TODO:` in a line comment, not in strings or block comments. These are lint findings; a caller, not the engine, decides whether any severity fails a build.

Use clean project-relative slash paths. Segment globs follow Go's `path.Match` for `*`, `?` and `[]`; a whole segment `**` also matches zero or more directories (or path segments at the end). A bare `*.sma` only matches project-root files. Paths and rule IDs are case-sensitive and there is no filesystem access during matching. JSON parsing rejects duplicate/unknown fields and invalid types. Setup rejects unknown rule IDs, invalid severities, empty override settings and invalid path patterns even if an override matches no files.

## Local suppression

Use a standalone line comment followed by the physical line whose finding should be hidden:

```pawn
// pawnlint-disable-next-line style.todo-comment -- tracked in the map cleanup issue
// TODO: update the old map name.
```

Provide comma-separated rule IDs and a nonempty reason after `--`. The suppression covers only findings **starting** on the next physical line, never a later nonblank line or a whole block. Multiple IDs are validated together. A typo, duplicate ID or missing reason produces `pawnlint.suppression`, a warning that cannot itself be suppressed or configured; an invalid directive suppresses nothing. Comments within conditional branches, unsafe lexer spans or parser recovery regions do not apply suppressions. The linter does not change `#pragma` or compiler diagnostics.

## Engine contract

- `DecodeConfig` validates the JSON object. `New(config, extraRules ...)` validates IDs/settings and snapshots configuration. Rules have an ID, a default severity and a check callback. Registered rules run by ID and should be stateless when reused across goroutines.
- `Engine.Analyze` takes named buffers and optional per-file parser settings, parses each file once, and passes read-only CST and lexer data to callbacks. Rules report with `Context.Emit`. An invalid span/message aborts analysis with a rule error instead of returning corrupt coordinates. Directives and conditional spans, malformed/uncertain tokens, and affected top-level units containing parser recovery are not eligible for output. Text following a definite `#endinput` is skipped. `Context.Definite` helps a rule exclude all such evidence, not just its reporting span.
- Byte spans are zero-based and half-open, physical line and byte column are one-based; CRLF counts as one line break. Unicode/editor columns must be converted separately. Findings sort by path, start byte, end byte, rule ID, severity and message; exact duplicates collapse. Source buffers and CST must not be modified by callbacks.
- Raw syntax can show that a token is present, not that a symbol resolves or code executes. Even a definite raw span may be changed by macros. Rules that need semantic certainty must wait for explicitly resolved facts. CST recovery, conditional and lexical filtering protect the reporting location, but are not proof for data inferred from some other span.

## Opt-in language rules

| Rule | What it reports |
| --- | --- |
| `scope.unused-private-stock` | A `static stock` function without any source reference in a self-contained `.sma`. Ordinary unused declarations (compiler warnings 203/204) and reusable stocks in includes are not reported. |
| `scope.parameter-shadows-function` | A parameter whose spelling hides a unique, known file-scope function. Ordinary variable shadowing is left to compiler warning 219. |
| `flow.unreachable-after-branch` | The statement after a simple two-arm `if` when one arm returns and the other exits. Direct returns and two branches that both return remain the compiler's warning 225. Functions containing labels or `goto` are excluded. |
| `tags.repeated-cast` | Two consecutive casts to the same resolved source tag, such as `Badge:Badge:value`. This is not a compiler tag mismatch. |

All are off by default. Enable them by ID in project configuration or an
override, and use any supported severity. The
[example configuration](../internal/pawnlint/testdata/language/config.json)
enables all four. An unresolved include, any macro directive, and unknown
directives make these rules opt out rather than guessing what preprocessing
will produce. Findings also exclude unknown conditional arms and recovered
spans. They do not prove a plugin builds or replace the compiler's warnings.
The existing comment rule is independent of these semantic gates.
