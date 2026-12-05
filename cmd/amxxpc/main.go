package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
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

func main() {
	os.Exit(run(os.Args))
}

func run(args []string) int {
	fmt.Fprint(console.Stdout, banner)
	if len(args) < 2 {
		fmt.Fprint(console.Stdout, "Usage: <file.sma> [options]\nUse -? or --help to see full options\n\n")
		waitForKey()
		return 1
	}
	if args[1] == "-?" || args[1] == "--help" {
		fmt.Fprint(console.Stdout, help, "Press any key to continue.\n")
		waitForKey()
		return 0
	}

	output, err := engine.Compile(args)
	if err != nil {
		fmt.Fprintln(console.Stdout, err)
		return 1
	}
	lookup := legacyOutputName(args[1:])
	if lookup == "" {
		fmt.Fprintln(console.Stdout, "Could not locate the output file.")
		return 1
	}
	if strings.Contains(lookup, ".asm") {
		fmt.Fprintln(console.Stdout, "Assembler output succeeded.")
		return 0
	}
	if output.Image == "" || filepath.Clean(lookup) != filepath.Clean(output.Image) {
		fmt.Fprintf(console.Stdout, "Could not locate output file %s (compile failed).\n", lookup)
		return 1
	}

	image, err := os.ReadFile(output.Image)
	if err != nil {
		fmt.Fprintf(console.Stdout, "Could not locate output file %s (compile failed).\n", output.Image)
		return 1
	}
	defer os.Remove(output.Image)

	plugin := strings.TrimSuffix(output.Image, filepath.Ext(output.Image)) + ".amxx"
	if err := writePlugin(plugin, image); err != nil {
		fmt.Fprintf(console.Stdout, "Error trying to write file %s.\n", plugin)
		return 1
	}
	fmt.Fprintln(console.Stdout, "Done.")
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

func waitForKey() {
	var key [1]byte
	_, _ = os.Stdin.Read(key[:])
}

func writePlugin(filename string, image []byte) error {
	dir, err := os.MkdirTemp(filepath.Dir(filename), ".amxxpc-*")
	if err != nil {
		return err
	}
	defer os.Remove(dir)
	temp := filepath.Join(dir, "plugin.amxx")
	file, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer os.Remove(temp)

	err = amxx.WritePlugin(file, image)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if info, err := os.Stat(filename); err == nil && info.Mode().IsRegular() {
		if err := os.Chmod(temp, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.Rename(temp, filename)
}
