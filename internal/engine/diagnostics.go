package engine

import (
	"github.com/wopox1337/go-amxx-compiler/internal/console"

	"modernc.org/libc"
)

// writeDiagnostic formats Pawn's C-style diagnostic templates and writes them
// through the same stream as the Go driver. libc stdout can have its own buffer.
func writeDiagnostic(tls *compilerContext, format, arguments uintptr) int32 {
	const initialSize = 256
	buffer := tls.Alloc(initialSize)
	defer tls.Free(initialSize)
	count := libc.Xvsnprintf(tls.TLS, buffer, initialSize, format, arguments)
	if count < 0 {
		return count
	}
	if count >= initialSize {
		size := int(count) + 1
		buffer = tls.Alloc(size)
		defer tls.Free(size)
		count = libc.Xvsnprintf(tls.TLS, buffer, size_t(size), format, arguments)
		if count < 0 || int(count) >= size {
			return -1
		}
	}
	if _, err := console.Stdout.Write(libc.GoBytes(buffer, int(count))); err != nil {
		return -1
	}
	return count
}
