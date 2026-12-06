package engine

import (
	"fmt"
	"io"
	"os"
	"strings"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
	"github.com/wopox1337/go-amxx-compiler/internal/console"
)

// Diagnostic is a numbered Pawn error or warning with an optional line range.
type Diagnostic struct {
	Code     int    `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	EndLine  int    `json:"endLine,omitempty"`
	// ReadPath resolves a host filename for source excerpts without changing File.
	ReadPath string `json:"-"`
}

func reportDiagnostic(tls *compilerContext, number int32, format, filename uintptr, start, end int32, arguments uintptr) bool {
	if tls.report == nil || number == 0 {
		return false
	}
	diagnostic := Diagnostic{Code: int(number), Severity: "error", File: libc.GoString(filename), Line: int(max(0, end))}
	diagnostic.ReadPath = tls.hostPath(diagnostic.File)
	switch {
	case number >= 100 && number < 200:
		diagnostic.Severity = "fatal error"
	case number >= 200 && tls.state.sc_warnings_are_errors == 0:
		diagnostic.Severity = "warning"
	}
	if start > 0 && start < end {
		diagnostic.Line = int(start)
		diagnostic.EndLine = int(end)
	}
	var message strings.Builder
	writeFormatted(tls, &message, format, arguments)
	diagnostic.Message = strings.TrimRight(message.String(), "\r\n")
	tls.report(diagnostic)
	return true
}

// writeDiagnostic formats Pawn's C-style diagnostic templates and writes them
// through the same stream as the Go driver. libc stdout can have its own buffer.
func writeDiagnostic(tls *compilerContext, format, arguments uintptr) int32 {
	return writeFormatted(tls, console.TextWriter{Writer: tls.diagnostics}, format, arguments)
}

func appendDiagnosticFile(tls *compilerContext, path, filename uintptr, start, end, number int32, severity, format, arguments uintptr) {
	reportDiagnostic(tls, number, format, filename, start, end, arguments)
	file, err := os.OpenFile(tls.hostPath(libc.GoString(path)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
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
