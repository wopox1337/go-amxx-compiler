package engine

import (
	"io"
	"os"
	"unsafe"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
	"github.com/wopox1337/go-amxx-compiler/internal/console"
)

// reportWriter is the Go writer handed to the translated XML formatter.
type reportWriter = io.Writer

func writeReport(tls *compilerContext, path uintptr) {
	var output io.Writer = console.TextWriter{Writer: tls.diagnostics}
	if name := libc.GoString(path); name != "" {
		file, err := os.Create(name)
		if err != nil {
			return
		}
		defer file.Close()
		output = file // XML reports are written in binary mode on Windows.
	}
	make_report(tls, uintptr(unsafe.Pointer(&tls.state.glbtab)), output, get_sourcefile(tls, 0))
}

func writeReportText(output io.Writer, text uintptr) {
	_, _ = io.WriteString(output, libc.GoString(text))
}
