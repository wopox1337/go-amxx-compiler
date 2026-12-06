//go:build !wasip1

// Package cabi selects the runtime used by the translated compiler callbacks.
package cabi

import "modernc.org/libc"

type TLS = libc.TLS

var (
	NewTLS     = libc.NewTLS
	CString    = libc.CString
	GoString   = libc.GoString
	GoBytes    = libc.GoBytes
	VaList     = libc.VaList
	Xcalloc    = libc.Xcalloc
	Xfree      = libc.Xfree
	Xvsnprintf = libc.Xvsnprintf
)
