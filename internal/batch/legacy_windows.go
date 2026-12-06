package batch

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/wopox1337/go-amxx-compiler/internal/console"
	"github.com/wopox1337/go-amxx-compiler/internal/identity"
	"golang.org/x/sys/windows"
)

func (l Legacy) Run(ctx context.Context, sources []string) int {
	path, _ := windows.UTF16PtrFromString(filepath.Join(filepath.Dir(l.Executable), "compile.dat"))
	return l.runWindows(ctx, sources, iniCache{path: path})
}

var (
	kernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	getPrivateProfileInt      = kernel32.NewProc("GetPrivateProfileIntW")
	fileTimeToLocalFileTime   = kernel32.NewProc("FileTimeToLocalFileTime")
	fileTimeToDOSDateTime     = kernel32.NewProc("FileTimeToDosDateTime")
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

type ageCache interface {
	age(string) int32
	set(string, int32)
}

func (l Legacy) runWindows(ctx context.Context, sources []string, cache ageCache) int {
	out := console.TextWriter{Writer: l.Stdout}
	fmt.Fprint(out, "//AMXXPC compile.exe\n// by the AMX Mod X Dev Team\n")
	fmt.Fprintf(out, "// %s\n// %s\n// %s\n\n", identity.Name, identity.Copyright, identity.Port)
	exit := func() int {
		fmt.Fprint(out, "\nPress enter to exit ...")
		_, _ = bufio.NewReader(l.Input).ReadString('\n')
		return 0
	}

	dir := filepath.Dir(l.Executable)
	compiler := filepath.Join(dir, CompilerName())
	if !IsFile(compiler) {
		fmt.Fprintf(out, "// Could not find %s\n", CompilerName())
		return exit()
	}
	_ = os.Mkdir(filepath.Join(dir, "compiled"), 0o777)
	if len(sources) == 0 {
		names, _ := Discover(l.Directory, true, true)
		for _, name := range names {
			sources = append(sources, filepath.Base(name))
		}
		if len(sources) == 0 {
			fmt.Fprintln(out, "// No file found.")
		}
	}

	for _, name := range sources {
		original := absoluteFrom(l.Directory, name)
		if !IsFile(original) {
			fmt.Fprint(out, "\n// File not found.\n")
			continue
		}
		basename := filepath.Base(name)
		fmt.Fprintf(out, "\n//// %s\n", basename)
		destination := filepath.Join(filepath.Dir(name), "compiled", artifactName(name, Plugin))
		if IsFile(absoluteFrom(l.Directory, destination)) && cache.age(basename) == dosAge(original) {
			fmt.Fprint(out, "// Already compiled.\n// ----------------------------------------\n")
			continue
		}
		source := name
		if basename == name {
			source = filepath.Join(dir, basename)
		}
		result := RunProcess(ctx, compiler, l.Directory, source, "-o"+destination)
		if result.Err != nil {
			if ctx.Err() != nil {
				return 130
			}
			fmt.Fprintln(out, "// Internal error.")
			return exit()
		}
		report := strings.ReplaceAll(result.Stdout, "\r\n", "\n")
		lines := strings.Split(strings.TrimSuffix(report, "\n"), "\n")
		for _, line := range lines[min(3, len(lines)):] {
			fmt.Fprintln(out, "// "+line)
		}
		seconds := float64(result.Duration.Round(10*time.Millisecond)) / float64(time.Second)
		fmt.Fprintf(out, "//\n// Compilation Time: %s sec\n// ----------------------------------------\n", strconv.FormatFloat(seconds, 'f', -1, 64))
		cache.set(basename, dosAge(original))
	}
	return exit()
}

// Delphi FileAge converts the Windows last-write timestamp to local FILETIME
// and uses the Win32 DOS conversion, including its rounding behavior.
func dosAge(path string) int32 {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return -1
	}
	var info windows.Win32FileAttributeData
	if err := windows.GetFileAttributesEx(name, windows.GetFileExInfoStandard, (*byte)(unsafe.Pointer(&info))); err != nil {
		return -1
	}
	var local windows.Filetime
	ok, _, _ := fileTimeToLocalFileTime.Call(
		uintptr(unsafe.Pointer(&info.LastWriteTime)),
		uintptr(unsafe.Pointer(&local)),
	)
	if ok == 0 {
		return -1
	}
	var date, clock uint16
	ok, _, _ = fileTimeToDOSDateTime.Call(
		uintptr(unsafe.Pointer(&local)), uintptr(unsafe.Pointer(&date)), uintptr(unsafe.Pointer(&clock)),
	)
	if ok == 0 {
		return -1
	}
	return int32(uint32(date)<<16 | uint32(clock))
}
