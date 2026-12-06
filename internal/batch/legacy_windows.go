package batch

import (
	"context"
	"path/filepath"
	"runtime"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

func (l Legacy) Run(ctx context.Context, sources []string) int {
	path, _ := windows.UTF16PtrFromString(filepath.Join(filepath.Dir(l.Executable), "compile.dat"))
	return l.runWindows(ctx, sources, iniCache{path: path})
}

var (
	kernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	getPrivateProfileInt      = kernel32.NewProc("GetPrivateProfileIntW")
	writePrivateProfileString = kernel32.NewProc("WritePrivateProfileStringW")
	ageKey, _                 = windows.UTF16PtrFromString("Age")
)

type iniCache struct{ path *uint16 }

func (c iniCache) age(name string) int32 {
	section, _ := windows.UTF16PtrFromString(name)
	value, _, _ := getPrivateProfileInt.Call(
		uintptr(unsafe.Pointer(section)), uintptr(unsafe.Pointer(ageKey)), uintptr(^uint32(0)),
		uintptr(unsafe.Pointer(c.path)),
	)
	runtime.KeepAlive(c)
	return int32(value)
}

func (c iniCache) set(name string, age int32) {
	section, _ := windows.UTF16PtrFromString(name)
	value, _ := windows.UTF16PtrFromString(strconv.FormatInt(int64(age), 10))
	_, _, _ = writePrivateProfileString.Call(
		uintptr(unsafe.Pointer(section)), uintptr(unsafe.Pointer(ageKey)), uintptr(unsafe.Pointer(value)),
		uintptr(unsafe.Pointer(c.path)),
	)
	runtime.KeepAlive(c)
}
