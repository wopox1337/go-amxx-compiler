package pawnlintcli

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

const (
	sourceLimit = 16 << 20
	configLimit = 1 << 20
)

type project struct {
	absolute string
	dir      *os.Root
}

func openProject(name string) (*project, error) {
	absolute, err := filepath.Abs(name)
	if err != nil {
		return nil, err
	}
	dir, err := os.OpenRoot(absolute)
	if err != nil {
		return nil, err
	}
	return &project{absolute, dir}, nil
}

// relative converts a CLI path to a root-relative slash path. Absolute paths
// are accepted only if they name entries inside the selected project.
func (p *project) relative(name string) (string, error) {
	if name == "" || strings.ContainsAny(name, "\x00\r\n") {
		return "", fmt.Errorf("invalid input path %q", name)
	}
	local := filepath.Clean(name)
	if filepath.IsAbs(local) {
		var err error
		local, err = filepath.Rel(p.absolute, local)
		if err != nil {
			return "", fmt.Errorf("path %q is outside the project root", name)
		}
	}
	relative := filepath.ToSlash(local)
	if !fs.ValidPath(relative) || strings.ContainsAny(relative, "\\:") {
		return "", fmt.Errorf("invalid project path %q (must remain inside the project root)", name)
	}
	return relative, nil
}

// Explicit paths reject symlinks in any component. Root-relative opens also
// prevent following a replaced component to a location outside the root.
func (p *project) entry(name string) (fs.FileInfo, error) {
	var current string
	var info fs.FileInfo
	for _, part := range strings.Split(name, "/") {
		current = filepath.Join(current, part)
		var err error
		info, err = p.dir.Lstat(current)
		if err != nil {
			return nil, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink is not a lint input: %q", filepath.ToSlash(current))
		}
	}
	return info, nil
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("input exceeds %d bytes", limit)
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (p *project) read(name string, limit int64) ([]byte, error) {
	info, err := p.entry(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%q is not a regular file", name)
	}
	f, err := p.dir.Open(filepath.FromSlash(name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%q is not a regular file", name)
	}
	data, err := readLimited(f, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return data, nil
}

func pawnSource(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".sma", ".inc", ".p", ".pwn", ".pawn":
		return true
	}
	return false
}

func decodeConfig(data []byte) (pawnlint.Config, error) {
	return pawnlint.DecodeConfig(bytes.NewReader(data))
}

func (p *project) inputs(args []string, virtual string, stdin io.Reader) ([]pawnlint.File, error) {
	if len(args) == 0 {
		args = []string{"."}
	}
	names := map[string]bool{}
	fromStdin := false
	for _, arg := range args {
		if arg == "-" {
			if fromStdin {
				return nil, fmt.Errorf("stdin can only be selected once")
			}
			fromStdin = true
			continue
		}
		name, err := p.relative(arg)
		if err != nil {
			return nil, err
		}
		info, err := p.entry(name)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			err = fs.WalkDir(p.dir.FS(), name, func(file string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if file != name && d.Name() == ".git" && d.IsDir() {
					return fs.SkipDir
				}
				if pawnSource(file) && !d.IsDir() && d.Type().IsRegular() {
					if _, err := p.relative(file); err != nil {
						return err
					}
					names[file] = true
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else if info.Mode().IsRegular() {
			names[name] = true
		} else {
			return nil, fmt.Errorf("%q is not a regular file or directory", name)
		}
	}
	if virtual != "" && !fromStdin {
		return nil, fmt.Errorf("-stdin-path requires '-'")
	}
	if fromStdin {
		if virtual == "" {
			virtual = "stdin.sma"
		}
		clean, err := p.relative(virtual)
		if err != nil {
			return nil, err
		}
		if clean != virtual || clean == "." {
			return nil, fmt.Errorf("stdin path %q must be a clean project-relative file path", virtual)
		}
		if names[virtual] {
			return nil, fmt.Errorf("stdin path %q duplicates a selected file", virtual)
		}
	}

	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	slices.Sort(ordered)
	files := make([]pawnlint.File, 0, len(ordered)+1)
	for _, name := range ordered {
		data, err := p.read(name, sourceLimit)
		if err != nil {
			return nil, err
		}
		files = append(files, pawnlint.File{Path: name, Source: data})
	}
	if fromStdin {
		data, err := readLimited(stdin, sourceLimit)
		if err != nil {
			return nil, fmt.Errorf("stdin: %w", err)
		}
		files = append(files, pawnlint.File{Path: virtual, Source: data})
	}
	return files, nil
}
