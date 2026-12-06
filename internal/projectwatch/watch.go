// Package projectwatch polls the compiler's observed include lookups. Step
// accepts a caller-provided clock so debouncing does not depend on sleeps.
package projectwatch

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"maps"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/buildcache"
)

type Event struct {
	Target string
	Build  buildcache.Build
	Err    error
}

type Watcher struct {
	targets        []targetState
	workspace, sdk fs.FS
	debounce       time.Duration
	scope          string
	cache          *buildcache.Cache
}

type targetState struct {
	target      TranslationUnit
	built, last snapshot
	since       time.Time
	pending     bool
}

type key struct {
	root buildcache.Root
	path string
}

type state uint8

const (
	readable state = iota
	missing
	unreadable
	nonregular
	incomplete
)

type fingerprint struct {
	status state
	size   int64
	sum    [32]byte
}

type snapshot map[key]fingerprint

// New creates a single-consumer watcher over scoped workspace and SDK views.
func New(plan Plan, scope string, workspace, sdk fs.FS) (*Watcher, error) {
	if workspace == nil || plan.SDK != "" && sdk == nil || len(plan.Targets) == 0 || plan.Debounce < 0 {
		return nil, errors.New("invalid watcher plan or missing virtual filesystem")
	}
	w := &Watcher{
		workspace: workspace, sdk: sdk, debounce: plan.Debounce, scope: scope,
		cache: buildcache.New(buildcache.Limits{Entries: 128, Bytes: 64 << 20}),
	}
	for _, t := range plan.Targets {
		t.Request.IncludeDirs = append([]string(nil), t.Request.IncludeDirs...)
		t.Request.Defines = maps.Clone(t.Request.Defines)
		if t.Request.Timestamp != nil {
			stamp := *t.Request.Timestamp
			t.Request.Timestamp = &stamp
		}
		w.targets = append(w.targets, targetState{target: t})
	}
	return w, nil
}

// Step builds each target initially. Later calls sample only observed input
// paths and schedule targets that have been stable for a debounce interval.
// Build failures do not stop the watcher or cause retries without a change.
func (w *Watcher) Step(ctx context.Context, now time.Time) ([]Event, error) {
	if ctx == nil {
		return nil, errors.New("missing watch context")
	}
	var events []Event
	shared := make(snapshot)
	for i := range w.targets {
		if err := ctx.Err(); err != nil {
			return events, err
		}
		t := &w.targets[i]
		if t.built != nil {
			current := make(snapshot, len(t.built))
			for k := range t.built {
				f, ok := shared[k]
				if !ok {
					f = w.sample(ctx, k)
					shared[k] = f
				}
				current[k] = f
			}
			if err := ctx.Err(); err != nil {
				return events, err
			}
			if maps.Equal(current, t.built) {
				t.last, t.pending = current, false
				continue
			}
			if !t.pending || !maps.Equal(current, t.last) {
				t.last, t.since, t.pending = current, now, true
			}
			if now.Sub(t.since) < w.debounce {
				continue
			}
		}
		events = append(events, w.build(ctx, t))
	}
	return events, ctx.Err()
}

func (w *Watcher) build(ctx context.Context, t *targetState) Event {
	// Incomplete graphs still need the denied/ambiguous paths that could
	// become readable and make a previously failed build succeed.
	seen := make(snapshot)
	source := key{root: buildcache.Workspace, path: t.target.Request.SourcePath}
	sourceBefore := w.sample(ctx, source)
	req := t.target.Request
	req.FS = watchedFS{fs: w.workspace, root: buildcache.Workspace, seen: seen}
	if w.sdk != nil {
		req.SDK = watchedFS{fs: w.sdk, root: buildcache.SDK, seen: seen}
	}
	built, err := w.cache.Compile(ctx, w.scope, req)
	event := Event{t.target.Name, built, err}
	if ctx.Err() != nil {
		return event
	}
	if built.Graph.Complete {
		// Ignore older paths probed while validating an invalidated cache entry.
		clear(seen)
	}
	// Use actual compiler read digests rather than losing edits made during compilation.
	for _, lookup := range built.Graph.Lookups {
		k := key{lookup.Root, lookup.Path}
		if lookup.Missing {
			seen[k] = fingerprint{status: missing}
		} else {
			seen[k] = fingerprint{status: readable, size: lookup.Size, sum: lookup.Digest}
		}
	}
	for k, item := range seen {
		// Open/Stat without a completed read (e.g. resource limit) still needs
		// a steady baseline, so it does not trigger a retry on every tick.
		if item.status == incomplete {
			seen[k] = w.sample(ctx, k)
		}
	}
	if _, ok := seen[source]; !ok {
		seen[source] = sourceBefore
	}
	t.built, t.last, t.pending = seen, seen, false
	return event
}

type watchedFS struct {
	fs   fs.FS
	root buildcache.Root
	seen snapshot
}

func (w watchedFS) Open(name string) (fs.File, error) {
	file, err := w.fs.Open(name)
	k := key{root: w.root, path: name}
	if errors.Is(err, fs.ErrNotExist) {
		w.seen[k] = fingerprint{status: missing}
	} else if err != nil {
		w.seen[k] = fingerprint{status: unreadable}
	} else {
		w.seen[k] = fingerprint{status: incomplete}
		file = watchedFile{File: file, seen: w.seen, k: k}
	}
	return file, err
}

type watchedFile struct {
	fs.File
	seen snapshot
	k    key
}

func (w watchedFile) Stat() (fs.FileInfo, error) {
	st, err := w.File.Stat()
	if err != nil {
		w.seen[w.k] = fingerprint{status: unreadable}
	} else if !st.Mode().IsRegular() {
		w.seen[w.k] = fingerprint{status: nonregular}
	}
	return st, err
}

func (w watchedFile) Read(p []byte) (int, error) {
	n, err := w.File.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		w.seen[w.k] = fingerprint{status: unreadable}
	}
	return n, err
}

const maxInputBytes = 64 << 20

func (w *Watcher) sample(ctx context.Context, k key) fingerprint {
	vfs := w.workspace
	if k.root == buildcache.SDK {
		vfs = w.sdk
	}
	if ctx.Err() != nil || vfs == nil {
		return fingerprint{status: unreadable}
	}
	f, err := vfs.Open(k.path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fingerprint{status: missing}
		}
		return fingerprint{status: unreadable}
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return fingerprint{status: unreadable}
	}
	if !st.Mode().IsRegular() {
		return fingerprint{status: nonregular}
	}
	if st.Size() < 0 || st.Size() > maxInputBytes {
		return fingerprint{status: unreadable}
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(contextReader{ctx, f}, maxInputBytes+1))
	if err != nil || n != st.Size() || n > maxInputBytes {
		return fingerprint{status: unreadable}
	}
	out := fingerprint{status: readable, size: n}
	copy(out.sum[:], h.Sum(nil))
	return out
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
