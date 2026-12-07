//go:build darwin || linux

package engine

import (
	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
	"golang.org/x/sys/unix"
)

func canReadCompilerConfig(_ *compilerContext, name uintptr) bool {
	// Keep access(2)'s real-ID semantics rather than testing with os.Open.
	return unix.Access(libc.GoString(name), unix.R_OK) == nil
}
