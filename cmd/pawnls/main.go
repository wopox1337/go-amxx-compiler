// Command pawnls serves Pawn editor requests using the LSP stdio transport.
package main

import (
	"fmt"
	"os"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlsp"
)

func main() {
	if err := pawnlsp.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "pawnls:", err)
		os.Exit(1)
	}
}
