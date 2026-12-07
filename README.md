# Pawn toolchain for AMX Mod X

Compile Pawn (`.sma`) plugins into `.amxx`, format source consistently, and catch Pawn and AMX Mod X mistakes before loading a plugin. The compiler is a Go port of `amxxpc` from AMX Mod X 1.10.0. Your plugin code stays in Pawn.

**Download:** [v0.2.0](https://github.com/wopox1337/go-amxx-compiler/releases/tag/v0.2.0) is the published compatibility baseline, with native and WASI compiler builds. It was tested against the [original AMX Mod X compiler](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e); see [Compatibility](#compatibility) for the comparison and its limits.

**Build from `main`:** The current source adds reproducible build options, richer diagnostics, and developer tools. To format or lint your own code, start with the [unified `pawn` CLI](docs/pawn-cli.md) or try the [Pawn Playground](https://hlds-run.github.io/docs/tools/pawn-playground/) in your browser. The Playground can use a pinned toolchain revision different from `main`.

| Tool | What to use it for |
| --- | --- |
| `amxxpc` | Compile a Pawn plugin using existing AMX Mod X flags and SDK includes. |
| `compile` | Build multiple plugins at once, with an optional terminal UI. |
| `pawn` | Run `build`, `fmt`, `lint`, or a read-only `check` from one CLI. |
| `pawnfmt` | Apply a formatting preset, or show and check changes without writing. |
| `pawnlint` | Report Pawn and optional SDK-aware findings for local use or CI. |

See the [roadmap](ROADMAP.md) for what is still in development.

## Build and use

Go 1.26 or later is required. The current build targets Linux and macOS on
amd64 and arm64, Windows on amd64, and WebAssembly via WASI Preview 1.

```sh
CGO_ENABLED=0 go build -o bin/ ./cmd/amxxpc ./cmd/compile
bin/amxxpc plugin.sma -i/path/to/amxmodx/scripting/include -oplugin.amxx
```

The executable uses the AMX Mod X include files from the installed SDK.
It accepts the legacy option spelling and produces a version 0x0300 AMXX
container with 32-bit Pawn cells.

Native packages built from `main` include `amxxpc`, `compile`, `pawn`,
`pawnfmt`, and `pawnlint`, plus usage guides and license notices. The published
v0.2.0 archives are unchanged. Verify downloads from the archive directory with
`shasum -a 256 -c SHA256SUMS`; keep the manifest alongside the release assets.
To create a local package, use `scripts/package.sh dev dist` with Go, zip,
tar, and shasum installed.

To run the tools in GitHub Actions and compare an existing compiler job, see
[Check an AMX Mod X plugin in CI](docs/pawn-ci.md).

## Resource limits

The compiler limits each source read to 64 MiB per file, all source opens
(including repeated include opens) to 256 MiB in total, source read callbacks
to 2 million per invocation, and each temporary source, assembly or raw AMX
output stream to 128 MiB. A budget violation aborts compilation without
replacing the existing `.amxx`. For normal inputs the generated artifact is
unchanged.

```sh
amxxpc plugin.sma -iinclude --max-source-bytes=1048576 --max-input-bytes=8388608 --timeout=10s
```

All size flags accept bytes. Set `--max-source-reads=<n>` to limit compiler
source reads across passes, or `--max-output-bytes=<n>` for output
intermediates. Set an individual numeric limit to `0` to remove it. The
optional timeout defaults to `0` (off). It is checked on I/O boundaries,
including source reads and assembly, and while waiting to enter the engine.
It does not interrupt an arbitrary in-progress computation, a blocked host
file operation, or AMXX packaging: use a host process/worker deadline when
you need a strict wall-clock cutoff. These limits are not a filesystem sandbox.

## Reproducible builds

Use a fixed UTC build timestamp and map checkout paths to the same logical names
on each machine:

```sh
SOURCE_DATE_EPOCH=1704164645 amxxpc src/plugin.sma -iinclude -d2 \
  -obuild/plugin --file-prefix-map="$PWD=project"
```

- `--source-date-epoch=<seconds>` overrides `SOURCE_DATE_EPOCH`. Both accept
  non-negative Unix seconds (up to year 9999). The existing `__DATE__` and
  `__TIME__` formats are retained; values use UTC. Without either setting, the
  macros keep the historical local wall clock.
- Repeat `--file-prefix-map=FROM=TO` for directories such as an external SDK or
  output root. `FROM` may be absolute or relative to the invocation directory;
  `TO` uses forward slashes and may be empty to strip the prefix. The longest
  matching directory prefix wins (last wins for equal prefixes).
- Path mappings affect embedded filenames in debug data, `__FILE__` and
  `__BINARY__`, preprocessor listings and XML reports. The compiler does not
  rewrite filesystem lookups, diagnostic paths, or unmatched names. Debug
  information stays enabled at `-d2` / `-d3`; debuggers see the logical paths.
- Keep the compiler version, sources, resolved includes, and code-generation
  settings fixed. Map all varying embedded paths; explicit paths written into
  source strings are not rewritten. Logs and diagnostics are not build artifacts.

## Diagnostics

Use `--diagnostics=rich` for source excerpts and suggestions for common Pawn
errors and warnings. Use `--diagnostics=json` for editors and other tools. JSON
mode writes one diagnostic object per line to stdout and sends the banner and
build status to stderr. `--diagnostics=legacy` keeps the standard Pawn format.

```sh
amxxpc plugin.sma --diagnostics=rich
amxxpc plugin.sma --diagnostics=json > diagnostics.jsonl
```

Use `#pragma warning disable <number>` or `#pragma warning enable <number>` to
change one warning from that point onward. `push` saves the current settings and
`pop` restores them. The compiler starts each pass with the command-line warning
settings and reapplies the source directives in order.

```pawn
#pragma warning push
#pragma warning disable 203
// Declarations with intentionally unused symbols go here.
#pragma warning pop
```

## WebAssembly

New WASI archives include `amxxpc.wasm`, `pawn.wasm`, `pawnfmt.wasm`, and
`pawnlint.wasm`, plus the Node launcher. The standalone compiler WASM asset
keeps its existing name. Use the same SDK include files as on native;
`compile` and its terminal UI remain native only.

```sh
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -o amxxpc.wasm ./cmd/amxxpc
node --no-warnings scripts/run-wasi.mjs amxxpc.wasm plugin.sma -iinclude -oplugin.amxx
# From an extracted WASI archive:
node --no-warnings run-wasi.mjs pawn.wasm check plugin.sma
node --no-warnings run-wasi.mjs pawnfmt.wasm --check plugin.sma
node --no-warnings run-wasi.mjs pawnlint.wasm plugin.sma
```

The launcher preopens the current directory as the guest filesystem root.
Keep sources and outputs under that directory. Set `AMXX_WASI_SDK` to mount an
additional SDK directory at its absolute path.

## Batch compilation

Place the executables in the AMX Mod X `scripting` folder, together with the
SDK's `include` directory. Run from that folder.

```sh
./compile
./compile admin.sma admincmd.sma
./compile --tui
```

- **Windows** follows `compile.exe`. It locates `amxxpc.exe` beside itself,
  writes to `compiled`, uses the original DOS timestamps in `compile.dat` to
  skip unchanged sources, and waits for Enter before exiting.
- **Linux and macOS** follow `compile.sh`. With no arguments they compile the
  current directory's `*.sma` through `./amxxpc` and show the combined log.
  They open `less` on a terminal when available. They also accept an explicit
  list of source files.

### Interactive mode

`compile --jobs N [file.sma ...]` explicitly opts into a noninteractive
batch with one to sixteen compiler subprocesses. With no filenames it
discovers Pawn sources in the current directory. Results print in input
order even if compilation finishes out of order. Artifacts are staged
separately before replacing files under `compiled/`; duplicate output names
are rejected before any job starts. Failed jobs do not replace existing
artifacts. Ctrl+C cancels running and queued jobs; artifacts already
published stay in place. Plain `compile` and `compile --tui` are unchanged.

`compile --tui [file.sma ...]` starts a Bubble Tea interface. Use the arrow
keys and Space to select files, **A** to select all, and **O** for options.
Edit the source and output directories, include paths, prefix file, output
format, debug level, compact encoding, and warning policy. Separate include
directories with a semicolon. Enter extra compiler arguments one per line
and use **Ctrl+S** to apply the options.

**F5** builds the selection and opens the scrollable log. **Esc** cancels a
running build or returns to the source list after completion. The bundled
compiler runs in a child process. Successful jobs publish their staged output,
and failed or canceled jobs preserve the existing output.

## Code layout

- `cmd/amxxpc` and `cmd/compile` connect the terminal entry points to the
  shared driver and batch packages.
- `internal/driver` formats diagnostics and publishes the selected AMX artifact
  for the CLI and interactive worker.
- `internal/batch` handles file discovery, legacy batch behavior, job planning
  and subprocesses. `internal/compiletui` owns selection, settings and log
  screens. Adding an option updates the job plan and form without changing the
  engine.
- `internal/engine` contains the Go translation of the Pawn preprocessor,
  parser, code generator, optimizer and assembler. Each invocation owns its
  mutable state, report writers, file streams and diagnostic destination.
  The handwritten callbacks implement these boundaries.
- `internal/amxx` encodes debug tables and the AMXX container.
  `internal/deflate` implements the original zlib stream in Go, and
  `internal/ccruntime` provides the C ABI operations used by that translation
  and the WASI compiler.
- `internal/compat` compares both command-line programs with the originals
  and checks that every interactive output mode creates the intended artifact.

The core translation is generated with a pinned version of `ccgo`.
Regeneration uses the upstream sources, Go, Python 3 and a host C preprocessor.

```sh
git clone https://github.com/alliedmodders/amxmodx.git ../amxx-upstream
git -C ../amxx-upstream checkout edfa842d75d261bce362d40642a8c9731f75529e
scripts/generate-engine.sh ../amxx-upstream
scripts/generate-deflate.sh ../amxx-upstream
AMXX_MINGW_CC=x86_64-w64-mingw32-clang \
  scripts/generate-engine.sh ../amxx-upstream windows/amd64
```

## Compatibility

Use the [v0.2.0 compatibility release](https://github.com/wopox1337/go-amxx-compiler/releases/tag/v0.2.0)
if you need the original AMX Mod X 1.10.0 compiler's output. This release stays
available alongside newer versions, including native and WASI builds. Each asset
has a published SHA-256 checksum.

At this tag, [`TestUpstreamCorpus`](https://github.com/wopox1337/go-amxx-compiler/blob/v0.2.0/internal/compat/compat_test.go#L104-L137) checks 74
upstream scripts under `-d0`, `-d2`, `-d3`, and `-C+`. All 296 cases matched the
original compiler's diagnostics and exit code after removing the Go attribution
from the banner. The suite compares every meaningful byte of the AMX image,
including bytecode and debug records, and requires identical AMXX files whenever
the complete decompressed images are identical. CI runs the same comparison on
Linux and WASI and loads the compiled plugin in the original AMX virtual machine.

With `-d0`, all 74 `.amxx` files produced in the corpus match byte for byte. With
debugging enabled, the original calculates a debug section size that can exceed
what it writes and [compresses that many bytes](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/compiler/amxxpc/amxxpc.cpp#L239-L258).
The Go release zero-fills those unused bytes. The compression stream and file
checksum can differ when the original's unused bytes are nonzero. The AMX
bytecode and parsed debug records match in either case.

Current builds record the actual size of the serialized debug tables and omit
the unused tail from the AMXX image. The compatibility release preserves the
original declared size.

To repeat the comparison, use the upstream checkout from the regeneration
instructions and run the test from the `v0.2.0` tag.

```sh
scripts/build-reference.sh ../amxx-upstream bin/reference
AMXX_REFERENCE="$PWD/bin/reference/amxxpc" \
AMXX_UPSTREAM="$PWD/../amxx-upstream" \
  go test -count=1 -run '^TestUpstreamCorpus$' -v ./internal/compat
```

The Linux reference build uses the 32-bit C ABI and requires multilib and
32-bit zlib development files. The macOS reference is a native build with the
32-bit values of `cellmin` and `cellmax` supplied explicitly. The Windows reference
can be built with MinGW by passing `windows/amd64` after the output directory.
On Linux amd64, `scripts/check-vm.sh ../amxx-upstream bin/amxxpc` also executes a
plugin in the original 32-bit AMX virtual machine.

The compatibility tests also compare assembler and listing output. At this tag,
`amxxpc -a` and `amxxpc -l` preserve the legacy output lookup and command status.

Engine entry points retain serialization around compatibility runtime and
process-wide operations such as the Windows working-directory option. The TUI
uses independent processes for cancellation and to keep those effects local.

To compare batch behavior, set `AMXX_BATCH_REFERENCE` to the upstream
`plugins/compile.sh` on Unix or `compiler/compile/compile.exe` on Windows and
run `go test -run TestBatchAgainstReference -count=1 ./internal/compat`.

## Test coverage

Generate a statement coverage profile for unit tests and the `amxxpc` and
`compile` subprocesses. Set `AMXX_REFERENCE`, `AMXX_UPSTREAM`, and
`AMXX_BATCH_REFERENCE` as above to include the differential tests in the run.

```sh
scripts/coverage.sh /tmp/amxx.cover
go tool cover -html=/tmp/amxx.cover
go test ./internal/amxx -run '^$' -fuzz '^FuzzWritePlugin$' -fuzztime=15s
```

See [LICENSE](LICENSE) and [NOTICE](NOTICE) for licensing and upstream attribution.
