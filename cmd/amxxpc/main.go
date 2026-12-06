package main

import (
	"os"

	"github.com/wopox1337/go-amxx-compiler/internal/driver"
)

func main() {
	os.Exit(driver.Legacy(os.Args, os.Stdin, os.Stdout))
}
