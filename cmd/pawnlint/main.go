package main

import (
	"os"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlintcli"
)

func main() {
	os.Exit(pawnlintcli.Run("pawnlint", os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
