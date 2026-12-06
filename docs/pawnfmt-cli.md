# pawnfmt command

Build it from the repository with `go build ./cmd/pawnfmt` or install it
into your Go binary directory with `go install ./cmd/pawnfmt`.

```sh
pawnfmt < plugin.sma > formatted.sma
pawnfmt --indent=tabs plugin.sma
pawnfmt --diff scripting/
pawnfmt --check scripting/
pawnfmt --write --width=2 --braces=space plugin.sma include/
```

With no path (or just `-`), pawnfmt reads stdin. Otherwise, with no mode
flag, it formats one file to stdout. Directory and multi-file operations
require exactly one of `--write`, `--check`, or `--diff`:

| Mode | Output | Writes sources? |
| --- | --- | --- |
| default | Formatted source | No |
| `--check` | One path per changed file | No |
| `--diff` | Unified diff for changed files | No |
| `--write` | Nothing on success | Only changed files |

Put options before paths. Use `--` before a filename that starts with
a dash. Stdin cannot be mixed with paths or used with `--write`.
`--stdin-filename` gives stdin a useful display name in diagnostics or diffs.

| Exit code | Meaning |
| --- | --- |
| `0` | Success. A diff may have been printed. |
| `1` | `--check` found files or stdin that would change. |
| `2` | Invalid arguments, unreadable/oversized input, a withheld change, or an I/O failure. |

Directory selection recurses in stable path order, with duplicate paths
handled once. It includes regular `.sma`, `.inc`, `.pwn`, and `.pawn`
files (case-insensitive), skips the `.git` directory and does not traverse
symbolic link entries. An explicitly named regular source can have another
extension. Explicit symlink leaves and non-regular inputs are rejected.
An explicit ancestor path may refer through a system symlink (such as
`/var` on macOS). Input size is capped at 16 MiB per file or stdin stream.

`--write` stages output in a temporary file in the same directory, preserves
normal permission bits, checks the original again, then renames the
replacement over it. Readers do not see a truncated source. Writes are
per-file, not a transaction over the entire selection. The command detects
ordinary concurrent edits before replacement but is not a lock for a shared
workspace. WASI Preview 1 supports the read-only modes but not `--write`,
since it cannot preserve file permissions. Ownership, extended attributes and hard-link identity are not
copied. Review with `--diff` first when formatting a large tree.

Formatting uses the [conservative core](pawnfmt-core.md). `--indent=spaces`
and `--width=4` are defaults; `--indent=tabs` writes one tab per level.
`--braces=space` adds space before eligible inline opening braces without
changing which physical line they occupy. Use `--escape=backslash` or
`--strict-semicolons` to match non-default compiler invocations.
