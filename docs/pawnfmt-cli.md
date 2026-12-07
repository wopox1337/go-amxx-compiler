# pawnfmt command

Build it from the repository with `go build ./cmd/pawnfmt` or install it
into your Go binary directory with `go install ./cmd/pawnfmt`.

```sh
pawnfmt < plugin.sma > formatted.sma
pawnfmt --style=stock-tabs plugin.sma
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

## Styles

| Preset | Indentation | Opening braces |
| --- | --- | --- |
| `default` (when `--style` is omitted) | Four spaces per level | Keep existing spacing and physical lines |
| `stock-tabs` | One literal tab per level | Keep existing spacing and physical lines |
| `strict` | Four spaces per level | Allman block braces, normalized spacing and explicit statement terminators |

The default preset removes horizontal padding before existing semicolons on
verified lines (for example, `call() ;` becomes `call();`). It does not insert
semicolons or edit strings, comments, macro lines, or unresolved includes.

`stock-tabs` matches the indentation seen in the pinned stock [Admin
Base](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/plugins/admin.sma#L42-L60)
and [Next Map](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/plugins/nextmap.sma#L37-L47)
plugins. It does not enforce brace placement, semicolons or naming. There
is no official HLDS.run preset in this version. Choosing a preset is
explicit; filenames, paths and source text do not select a style.

Use `pawnfmt --style=strict --diff plugin.sma` to preview a stronger,
consistent layout. Strict normalizes supported declaration, call, and
operator spacing, block braces and excessive blank lines; it makes
parser-proven implicit statement terminators explicit. It does not insert
or edit a `#pragma semicolon` directive. Files with unresolved includes,
user macros, conditional directives, unsupported statements, or line-sensitive
constructs such as `__LINE__` are withheld rather than partially rewritten.
The plain CLI does not supply SDK proof; a trusted integration can use
[verified include formatting](pawnfmt-resolved.md) for the pinned AMXX SDK.
Debug line mappings can change when lines move.

Explicit `--indent` and `--width` options override indent options in either
argument order. `--braces` overrides the brace-gap style for the two
whitespace-only presets; `strict` always uses separate-line block braces. `--width` sets the number of spaces per
level, not the display width of tabs. `--braces=space` adds space before
eligible inline opening braces without moving them. Use
`--escape=backslash` or `--strict-semicolons` to match non-default compiler
invocations; style presets do not change dialect options. The default presets continue to use the unchanged [whitespace-only formatter](pawnfmt-core.md).
