// The pawn command brings together tools that share the same Pawn engine.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/driver"
	"github.com/wopox1337/go-amxx-compiler/internal/pawnfmtcli"
	"github.com/wopox1337/go-amxx-compiler/internal/pawnlintcli"
)

const usage = `Usage: pawn <command> [options]

Commands:
  build   Compile a Pawn translation unit (amxxpc arguments)
  fmt     Format Pawn source or check it without writing
  lint    Check Pawn source for findings
  check   Check formatting and lint together, without writing

Run pawn <command> --help for options.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "pawn: --help does not take arguments")
			return 2
		}
		fmt.Fprint(stdout, usage)
		return 0
	case "build":
		compilerArgs := append([]string{"amxxpc"}, args[1:]...)
		// Do not make umbrella help interactive. The standalone command still
		// uses its original stdin pause for help and usage.
		return driver.Run(compilerArgs, strings.NewReader(""), stdout, stderr)
	case "fmt":
		return pawnfmtcli.Run("pawn fmt", args[1:], stdin, stdout, stderr)
	case "check":
		return pawnlintcli.Check("pawn check", args[1:], stdout, stderr)
	case "lint":
		return pawnlintcli.Run("pawn lint", args[1:], stdin, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "pawn: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
