//go:build wasip1

package cabi

import "github.com/wopox1337/go-amxx-compiler/internal/ccruntime"

type TLS = ccruntime.TLS

var (
	NewTLS     = ccruntime.NewTLS
	CString    = ccruntime.CString
	GoString   = ccruntime.GoString
	GoBytes    = ccruntime.GoBytes
	VaList     = ccruntime.VaList
	Xcalloc    = ccruntime.Xcalloc
	Xfree      = ccruntime.Xfree
	Xvsnprintf = ccruntime.Xvsnprintf
)
