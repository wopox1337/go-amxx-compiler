package engine

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"modernc.org/libc"
)

type binaryOffset = int32

func pawn_temp_source(tls *compilerContext) uintptr {
	file, err := os.CreateTemp(tls.hostPath(os.TempDir()), "pawn-*.p")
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

// A legacy Windows -D changes where subsequent compiler file operations
// resolve names, including those from nested response files. Never call
// os.Chdir: unrelated goroutines would immediately see the new directory.
func pawn_changedir(tls *compilerContext, value uintptr) {
	if tls.input != nil {
		return
	}
	name := libc.GoString(value)
	if name == "" {
		return
	}
	base := tls.workingDir
	if base == "" {
		var err error
		base, err = os.Getwd()
		if err != nil {
			return
		}
	}
	path, ok := resolveWindowsPath(base, name, tls.driveDirs)
	if !ok {
		var err error
		path, err = windows.FullPath(name)
		if err != nil {
			return
		}
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return // Preserve Pawn's historical behavior for invalid -D paths.
	}
	if tls.driveDirs == nil {
		tls.driveDirs = make(map[string]string)
	}
	for _, dir := range []string{base, path} {
		if drive := filepath.VolumeName(dir); len(drive) == 2 && drive[1] == ':' {
			tls.driveDirs[strings.ToUpper(drive)] = dir
		}
	}
	tls.workingDir = path
}

func (tls *compilerContext) hostPath(name string) string {
	if name == "" || tls.workingDir == "" {
		return name
	}
	if result, ok := resolveWindowsPath(tls.workingDir, name, tls.driveDirs); ok {
		return result
	}
	// Unseen explicit drive-relative paths (for example E:header.inc) use
	// Windows's existing per-drive default. This call does not mutate CWD.
	resolved, err := windows.FullPath(name)
	if err != nil {
		return name
	}
	return resolved
}

// resolveWindowsPath is pure: explicit absolute, relative, current-volume
// rooted, and known per-drive relative names don't consult process state.
func resolveWindowsPath(base, name string, driveDirs map[string]string) (string, bool) {
	if filepath.IsAbs(name) {
		return name, true
	}
	name = filepath.FromSlash(name)
	if drive := filepath.VolumeName(name); drive != "" {
		if current := filepath.VolumeName(base); strings.EqualFold(drive, current) {
			return filepath.Join(base, name[len(drive):]), true
		}
		if dir := driveDirs[strings.ToUpper(drive)]; dir != "" {
			return filepath.Join(dir, name[len(drive):]), true
		}
		return "", false
	}
	if strings.HasPrefix(name, `\`) {
		return filepath.Clean(filepath.VolumeName(base) + name), true
	}
	return filepath.Join(base, name), true
}

// Generated Windows response/config and codepage readers use C FILE handles.
func openCompilerInput(tls *compilerContext, name, mode uintptr) uintptr {
	// Pawn opens codepage tables with "rt". modernc's Windows fopen accepts
	// "r" but panics on "rt"; its fgetc reads raw bytes in either case.
	// Pawn's cp_readline already handles LF and CRLF itself.
	if libc.GoString(mode) == "rt" {
		mode = compilerString(tls, "r")
		defer libc.Xfree(tls.TLS, mode)
	}
	if tls.workingDir == "" {
		return libc.Xfopen(tls.TLS, name, mode)
	}
	resolved := tls.hostPath(libc.GoString(name))
	value := compilerString(tls, resolved)
	defer libc.Xfree(tls.TLS, value)
	return libc.Xfopen(tls.TLS, value, mode)
}

func accessCompilerInput(tls *compilerContext, name uintptr, mode int32) int32 {
	if tls.workingDir == "" {
		return libc.Xaccess(tls.TLS, name, mode)
	}
	resolved := tls.hostPath(libc.GoString(name))
	value := compilerString(tls, resolved)
	defer libc.Xfree(tls.TLS, value)
	return libc.Xaccess(tls.TLS, value, mode)
}

// modernc's Windows scanf does not implement %i. Leave an unassigned
// second value untouched so the caller's DBCS lead-byte marker survives.
func scanCompilerCodepageEntry(ptr, index, value uintptr) int32 {
	first, second, count := parseCodepageEntry(libc.GoString(ptr))
	if count >= 1 {
		binary.LittleEndian.PutUint32(libc.GoBytes(index, 4), first)
	}
	if count == 2 {
		binary.LittleEndian.PutUint32(libc.GoBytes(value, 4), second)
	}
	return count
}

// Preserve a failed translated C assertion as a fatal Go panic, but retain
// its source context instead of modernc's unsupported _assert stub.
func failWindowsCompilerAssertion(message, file uintptr, line uint32) {
	panic(fmt.Sprintf("Pawn compiler assertion failed at %s:%d: %s", libc.GoString(file), line, libc.GoString(message)))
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
