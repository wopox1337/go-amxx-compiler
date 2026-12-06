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
executable's `pawn.cfg` or write files beside the source. It stages intermediate
files in a private temporary directory and returns the artifact bytes; the
suggested filename in `Artifact.Name` is not a path.

Check `errors.Is(err, compiler.ErrCompilationFailed)` for a normal compiler
rejection and read `result.Diagnostics`; the result has no artifact on error.
`ErrInvalidRequest` is for invalid Go arguments instead. File/line information is
the engine's location: line numbers start at 1; an absent location is 0. Output
without a numbered diagnostic is available separately in `result.Output`.

Compilation currently uses the host filesystem and serializes its engine calls.
Only pass trusted source and include paths; a temporary output directory does
not isolate filesystem reads. `Compile` checks the context before and after the
synchronous build, but does not stop the engine mid-invocation. Use a separate
process for a hard deadline or stronger isolation. For WASI, provide the source
and includes in a preopened tree and make the Go process's temporary directory
writable within its preopens. In-memory source input, explicit filesystem
injection, and cooperative cancellation are separate work.
