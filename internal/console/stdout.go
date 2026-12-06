// Package console writes text with the legacy compiler's platform line endings.
package console

import (
	"bytes"
	"io"
	"runtime"
)

// Write emits text as a legacy C text stream on the current platform.
func Write(output io.Writer, text []byte) (int, error) {
	if runtime.GOOS != "windows" {
		return output.Write(text)
	}
	if _, err := output.Write(bytes.ReplaceAll(text, []byte("\n"), []byte("\r\n"))); err != nil {
		return 0, err
	}
	return len(text), nil
}

// TextWriter adapts a writer to the legacy compiler's platform line endings.
type TextWriter struct {
	Writer io.Writer
}

func (w TextWriter) Write(text []byte) (int, error) {
	return Write(w.Writer, text)
}
