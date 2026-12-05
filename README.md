# AMX Mod X Pawn compiler in Go

A Go port of `amxxpc`, the Pawn compiler for AMX Mod X. The comparison baseline
is AMX Mod X 1.10.0 at
[alliedmodders/amxmodx@edfa842](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e).

## Build and use

Go 1.26 or later is required. The current build targets Linux and macOS on
amd64 and arm64, and Windows on amd64.

```sh
CGO_ENABLED=0 go build -o bin/amxxpc ./cmd/amxxpc
bin/amxxpc plugin.sma -i/path/to/amxmodx/scripting/include -oplugin.amxx
```

The executable uses the AMX Mod X include files from the installed SDK.
It accepts the legacy option spelling and produces a version 0x0300 AMXX
container with 32-bit Pawn cells.

Versioned archives include the executable and license texts. Build them locally
with `scripts/package.sh v0.1.0 dist`.

## Code layout

- `cmd/amxxpc` implements the command line, legacy output lookup and file creation.
- `internal/engine` contains the Go translation of the Pawn preprocessor,
  parser, code generator, optimizer and assembler. Handwritten Go code
  manages input, compiler output streams, diagnostics and debug metadata.
- `internal/amxx` encodes debug tables and the compressed AMXX container.
- `internal/compat` compares the CLI, diagnostics, output files, AMX bytecode
  and debug tables with the original compiler.

The core translation is generated with a pinned version of `ccgo`.
Regeneration uses the upstream sources, Go, Python 3 and a host C preprocessor.

```sh
git clone https://github.com/alliedmodders/amxmodx.git ../amxx-upstream
git -C ../amxx-upstream checkout edfa842d75d261bce362d40642a8c9731f75529e
scripts/generate-engine.sh ../amxx-upstream
AMXX_MINGW_CC=x86_64-w64-mingw32-clang \
  scripts/generate-engine.sh ../amxx-upstream windows/amd64
```

## Compatibility

```sh
go test ./...
scripts/build-reference.sh ../amxx-upstream bin/reference
AMXX_REFERENCE="$PWD/bin/reference/amxxpc" \
AMXX_UPSTREAM="$PWD/../amxx-upstream" go test -count=1 ./internal/compat
```

The Linux reference build uses the 32-bit C ABI and requires multilib and
32-bit zlib development files. The macOS reference is a native build with the
32-bit values of `cellmin` and `cellmax` supplied explicitly. The Windows reference
can be built with MinGW by passing `windows/amd64` after the output directory.
On Linux amd64, `scripts/check-vm.sh ../amxx-upstream bin/amxxpc` also executes a
plugin in the original 32-bit AMX virtual machine.

Comparison covers ordinary and compact AMX images, debug records, diagnostics,
exit codes, and assembler and listing output. The port uses Go's zlib encoder,
so compressed bytes can differ while the decompressed AMX image is equivalent.
Debug padding is initialized to zero. The legacy command's output lookup and
status for `-a` and `-l` are preserved when no previous output file exists.

Each invocation has its own compiler state and file buffers. Engine calls are serialized while they share the libc
compatibility runtime.

See [LICENSE](LICENSE) and [NOTICE](NOTICE) for licensing and upstream attribution.
