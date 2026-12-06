package engine

import (
	"fmt"
	"io"
	"os"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
	"github.com/wopox1337/go-amxx-compiler/internal/console"
)

// writeDiagnostic formats Pawn's C-style diagnostic templates and writes them
// through the same stream as the Go driver. libc stdout can have its own buffer.
func writeDiagnostic(tls *compilerContext, format, arguments uintptr) int32 {
	return writeFormatted(tls, console.TextWriter{Writer: tls.diagnostics}, format, arguments)
}

func appendDiagnosticFile(tls *compilerContext, path, filename uintptr, start, end, number int32, severity, format, arguments uintptr) {
	file, err := os.OpenFile(libc.GoString(path), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
	if err != nil {
		return
	}
	defer file.Close()

	name, label := libc.GoString(filename), libc.GoString(severity)
	var prefix []byte
	if start >= 0 && start != end {
		prefix = fmt.Appendf(nil, "%s(%d -- %d) : %s %03d: ", name, start, end, label, number)
	} else {
		prefix = fmt.Appendf(nil, "%s(%d) : %s %03d: ", name, end, label, number)
	}
	_, _ = console.Write(file, prefix)
	writeFormatted(tls, console.TextWriter{Writer: file}, format, arguments)
}

func writeFormatted(tls *compilerContext, output io.Writer, format, arguments uintptr) int32 {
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
	if _, err := output.Write(libc.GoBytes(buffer, int(count))); err != nil {
		return -1
	}
	return count
}
