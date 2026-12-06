package pawnlintcli

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// A write is limited to one explicitly named translation unit. Anchor
// temporary and target operations in the parent directory of the file.
func (p *project) fixTarget(args []string) (*os.Root, string, fs.FileInfo, error) {
	if len(args) != 1 || args[0] == "-" {
		return nil, "", nil, errors.New("--fix requires one explicit .sma file; use --dry-run to plan across a workspace or stdin")
	}
	name, err := p.relative(args[0])
	if err != nil {
		return nil, "", nil, err
	}
	info, err := p.entry(name)
	if err != nil {
		return nil, "", nil, err
	}
	if !info.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(name), ".sma") {
		return nil, "", nil, errors.New("--fix requires one explicit regular .sma file")
	}
	parent, err := p.dir.OpenRoot(filepath.Dir(filepath.FromSlash(name)))
	if err != nil {
		return nil, "", nil, err
	}
	return parent, filepath.Base(name), info, nil
}

var errFixChanged = errors.New("source changed during analysis; refusing to replace it")

func sameFixSnapshot(expected, current fs.FileInfo) bool {
	return current.Mode().IsRegular() && os.SameFile(expected, current) &&
		expected.Mode() == current.Mode() && expected.Size() == current.Size() && expected.ModTime().Equal(current.ModTime())
}

func replaceLintSource(dir *os.Root, name string, expected fs.FileInfo, before, after []byte) error {
	check := func() error {
		info, err := dir.Lstat(name)
		if err != nil {
			return err
		}
		if !sameFixSnapshot(expected, info) {
			return errFixChanged
		}
		return nil
	}
	if err := check(); err != nil {
		return err
	}
	temp := ".pawnlint-" + rand.Text() + ".tmp"
	out, err := dir.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(temp)
	defer out.Close()
	if n, err := out.Write(after); err != nil {
		return err
	} else if n != len(after) {
		return io.ErrShortWrite
	}
	if err := out.Chmod(expected.Mode().Perm()); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	in, err := dir.Open(name)
	if err != nil {
		return err
	}
	defer in.Close()
	if info, err := in.Stat(); err != nil {
		return err
	} else if !sameFixSnapshot(expected, info) {
		return errFixChanged
	}
	current, err := readLimited(in, sourceLimit)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, before) {
		return errFixChanged
	}
	if err := in.Close(); err != nil {
		return err
	}
	if err := check(); err != nil {
		return err
	}
	if err := dir.Rename(temp, name); err != nil {
		return fmt.Errorf("%s: replace source: %w", name, err)
	}
	return nil
}
