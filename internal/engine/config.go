package engine

import (
	"os"
	"path/filepath"
	"strings"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

func setconfig(tls *compilerContext, invokedAs uintptr) {
	if tls.input != nil {
		return
	}
	executable, err := os.Executable()
	if err != nil {
		executable = libc.GoString(invokedAs)
		if !strings.ContainsRune(executable, filepath.Separator) {
			return
		}
	}
	root := filepath.Dir(executable)
	include := filepath.Join(root, "include")
	if _, err := os.Stat(tls.hostPath(include)); os.IsNotExist(err) {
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
	ptr, err := libc.CStringFor(tls.TLS, value)
	if err != nil {
		error1(tls, 103, 0)
	}
	return ptr
}

func pawn_strtok(tls *compilerContext, input, delimiters uintptr) uintptr {
	if input != 0 {
		tls.responseToken = input
	}
	cursor := tls.responseToken
	if cursor == 0 {
		return 0
	}
	delimiter := libc.GoString(delimiters)
	for strings.IndexByte(delimiter, *(*byte)(__ccgo_ptr(cursor))) >= 0 {
		cursor++
	}
	start := cursor
	for {
		next := (*byte)(__ccgo_ptr(cursor))
		switch {
		case *next == 0:
			tls.responseToken = 0
		case strings.IndexByte(delimiter, *next) >= 0:
			*next = 0
			tls.responseToken = cursor + 1
		default:
			cursor++
			continue
		}
		if cursor == start {
			return 0
		}
		return start
	}
}
