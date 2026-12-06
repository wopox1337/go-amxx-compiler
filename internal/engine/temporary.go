package engine

import (
	"io/fs"
	"os"
	"runtime"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

// newCombinedSource reserves and opens the temporary translation unit in
// one operation. Unlike ccgo's legacy mkstemp hook, it needs no fixed-size
// C template buffer and cannot pass an invalid handle to the parser.
func newCombinedSource(tls *compilerContext) (uintptr, uintptr) {
	dirs := []string{"/tmp"}
	if runtime.GOOS == "wasip1" {
		dirs = append(dirs, ".")
	}
	file, err := reserveCombinedSource(dirs)
	if err != nil {
		args := tls.Alloc(16)
		defer tls.Free(16)
		text := compilerString(tls, "temporary source")
		defer libc.Xfree(tls.TLS, text)
		error1(tls, 101, libc.VaList(args, text))
		return 0, 0
	}
	tls.temporarySource = file.Name()
	handle := tls.files.addSource(&sourceFile{writer: file})
	return compilerString(tls, file.Name()), handle
}

func reserveCombinedSource(dirs []string) (*os.File, error) {
	var lastErr error = fs.ErrNotExist
	for _, dir := range dirs {
		file, err := os.CreateTemp(dir, "pawn-*.p")
		if err == nil {
			return file, nil
		}
		lastErr = err
	}
	return nil, lastErr
}
