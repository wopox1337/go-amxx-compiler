package engine

import (
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"modernc.org/libc"
)

type binaryOffset = int32

func pawn_temp_source(tls *compilerContext) uintptr {
	file, err := os.CreateTemp("", "pawn-*.p")
	if err == nil {
		tls.temporarySource = file.Name()
		err = file.Close()
	}
	if err != nil {
		temp := tls.Alloc(16)
		defer tls.Free(16)
		message, _ := libc.CString("temporary source")
		defer libc.Xfree(tls.TLS, message)
		error1(tls, 101, libc.VaList(temp, message))
	}
	return compilerString(tls, tls.temporarySource)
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

func pawn_changedir(_ *compilerContext, path uintptr) {
	_ = os.Chdir(libc.GoString(path))
}

var (
	user32                = windows.NewLazySystemDLL("user32.dll")
	isWindow              = user32.NewProc("IsWindow")
	registerWindowMessage = user32.NewProc("RegisterWindowMessageW")
	postWindowMessage     = user32.NewProc("PostMessageW")
)

func pawn_notify(_ *compilerContext, window uintptr, result int32) {
	name, _ := windows.UTF16PtrFromString("PawnNotify")
	id, _, _ := registerWindowMessage.Call(uintptr(unsafe.Pointer(name)))
	if id != 0 {
		_, _, _ = postWindowMessage.Call(window, id, uintptr(result), 0)
	}
}

func pawn_iswindow(_ *compilerContext, window uintptr) int32 {
	if window == 0 {
		return 0
	}
	valid, _, _ := isWindow.Call(window)
	return int32(valid)
}
