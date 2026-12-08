# pawnlint command

`pawnlint` reports findings from the [Pawn lint rule engine](pawnlint-core.md). It reads source without changing it by default. It does not compile source or run plugins. By default it does not read includes.

```sh
go build -o bin/pawnlint ./cmd/pawnlint
bin/pawnlint -config pawnlint.json scripting/
bin/pawnlint -config pawnlint.json -format json -stdin-path scripting/draft.sma - < draft.sma
bin/pawnlint -config pawnlint.json -format sarif -fail-on error scripting/ > pawnlint.sarif
```

With no input arguments, the command scans the project root (current working directory unless `-root` is set). Directory inputs recurse into `.sma`, `.inc`, `.p`, `.pwn` and `.pawn` files, case-insensitively. An explicit regular file can have any extension. Overlapping inputs are deduplicated. Directory scans skip symlinks, special files and nested `.git` directories; explicit symlink paths are rejected. Absolute inputs must be inside the project root. `-` reads stdin once and can be combined with disk inputs. Its report/override path is `stdin.sma` unless `-stdin-path` supplies a clean project-relative path; it cannot duplicate a selected file.

Pass `-config` explicitly to select a JSON config inside the project root. No config is inferred from paths being analyzed. The demonstration rule is off by default. To try it:

```json
{"rules":{"style.todo-comment":"info"}}
```

| Format | Output |
| --- | --- |
| `text` (default) | One finding per line, `path:line:byte-column: severity rule: message`; empty if no findings. |
| `json` | One JSON array with rule, severity, project-relative path and half-open byte range; offsets are zero-based, lines/byte columns are one-based. |
| `sarif` | SARIF 2.1.0 with relative artifact URIs, sorted rule IDs and one-based Unicode code-point columns; `info` is reported as `note`. |

Reports are ordered by path and position. Report data goes to stdout; CLI, configuration and I/O errors go to stderr. Each source and stdin input is limited to 16 MiB and the config to 1 MiB. Flags precede paths; use `--` before a path starting with `-`.

| Exit | Meaning |
| --- | --- |
| `0` | No finding met `-fail-on`, or help was requested. |
| `1` | At least one finding met `-fail-on`: `info`, `warning` (default), or `error`. |
| `2` | Invalid flags/config/path or another analysis/read/write error. |

The threshold only changes the exit code: lower-severity findings are still reported, and `-fail-on off` reports everything without returning 1.

## Check function complexity

Enable the source rule and set a project-wide limit:

```json
{"rules":{"flow.cyclomatic-complexity":"warning"},"complexity":{"max":20,"variant":"classic"}}
```

Run `pawnlint -config pawnlint.json scripting/` as usual. The same options work
with `pawn lint`, `pawn check`, and the WASI command. The score starts at 1
per function. See [how it is counted](pawnlint-core.md#cyclomatic-complexity-flowcyclomatic-complexity)
and how to count a switch as one branch regardless of its cases.

## Check against stock AMX Mod X headers (native CLI)

Enable one or more SDK rules in the explicit JSON config:

```json
{"rules":{"amxx.missing-literal-callback":"warning","amxx.deprecated-native":"warning"}}
```

```sh
bin/pawnlint -config pawnlint.json -stock-amxx-include /path/to/amxmodx/scripting/include scripting/example.sma
```

Use the local **AMX Mod X 1.10.0.5490** `include` directory. A relative SDK
path is relative to the current working directory, not `-root`; an SDK can
live outside the project. This flag opts into the model where these are the
compiler's only angle includes, without a prefix include or external defines.
Do not use it to lint a build that has an earlier include override, a compiler
preamble, or injected defines. The flag supplies evidence; it does not enable
any rules. Missing or modified headers, unexpected directives, and
custom/ReAPI dependencies cause the [SDK proof](pawnlint-core.md#optional-stock-sdk-include-evidence)
to abstain, not to fall back to another copy. This code never looks up an SDK
automatically or downloads headers. WASI Preview 1 does not accept this flag;
a WASI embedder can supply bytes from its own virtual workspace instead.

## Preview or apply a safe fix

Enable the source rule first:

```json
{"rules":{"tags.repeated-cast":"warning"}}
```

```sh
bin/pawnlint -config pawnlint.json --dry-run scripting/
bin/pawnlint -config pawnlint.json --fix scripting/example.sma
```

`--dry-run` adds planned removals with zero-based, end-exclusive byte ranges
to stderr. The normal report and exit code still describe the original
source. `--fix` requires one explicitly named regular `.sma` file, preserves
its permission bits, and reports remaining findings after applying a fix.
Both commands use the same safe edit planner. `--fix` computes a fresh plan
for the exact path and source bytes, checks that a second pass needs no more
edits, and rechecks the on-disk file before replacing it. The text preview is
for inspection, not a patch that `--fix` reads back. The two flags are mutually
exclusive. WASI Preview 1 can preview, not write, because it cannot preserve
file permissions.

The first fix collapses same-line copies of the **same resolved named tag**:
`Badge:Badge:value` becomes `Badge:value`, and `Badge: Badge:value` becomes
`Badge: value`. Spaces and tabs between casts are left intact. A run with no eligible
edit leaves the source untouched. Rules that are off or suppressed are not
fixed. The fixer skips includes, macros, conditional directives, syntax
recovery, other pragma modes, and cast prefixes separated by a line break or
comments. Run this only on standalone sources that do not rely on an implicit
compiler prefix or externally supplied macros. Other rule findings are
report-only; no unsafe edits are implemented.
