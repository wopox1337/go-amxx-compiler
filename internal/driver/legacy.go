// Package driver provides the command-line and batch interfaces to the Pawn engine.
package driver

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/console"
	"github.com/wopox1337/go-amxx-compiler/internal/engine"
)

const banner = `AMX Mod X Compiler 1.10.0
Copyright (c) 1997-2006 ITB CompuPhase
Copyright (c) 2004-2013 AMX Mod X Team

`

const help = `Options:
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

// Legacy runs amxxpc with the original banner, filename lookup and exit status.
func Legacy(args []string, input io.Reader, stdout io.Writer) int {
	out := console.TextWriter{Writer: stdout}
	fmt.Fprint(out, banner)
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

	output, err := engine.Compile(args, stdout)
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	lookup := legacyOutputName(args[1:])
	if lookup == "" {
		fmt.Fprintln(out, "Could not locate the output file.")
		return 1
	}
	if strings.Contains(lookup, ".asm") {
		fmt.Fprintln(out, "Assembler output succeeded.")
		return 0
	}
	if output.Kind != engine.Image || filepath.Clean(lookup) != filepath.Clean(output.Path) {
		fmt.Fprintf(out, "Could not locate output file %s (compile failed).\n", lookup)
		return 1
	}

	if err := publishImage(output.Path); err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	fmt.Fprintln(out, "Done.")
	return 0
}

// legacyOutputName mirrors the original wrapper's filename lookup. The
// underlying Pawn compiler has its own option parser and also emits .asm
// and .lst files when asked. Those modes still use this lookup for status.
func legacyOutputName(args []string) string {
	name := ""
	for i, arg := range args {
		if value, ok := strings.CutPrefix(arg, "-o"); ok {
			if value == "" || value[0] == ' ' {
				if i+1 == len(args) {
					return ""
				}
				value = args[i+1][min(2, len(args[i+1])):]
			}
			return amxName(value)
		}
		if arg != "" && arg[0] != '-' {
			name = arg
		}
	}
	if name == "" {
		return ""
	}
	return amxName(name[strings.LastIndexAny(name, "/\\")+1:])
}

func amxName(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		return name[:dot+1] + "amx"
	}
	return name + ".amx"
}

func waitForKey(input io.Reader) {
	var key [1]byte
	_, _ = input.Read(key[:])
}
