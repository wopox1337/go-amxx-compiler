# The Pawn command

Build it from this repository with `go install ./cmd/pawn`. It uses the same Go compiler, formatter, and linter as the standalone commands. There is no Bun dependency, subprocess lookup, or automatic SDK download.

```sh
pawn build plugin.sma -i/path/to/amxx/scripting/include
pawn fmt --check plugin.sma
pawn fmt --diff plugin.sma
pawn fmt --write plugin.sma
pawn lint plugin.sma
pawn check plugin.sma include/util.inc
```

- `pawn build` accepts the existing `amxxpc` arguments; it is not the standalone `compile` batch tool. Pass the include path if your project requires one. The standalone `amxxpc` behavior is unchanged.
- `pawn fmt` has the same formatting modes, options, and exit codes as `pawnfmt`. It reads stdin when given no file. With `--check`, exit status 1 reports formatting differences, and status 2 reports a usage or processing error. Neither `--check` nor `--diff` modifies input files. WASI Preview 1 does not support `--write`.
- `pawn lint` uses the standalone `pawnlint` flags, exit statuses, and output formats. Writes require explicit `--fix`. For the opt-in stock AMXX rules, use `--stock-amxx-include` with the exact local SDK (native only) and enable the desired rule.
- `pawn check` checks default formatting and lint against the same snapshot of explicit project-relative `.sma` or `.inc` files. It never changes or builds anything. Use `--lint-config path.json` before the file paths if needed. Exit 0 means no formatting differences or warnings/errors; 1 means differences or lint findings at warning level or above; 2 means invalid arguments or a processing error. Directories, stdin and fix flags are not accepted.
- Use `pawn --help` or a subcommand's `--help`. There is no shared project configuration yet.
