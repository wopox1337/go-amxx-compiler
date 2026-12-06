package compiler

import (
	"context"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

const sdkRoot = ".pawn-sdk"

// The leading dot prevents argv from interpreting a valid filename beginning
// with "-" or "@" as an option or response file.
func virtualArg(name string) string {
	return "." + string(filepath.Separator) + filepath.FromSlash(name)
}

func validVirtualPath(name string) bool {
	return fs.ValidPath(name) && !strings.ContainsAny(name, "\\\x00\r\n:\"=") && name != sdkRoot && !strings.HasPrefix(name, sdkRoot+"/")
}

func displayVirtualPath(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if name == "" || strings.HasPrefix(name, "(") {
		return name
	}
	return path.Clean(name)
}

type virtualFS struct {
	workspace fs.FS
	sdk       fs.FS
}

func (v virtualFS) open(ctx context.Context, name string) (io.ReadCloser, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	name = strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), "./")
	fileSystem := v.workspace
	if suffix, ok := strings.CutPrefix(name, sdkRoot+"/"); ok {
		fileSystem, name = v.sdk, suffix
	}
	name = path.Clean(name)
	if fileSystem == nil || name == "." || !validVirtualPath(name) {
		return nil, 0, fs.ErrNotExist
	}
	file, err := fileSystem.Open(name)
	if err != nil {
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, 0, fs.ErrNotExist
	}
	return file, info.Size(), nil
}
