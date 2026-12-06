// Package buildcache caches deterministic virtual Pawn compilation requests.
// Each entry depends on the successful reads and missing candidates actually
// observed by the compiler, including transitive includes.
package buildcache

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
	"github.com/wopox1337/go-amxx-compiler/internal/identity"
)

// Limits bounds retained entries. An empty or negative limit disables storage.
type Limits struct {
	Entries int
	Bytes   int64
}

// Cache is a process-local bounded LRU. The compiler and filesystem are never
// called under its mutex. Concurrent misses may compile more than once.
type Cache struct {
	mu      sync.Mutex
	limits  Limits
	size    int64
	order   list.List
	entries map[[32]byte]*list.Element
}

func New(limits Limits) *Cache {
	return &Cache{limits: limits, entries: make(map[[32]byte]*list.Element)}
}

// Build contains the API result and observed dependency graph. ContentID is
// empty when no safe reproducible key was established. Hit means compilation
// was skipped after validating all recorded dependencies.
type Build struct {
	Result    compiler.Result
	Graph     Graph
	ContentID string
	Hit       bool
}

type entry struct {
	request [32]byte
	build   Build
	size    int64
}

// Compile scopes reuse to a caller-provided identity for the enclosing
// workspace/SDK authorization context. Use an empty scope to disable reuse.
// Callers must not mutate the request fields or fs.FS views during the call.
// Host builds and virtual builds without an explicit timestamp are never
// cached, since they can depend on untracked I/O or wall-clock macros.
func (c *Cache) Compile(ctx context.Context, scope string, req compiler.Request) (Build, error) {
	if ctx == nil || req.FS == nil {
		result, err := compiler.Compile(ctx, req)
		return Build{Result: result}, err
	}
	if err := ctx.Err(); err != nil {
		return Build{}, err
	}
	canCache := scope != "" && req.Timestamp != nil
	var key [32]byte
	if canCache {
		key = requestID(scope, req)
		if prior, ok := c.get(key); ok && prior.Graph.matches(ctx, req) {
			if err := ctx.Err(); err != nil {
				return Build{}, err
			}
			prior = clone(prior)
			prior.Hit = true
			return prior, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return Build{}, err
	}

	trace := newRecorder()
	traced := req
	traced.FS = &recordFS{base: req.FS, root: Workspace, trace: trace}
	if req.SDK != nil {
		traced.SDK = &recordFS{base: req.SDK, root: SDK, trace: trace}
	}
	result, err := compiler.Compile(ctx, traced)
	done := Build{Result: result, Graph: trace.graph(err == nil)}
	if err != nil {
		return done, err
	}
	if canCache && done.Graph.Complete {
		if done.Graph.matches(ctx, req) {
			done.ContentID = contentID(key, done.Graph, result.Artifact)
		} else {
			done.Graph.Complete = false
		}
	}
	if err := ctx.Err(); err != nil {
		// Treat cancellation during validation like compiler cancellation:
		// keep diagnostics, but do not return a usable artifact or cache it.
		done.Result.Artifact = nil
		done.Graph.Complete = false
		done.ContentID = ""
		return done, err
	}
	if done.ContentID != "" {
		c.put(key, done)
	}
	return done, nil
}

func requestID(scope string, req compiler.Request) [32]byte {
	// Encoding maps with encoding/json orders keys. IncludeDirs deliberately
	// stays ordered, since it is an include precedence rule, not a set.
	metadata := struct {
		Schema, Compiler, Platform, Scope, Source, Timestamp string
		IncludeDirs                                          []string
		Output                                               compiler.OutputKind
		Debug                                                compiler.DebugLevel
		Compact, WarningsAsErrors, HasSDK                    bool
		Defines                                              map[string]int32
	}{
		"pawn-virtual-build-v1", compilerSignature,
		runtime.GOOS + "/" + runtime.GOARCH, hex.EncodeToString([]byte(scope)), req.SourcePath,
		req.Timestamp.UTC().Format(time.RFC3339Nano),
		req.IncludeDirs, req.Output, req.Debug, req.Compact, req.WarningsAsErrors, req.SDK != nil, req.Defines,
	}
	return sha256.Sum256(metadataBytes(metadata))
}

var compilerSignature = func() string {
	version := identity.Name + " / " + runtime.Version()
	if info, ok := debug.ReadBuildInfo(); ok {
		version += " / " + info.Main.Version
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" || setting.Key == "vcs.modified" {
				version += " / " + setting.Key + "=" + setting.Value
			}
		}
	}
	return version
}()

func contentID(key [32]byte, graph Graph, artifact *compiler.Artifact) string {
	h := sha256.New()
	h.Write(key[:])
	h.Write(metadataBytes(graph))
	// Unstamped development binaries can have the same compiler signature.
	// Keep their differing outputs from sharing a reported content ID.
	digest := sha256.Sum256(artifact.Bytes)
	h.Write(digest[:])
	return hex.EncodeToString(h.Sum(nil))
}

func metadataBytes(model any) []byte {
	// Models contain only plain strings, integers, booleans and arrays/maps
	// of those types. Failure would indicate an unsupported schema change.
	raw, err := json.Marshal(model)
	if err != nil {
		panic(fmt.Errorf("encode build-cache metadata: %w", err))
	}
	return raw
}

func (c *Cache) get(key [32]byte) (Build, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return Build{}, false
	}
	c.order.MoveToFront(el)
	return el.Value.(entry).build, true
}

func estimatedSize(done Build) int64 {
	size := int64(256 + len(done.ContentID) + len(done.Result.Output))
	if image := done.Result.Artifact; image != nil {
		size += int64(len(image.Bytes) + len(image.Name))
	}
	for _, diagnostic := range done.Result.Diagnostics {
		size += int64(96 + len(diagnostic.File) + len(diagnostic.Message))
	}
	for _, dep := range done.Graph.Lookups {
		size += int64(96 + len(dep.Path))
	}
	return size
}

func (c *Cache) put(key [32]byte, done Build) {
	size := estimatedSize(done)
	if c.limits.Entries <= 0 || size > c.limits.Bytes {
		return
	}
	done = clone(done)
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		c.remove(el)
	}
	for c.order.Len() >= c.limits.Entries || size > c.limits.Bytes-c.size {
		c.remove(c.order.Back())
	}
	c.entries[key] = c.order.PushFront(entry{key, done, size})
	c.size += size
}

func (c *Cache) remove(e *list.Element) {
	item := e.Value.(entry)
	c.order.Remove(e)
	delete(c.entries, item.request)
	c.size -= item.size
}

func clone(done Build) Build {
	done.Graph.Lookups = append([]Lookup(nil), done.Graph.Lookups...)
	done.Result.Diagnostics = append([]compiler.Diagnostic(nil), done.Result.Diagnostics...)
	if artifact := done.Result.Artifact; artifact != nil {
		a := *artifact
		a.Bytes = append([]byte(nil), artifact.Bytes...)
		done.Result.Artifact = &a
	}
	return done
}
