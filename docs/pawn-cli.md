# The Pawn command

Build it from this repository with `go install ./cmd/pawn`. It uses the same Go compiler and formatter as the standalone commands. There is no Bun dependency, subprocess lookup, or automatic SDK download.

```sh
pawn build plugin.sma -i/path/to/amxx/scripting/include
pawn fmt --check plugin.sma
pawn fmt --diff plugin.sma
pawn fmt --write plugin.sma
```

- `pawn build` accepts the existing `amxxpc` arguments; it is not the standalone `compile` batch tool. Pass the include path if your project requires one. The standalone `amxxpc` behavior is unchanged.
- `pawn fmt` has the same formatting modes, options, and exit codes as `pawnfmt`. It reads stdin when given no file. With `--check`, exit status 1 reports formatting differences, and status 2 reports a usage or processing error. Neither `--check` nor `--diff` modifies input files. WASI Preview 1 does not support `--write`.
- Use `pawn --help` or the subcommand's `--help`. Linting still uses the separate `pawnlint` command; there is no project configuration or unified `pawn check` yet.
