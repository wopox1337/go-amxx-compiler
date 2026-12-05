// Package console writes text with the legacy compiler's platform line endings.
package console

import (
	"bytes"
	"os"
	"runtime"
)

var Stdout stdoutWriter

type stdoutWriter struct{}

func (stdoutWriter) Write(text []byte) (int, error) {
	if runtime.GOOS != "windows" {
		return os.Stdout.Write(text)
	}
	if _, err := os.Stdout.Write(bytes.ReplaceAll(text, []byte("\n"), []byte("\r\n"))); err != nil {
		return 0, err
	}
	return len(text), nil
}
