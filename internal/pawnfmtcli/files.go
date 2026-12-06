package pawnfmtcli

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type selectedFile struct {
	name string
	path string
	info fs.FileInfo
}

func selectFiles(operands []string, allowDirectory bool) ([]selectedFile, error) {
	var files []selectedFile
	seen := make(map[string]bool)
	add := func(label string, info fs.FileInfo) error {
		abs, err := filepath.Abs(label)
		if err != nil {
			return err
		}
		if !seen[abs] {
			seen[abs] = true
			files = append(files, selectedFile{name: label, path: abs, info: info})
		}
		return nil
	}

	for _, operand := range operands {
		if operand == "-" {
			return nil, errors.New("stdin cannot be mixed with file or directory paths")
		}
		path := filepath.Clean(operand)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		switch {
		case info.IsDir():
			if !allowDirectory {
				return nil, fmt.Errorf("%s: directories require --write, --check, or --diff", displayName(path))
			}
			if err := filepath.WalkDir(path, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if entry.IsDir() {
					if entry.Name() == ".git" {
						return fs.SkipDir
					}
					return nil
				}
				if !entry.Type().IsRegular() || !hasPawnExtension(path) {
					return nil
				}
				info, err := entry.Info()
				if err != nil {
					return err
				}
				if !info.Mode().IsRegular() {
					return nil
				}
				return add(path, info)
			}); err != nil {
				return nil, err
			}
		case info.Mode().IsRegular():
			if err := add(path, info); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("%s: expected a regular file or directory, not a symlink or special file", displayName(path))
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
}

func hasPawnExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".sma", ".inc", ".pwn", ".pawn":
		return true
	default:
		return false
	}
}

func (s selectedFile) process(handle func(name string, raw []byte, replace func([]byte) error) error) error {
	// Hold an open directory root across the read and replacement rather than
	// resolving the parent path again after formatting.
	dir, err := os.OpenRoot(filepath.Dir(s.path))
	if err != nil {
		return err
	}
	defer dir.Close()
	name := filepath.Base(s.path)
	raw, err := readRegular(dir, name, s.info)
	if err != nil {
		return err
	}
	return handle(s.name, raw, func(data []byte) error {
		return replaceRegular(dir, name, s.info, raw, data)
	})
}

var changedFile = errors.New("file changed or is no longer regular; refusing to overwrite it")

func sameSnapshot(a, b fs.FileInfo) bool {
	return b.Mode().IsRegular() && os.SameFile(a, b) && a.Mode() == b.Mode() &&
		a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func readRegular(dir *os.Root, name string, expected fs.FileInfo) ([]byte, error) {
	info, err := dir.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !sameSnapshot(expected, info) {
		return nil, changedFile
	}
	f, err := dir.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return nil, err
	}
	if !sameSnapshot(expected, info) {
		return nil, changedFile
	}
	data, err := readInput(f)
	if err != nil {
		return nil, err
	}
	info, err = f.Stat()
	if err != nil {
		return nil, err
	}
	if !sameSnapshot(expected, info) {
		return nil, changedFile
	}
	return data, nil
}

func replaceRegular(dir *os.Root, name string, expected fs.FileInfo, before, after []byte) error {
	// O_EXCL makes the temporary path unusable as a link to another file.
	temp := ".pawnfmt-" + rand.Text() + ".tmp"
	f, err := dir.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(temp)
	defer f.Close()
	if _, err := f.Write(after); err != nil {
		return err
	}
	if err := f.Chmod(expected.Mode().Perm()); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	current, err := readRegular(dir, name, expected)
	if err != nil {
		return err
	}
	if !bytes.Equal(before, current) {
		return changedFile
	}
	info, err := dir.Lstat(name)
	if err != nil {
		return err
	}
	if !sameSnapshot(expected, info) {
		return changedFile
	}
	return dir.Rename(temp, name)
}
