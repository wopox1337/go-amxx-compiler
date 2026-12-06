package main

import (
	"os"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnfmtcli"
)

func main() {
	os.Exit(pawnfmtcli.Run("pawnfmt", os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
