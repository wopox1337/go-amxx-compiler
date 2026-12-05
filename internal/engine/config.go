package engine

import (
	"os"
	"path/filepath"
	"strings"

	"modernc.org/libc"
)

func setconfig(tls *compilerContext, invokedAs uintptr) {
	executable, err := os.Executable()
	if err != nil {
		executable = libc.GoString(invokedAs)
		if !strings.ContainsRune(executable, filepath.Separator) {
			return
		}
	}
	root := filepath.Dir(executable)
	include := filepath.Join(root, "include")
	if _, err := os.Stat(include); os.IsNotExist(err) {
		root = filepath.Dir(root)
		include = filepath.Join(root, "include")
	}
	cInclude := compilerString(tls, include+string(filepath.Separator))
	defer libc.Xfree(tls.TLS, cInclude)
	insert_path(tls, cInclude)

	codepages := compilerString(tls, filepath.Join(root, "codepage"))
	defer libc.Xfree(tls.TLS, codepages)
	if cp_path(tls, codepages, 0) == 0 {
		arguments := tls.Alloc(16)
		defer tls.Free(16)
		error1(tls, 109, libc.VaList(arguments, codepages))
	}
}

func compilerString(tls *compilerContext, value string) uintptr {
	ptr, err := libc.CString(value)
	if err != nil {
		error1(tls, 103, 0)
	}
	return ptr
}
