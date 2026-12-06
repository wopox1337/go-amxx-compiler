package buildcache

import (
	"context"
	"crypto/sha256"
	"errors"
	"hash"
	"io"
	"io/fs"
	"sort"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

// Root distinguishes workspace and SDK lookup namespaces.
type Root uint8

const (
	Workspace Root = iota
	SDK
)

// Lookup records a content dependency or the known absence of a possible
// include candidate. A regular empty file is not the same as a missing file.
type Lookup struct {
	Root    Root
	Path    string
	Missing bool
	Size    int64
	Digest  [32]byte
}

// Graph is the observed transitive build-to-file graph for one translation
// unit. It contains actual virtual filesystem queries, not guessed include
// edges extracted from text. Complete is false for failed, changing or
// ambiguous reads. The graph records neither inactive branches nor the
// source location/parent include of a lookup.
type Graph struct {
	Complete bool
	Lookups  []Lookup
}

type pathKey struct {
	root Root
	path string
}

type recorder struct {
	files map[pathKey]Lookup
	dirty bool
}

const maxLookups = 8192

func newRecorder() *recorder { return &recorder{files: make(map[pathKey]Lookup)} }

func (r *recorder) set(dep Lookup) {
	key := pathKey{dep.Root, dep.Path}
	if previous, ok := r.files[key]; ok {
		if previous != dep {
			r.dirty = true
		}
		return
	}
	if len(r.files) >= maxLookups {
		r.dirty = true
		return
	}
	r.files[key] = dep
}

func (r *recorder) graph(success bool) Graph {
	out := Graph{Complete: success && !r.dirty}
	for _, dep := range r.files {
		out.Lookups = append(out.Lookups, dep)
	}
	sort.Slice(out.Lookups, func(i, j int) bool {
		a, b := out.Lookups[i], out.Lookups[j]
		return a.Root < b.Root || a.Root == b.Root && a.Path < b.Path
	})
	return out
}

type recordFS struct {
	base  fs.FS
	root  Root
	trace *recorder
}

func (r *recordFS) Open(path string) (fs.File, error) {
	file, err := r.base.Open(path)
	dep := Lookup{Root: r.root, Path: path}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			dep.Missing = true
			r.trace.set(dep)
		} else {
			r.trace.dirty = true
		}
		return nil, err
	}
	return &recordFile{File: file, trace: r.trace, dep: dep, hash: sha256.New()}, nil
}

type recordFile struct {
	fs.File
	trace *recorder
	dep   Lookup
	hash  hash.Hash
	bytes int64
	stat  bool
	eof   bool
	bad   bool
}

func (r *recordFile) Stat() (fs.FileInfo, error) {
	st, err := r.File.Stat()
	if err == nil && st.Mode().IsRegular() {
		r.stat = true
		r.dep.Size = st.Size()
	} else {
		r.bad = true
	}
	return st, err
}

func (r *recordFile) Read(buffer []byte) (int, error) {
	n, err := r.File.Read(buffer)
	r.hash.Write(buffer[:n])
	r.bytes += int64(n)
	if errors.Is(err, io.EOF) {
		r.eof = true
	} else if err != nil {
		r.bad = true
	}
	return n, err
}

func (r *recordFile) Close() error {
	err := r.File.Close()
	if err != nil || r.bad || !r.stat || !r.eof || r.dep.Size != r.bytes {
		r.trace.dirty = true
	} else {
		copy(r.dep.Digest[:], r.hash.Sum(nil))
		r.trace.set(r.dep)
	}
	return err
}

func (g Graph) matches(ctx context.Context, req compiler.Request) bool {
	if !g.Complete || len(g.Lookups) == 0 {
		return false
	}
	for _, dep := range g.Lookups {
		if ctx.Err() != nil {
			return false
		}
		vfs := req.FS
		if dep.Root == SDK {
			vfs = req.SDK
		}
		if vfs == nil || !dep.matches(ctx, vfs) {
			return false
		}
	}
	return ctx.Err() == nil
}

func (d Lookup) matches(ctx context.Context, vfs fs.FS) bool {
	f, err := vfs.Open(d.Path)
	if err != nil {
		return d.Missing && errors.Is(err, fs.ErrNotExist)
	}
	if d.Missing {
		f.Close()
		return false
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() != d.Size {
		f.Close()
		return false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(contextReader{ctx, f}, d.Size+1))
	closeErr := f.Close()
	var digest [32]byte
	copy(digest[:], h.Sum(nil))
	return err == nil && closeErr == nil && n == d.Size && digest == d.Digest
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
