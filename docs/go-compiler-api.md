# Use the Pawn compiler from Go

Import `github.com/wopox1337/go-amxx-compiler/compiler` to compile trusted Pawn
files without starting `amxxpc` as a subprocess. The package uses the same
compiler engine and AMXX packager as the CLI. Supply the AMX Mod X include
directories your plugin needs; the Go package does not embed an SDK.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func main() {
	result, err := compiler.Compile(context.Background(), compiler.Request{
		SourcePath: "scripting/plugin.sma",
		IncludeDirs: []string{"scripting/include"},
		Debug: compiler.DebugChecks, // amxxpc -d1
	})
	for _, item := range result.Diagnostics {
		fmt.Fprintf(os.Stderr, "%s:%d: %s %03d: %s\n",
			item.File, item.Line, item.Severity, item.Code, item.Message)
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(result.Artifact.Name, result.Artifact.Bytes, 0o644); err != nil {
		log.Fatal(err)
	}
}
```

By default, the result is an AMXX plugin. Select `compiler.Assembly` or
`compiler.Listing` with `Request.Output` for `-a` or `-l` output. `Debug`, `Compact`,
`WarningsAsErrors` and `Defines` specify the equivalent CLI options without
passing a raw argument list. Unlike the CLI, this API does not consult the
executable's `pawn.cfg` or write files beside the source. In host mode it stages
intermediate files in a private temporary directory. In either mode, the
suggested filename in `Artifact.Name` is not a path.

Check `errors.Is(err, compiler.ErrCompilationFailed)` for a normal compiler
rejection and read `result.Diagnostics`; the result has no artifact on error.
`ErrInvalidRequest` is for invalid Go arguments instead. File/line information is
the engine's location: line numbers start at 1; an absent location is 0. Output
without a numbered diagnostic is available separately in `result.Output`.

## Compile an in-memory workspace

Set `Request.FS` to an `io/fs.FS` to use only caller-supplied input and return
the artifact without creating any temporary files. This mode works in WASI
without filesystem preopens. For an in-memory project, use `fstest.MapFS`; it
also accepts immutable embedded files or another `fs.FS` implementation.

```go
workspace := fstest.MapFS{
    "src/plugin.sma": {Data: []byte("#include <shared>\npublic plugin_init() { return VALUE; }\n")},
    "includes/shared.inc": {Data: []byte("#define VALUE 5\n")},
}
result, err := compiler.Compile(ctx, compiler.Request{
    SourcePath: "src/plugin.sma",
    FS: workspace,
    IncludeDirs: []string{"includes"},
    // SDK: embeddedAMXXIncludes, // Optional fs.FS rooted at the SDK include directory.
})
```

Project paths are case-sensitive when the supplied filesystem is case-sensitive,
use forward slashes, and must be relative to `FS`. Quoted includes can resolve
relative to the including file. Angle includes search `IncludeDirs` in order,
then the optional SDK root. Workspace includes can override SDK files. Files
in the SDK appear under the reserved `.pawn-sdk/` path in diagnostics and
debug metadata. Neither includes nor config lookup fall back to the host in
virtual mode. Custom codepage files are not supported in this mode.

A caller-supplied filesystem controls what can be read: an `os.DirFS` may
follow symlinks, so use an in-memory snapshot or another confined filesystem
for isolated inputs. The compiler does not execute plugins. Virtual paths do
not depend on the working directory. Set `Request.Timestamp` if you also
want to fix the UTC values of `__DATE__` and `__TIME__`. Host mode still accepts trusted host
files and keeps the normal compiler SDK search path.

`Compile` serializes engine calls. For virtual requests only, opt in with
`compiler.CompileParallel(ctx, request)`: on Linux/amd64 up to two opted-in
requests can share the engine. Other targets use exclusive execution;
host inputs are rejected by this entry point. An ordinary `Compile` or
legacy command still excludes other engine calls. A shared `FS` or `SDK`
must support concurrent reads. Scheduling does not change artifact formats.

Cancellation is checked when waiting,
between source reads, and at output checkpoints; a canceled compile cannot
return an artifact. Cancellation does not interrupt a blocking filesystem
method and is not a hard CPU timeout. Use a separate process if hard limits
or stronger isolation are required.
