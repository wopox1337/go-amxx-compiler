package engine

import (
	"os"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

func canReadCompilerConfig(_ *compilerContext, name uintptr) bool {
	// The WASI C adapter used an open-and-close probe for R_OK.
	file, err := os.Open(libc.GoString(name))
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}
