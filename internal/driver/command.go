// Package driver provides the command-line and batch interfaces to the Pawn engine.
package driver

import (
	"context"
	"fmt"
	"io"

	"github.com/wopox1337/go-amxx-compiler/internal/console"
	"github.com/wopox1337/go-amxx-compiler/internal/engine"
	"github.com/wopox1337/go-amxx-compiler/internal/identity"
)

const help = `Options:
	--diagnostics=legacy|rich|json
	          choose legacy text, source excerpts, or JSON diagnostics
	--max-source-bytes=<n> --max-input-bytes=<n> --max-source-reads=<n>
	--max-output-bytes=<n> --timeout=<duration>
	          configure resource limits (zero disables that limit)
	--source-date-epoch=<seconds> (or SOURCE_DATE_EPOCH)
	          fix __DATE__ and __TIME__ to an explicit UTC timestamp
	--file-prefix-map=FROM=TO
	          rewrite embedded file paths (may be repeated)
	-A<num>   alignment in bytes of the data segment and the stack
	-a        output assembler code
	-C[+/-]   compact encoding for output file (default=-)
	-c<name>  codepage name or number; e.g. 1252 for Windows Latin-1
	-Dpath    active directory path
	-d0       no symbolic information, no run-time checks
	-d1       [default] run-time checks, no symbolic information
	-d2       full debug information and dynamic checking
	-d3       full debug information, dynamic checking, no optimization
	-e<name>  set name of error file (quiet compile)
	-H<hwnd>  window handle to send a notification message on finish
	-i<name>  path for include files
	-l        create list file (preprocess only)
	-o<name>  set base name of output file
	-p<name>  set name of "prefix" file
	-r[name]  write cross reference report to console or to specified file
	-sui[+/-] show stack usage info
`

// Run invokes amxxpc and publishes the artifact identified by the Pawn engine.
func Run(args []string, input io.Reader, stdout, stderr io.Writer) int {
	args, format, err := diagnosticArguments(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	args, limits, timeout, err := limitArguments(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	messages := stdout
	var report func(engine.Diagnostic)
	switch format {
	case "rich":
		report = richDiagnostics(console.TextWriter{Writer: stdout})
	case "json":
		messages = stderr
		report = jsonDiagnostics(stdout)
	}
	out := console.TextWriter{Writer: messages}
	fmt.Fprint(out, identity.Banner)
	if len(args) < 2 {
		fmt.Fprint(out, "Usage: <file.sma> [options]\nUse -? or --help to see full options\n\n")
		waitForKey(input)
		return 1
	}
	if args[1] == "-?" || args[1] == "--help" {
		fmt.Fprint(out, help, "Press any key to continue.\n")
		waitForKey(input)
		return 0
	}

	args, reproducibility, err := reproducibilityArguments(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	ctx := context.Background()
	if timeout > 0 {
		deadline, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		ctx = deadline
	}
	output, err := engine.CompileReproducibleContext(ctx, args, messages, report, limits, reproducibility)
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	if output.Code > 1 {
		return 1
	}
	if output.Path == "" {
		fmt.Fprintln(out, "No output file was produced.")
		return 1
	}
	if output.Kind == engine.Image {
		if err := publishImage(output.Path); err != nil {
			fmt.Fprintln(out, err)
			return 1
		}
	}
	fmt.Fprintln(out, "Done.")
	return 0
}

func waitForKey(input io.Reader) {
	var key [1]byte
	_, _ = input.Read(key[:])
}
