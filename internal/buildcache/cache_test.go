package buildcache

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func fixture() (compiler.Request, fstest.MapFS, fstest.MapFS) {
	project := fstest.MapFS{
		"src/plugin.sma":     {Data: []byte("#include <entry>\npublic run() { return VALUE; }\n")},
		"primary/entry.inc":  {Data: []byte("#include <relay>\n")},
		"fallback/relay.inc": {Data: []byte("#include <provided>\n")},
	}
	sdk := fstest.MapFS{"provided.inc": {Data: []byte("#define VALUE 11\n")}}
	now := time.Unix(1_704_164_645, 0)
	return compiler.Request{
		SourcePath: "src/plugin.sma", FS: project, SDK: sdk,
		IncludeDirs: []string{"primary", "fallback"}, Timestamp: &now,
	}, project, sdk
}

func checkBuild(t *testing.T, cache *Cache, scope string, req compiler.Request, hit bool) Build {
	t.Helper()
	build, err := cache.Compile(context.Background(), scope, req)
	if err != nil || build.Result.Artifact == nil || build.ContentID == "" || !build.Graph.Complete || build.Hit != hit {
		t.Fatalf("build hit=%v complete=%v content ID=%q, artifact=%v, error=%v, diagnostics=%v", build.Hit, build.Graph.Complete, build.ContentID, build.Result.Artifact != nil, err, build.Result.Diagnostics)
	}
	return build
}

func hasLookup(graph Graph, root Root, path string, missing bool) bool {
	for _, lookup := range graph.Lookups {
		if lookup.Root == root && lookup.Path == path && lookup.Missing == missing {
			return true
		}
	}
	return false
}

func TestTransitiveLookupsAndPrecedence(t *testing.T) {
	req, project, sdk := fixture()
	c := New(Limits{Entries: 8, Bytes: 1 << 20})
	initial := checkBuild(t, c, "my-root", req, false)
	for _, path := range []string{"src/plugin.sma", "primary/entry.inc", "fallback/relay.inc"} {
		if !hasLookup(initial.Graph, Workspace, path, false) {
			t.Fatalf("missing transitive workspace dependency %s: %+v", path, initial.Graph.Lookups)
		}
	}
	for _, path := range []string{"primary/relay.inc", "primary/provided.inc", "fallback/provided.inc"} {
		if !hasLookup(initial.Graph, Workspace, path, true) {
			t.Fatalf("missing negative dependency %s: %+v", path, initial.Graph.Lookups)
		}
	}
	if !hasLookup(initial.Graph, SDK, "provided.inc", false) {
		t.Fatalf("missing SDK dependency: %+v", initial.Graph.Lookups)
	}
	project["noise.inc"] = &fstest.MapFile{Data: []byte("#define NOISE 1\n")}
	unchanged := checkBuild(t, c, "my-root", req, true)
	if initial.ContentID != unchanged.ContentID || !bytes.Equal(initial.Result.Artifact.Bytes, unchanged.Result.Artifact.Bytes) {
		t.Fatal("irrelevant file affected the artifact")
	}

	sdk["provided.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 12\n")} // same size and no mtime change
	updated := checkBuild(t, c, "my-root", req, false)
	assertDifferent(t, initial, updated)
	checkBuild(t, c, "my-root", req, true)

	project["primary/provided.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 33\n")}
	shadowed := checkBuild(t, c, "my-root", req, false)
	if hasLookup(shadowed.Graph, SDK, "provided.inc", false) {
		t.Fatal("shadowed SDK entry is no longer a dependency")
	}
	assertDifferent(t, updated, shadowed)
	delete(project, "primary/provided.inc")
	restored := checkBuild(t, c, "my-root", req, false)
	if restored.ContentID != updated.ContentID {
		t.Fatal("equivalent resolved graph was not content-addressed")
	}

	project["primary/relay.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 44\n")}
	earlier := checkBuild(t, c, "my-root", req, false)
	assertDifferent(t, restored, earlier)
}

func assertDifferent(t *testing.T, a, b Build) {
	t.Helper()
	if a.ContentID == b.ContentID || bytes.Equal(a.Result.Artifact.Bytes, b.Result.Artifact.Bytes) {
		t.Fatal("changed dependency reused content or output")
	}
}

func TestFlagsRootsTimestampAndOutputs(t *testing.T) {
	req, _, _ := fixture()
	c := New(Limits{Entries: 32, Bytes: 1 << 20})
	start := checkBuild(t, c, "root-a", req, false)
	checkBuild(t, c, "root-a", req, true)
	otherRoot := checkBuild(t, c, "root-b", req, false)
	if otherRoot.ContentID == start.ContentID {
		t.Fatal("root identity omitted")
	}
	for _, f := range []struct {
		name   string
		mutate func(*compiler.Request)
	}{
		{"include order", func(r *compiler.Request) { r.IncludeDirs = []string{"fallback", "primary"} }},
		{"listing", func(r *compiler.Request) { r.Output = compiler.Listing }},
		{"assembly", func(r *compiler.Request) { r.Output = compiler.Assembly }},
		{"debug", func(r *compiler.Request) { r.Debug = compiler.DebugSymbols }},
		{"compact", func(r *compiler.Request) { r.Compact = true }},
		{"warnings", func(r *compiler.Request) { r.WarningsAsErrors = true }},
		{"defines", func(r *compiler.Request) { r.Defines = map[string]int32{"ONE": 1, "TWO": 2} }},
		{"timestamp", func(r *compiler.Request) { x := r.Timestamp.Add(time.Second); r.Timestamp = &x }},
	} {
		t.Run(f.name, func(t *testing.T) {
			copy := req
			f.mutate(&copy)
			build := checkBuild(t, c, "root-a", copy, false)
			if build.ContentID == start.ContentID {
				t.Fatal("request dimension omitted")
			}
			checkBuild(t, c, "root-a", copy, true)
		})
	}
	req.Defines = map[string]int32{"TWO": 2, "ONE": 1}
	checkBuild(t, c, "root-a", req, true)
}

func TestWallClockAndErrorsAreNotCached(t *testing.T) {
	req, project, _ := fixture()
	c := New(Limits{Entries: 8, Bytes: 1 << 20})
	clock := req
	clock.Timestamp = nil
	for i := 0; i < 2; i++ {
		b, err := c.Compile(context.Background(), "root", clock)
		if err != nil || b.Hit || b.ContentID != "" || !b.Graph.Complete || b.Result.Artifact == nil {
			t.Fatalf("wall-clock build reused or failed: %+v, %v", b, err)
		}
	}
	checkBuild(t, c, "root", req, false)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b, err := c.Compile(ctx, "root", req)
	if !errors.Is(err, context.Canceled) || b.Result.Artifact != nil || b.Hit {
		t.Fatalf("canceled cache hit: %v, hit=%v", err, b.Hit)
	}

	project["src/plugin.sma"] = &fstest.MapFile{Data: []byte("public run() { return invalid_symbol; }\n")}
	for i := 0; i < 2; i++ {
		b, err := c.Compile(context.Background(), "root", req)
		if !errors.Is(err, compiler.ErrCompilationFailed) || b.Hit || b.ContentID != "" || b.Result.Artifact != nil || b.Graph.Complete ||
			len(b.Result.Diagnostics) == 0 || !strings.Contains(b.Result.Diagnostics[0].Message, "invalid_symbol") {
			t.Fatalf("failed compile reused: %+v, %v", b, err)
		}
	}
}

type failingFS struct {
	fs.FS
	name string
}

func (f failingFS) Open(name string) (fs.File, error) {
	if name == f.name {
		return nil, fs.ErrPermission
	}
	return f.FS.Open(name)
}

func TestAmbiguousLookupAndEmptyCandidate(t *testing.T) {
	req, project, _ := fixture()
	c := New(Limits{Entries: 8, Bytes: 1 << 20})
	checkBuild(t, c, "root", req, false)
	denied := req
	denied.FS = failingFS{req.FS, "primary/relay.inc"}
	got, err := c.Compile(context.Background(), "root", denied)
	if err != nil || got.Hit || got.Graph.Complete || got.Result.Artifact == nil || got.ContentID != "" {
		t.Fatalf("ambiguous lookup reused: %+v, %v", got, err)
	}
	project["primary/relay.inc"] = &fstest.MapFile{}
	empty := checkBuild(t, c, "root", req, false)
	if !hasLookup(empty.Graph, Workspace, "primary/relay.inc", false) {
		t.Fatal("regular empty file must be distinguished from absence")
	}
	checkBuild(t, c, "root", req, true)
	project["primary/relay.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 22\n")}
	filled := checkBuild(t, c, "root", req, false)
	assertDifferent(t, empty, filled)
}

func TestResultOwnershipAndCapacity(t *testing.T) {
	req, _, _ := fixture()
	c := New(Limits{Entries: 1, Bytes: 1 << 20})
	a := checkBuild(t, c, "first", req, false)
	oldByte := a.Result.Artifact.Bytes[0]
	a.Result.Artifact.Bytes[0] ^= 0xff
	a.Graph.Lookups[0].Path = "changed"
	b := checkBuild(t, c, "first", req, true)
	if b.Result.Artifact.Bytes[0] != oldByte || b.Graph.Lookups[0].Path == "changed" {
		t.Fatal("callers can modify cached data")
	}
	checkBuild(t, c, "second", req, false)
	checkBuild(t, c, "first", req, false)
	tiny := New(Limits{Entries: 1, Bytes: 1})
	checkBuild(t, tiny, "root", req, false)
	checkBuild(t, tiny, "root", req, false)
}

func TestTimestampChangesActualTimeMacros(t *testing.T) {
	now := time.Unix(1_704_164_645, 0)
	vfs := fstest.MapFS{"test.sma": {Data: []byte("native write_date(const date[], const clock[]);\npublic run() { write_date(__DATE__, __TIME__); }\n")}}
	req := compiler.Request{SourcePath: "test.sma", FS: vfs, Output: compiler.Listing, Timestamp: &now}
	c := New(Limits{Entries: 8, Bytes: 1 << 20})
	first := checkBuild(t, c, "root", req, false)
	if artifact := string(first.Result.Artifact.Bytes); !strings.Contains(artifact, "01/02/2024") || !strings.Contains(artifact, "03:04:05") {
		t.Fatal("listing did not contain the fixed UTC macros")
	}
	next := now.Add(time.Second)
	req.Timestamp = &next
	second := checkBuild(t, c, "root", req, false)
	assertDifferent(t, first, second)
}

type cancelOnOpenFS struct {
	fs.FS
	cancel context.CancelFunc
}

func (f cancelOnOpenFS) Open(name string) (fs.File, error) {
	f.cancel()
	return f.FS.Open(name)
}

func TestCancellationDuringCacheValidation(t *testing.T) {
	req, _, _ := fixture()
	c := New(Limits{Entries: 8, Bytes: 1 << 20})
	checkBuild(t, c, "root", req, false)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req.FS = cancelOnOpenFS{req.FS, cancel}
	build, err := c.Compile(ctx, "root", req)
	if !errors.Is(err, context.Canceled) || build.Hit || build.Result.Artifact != nil {
		t.Fatalf("validation did not honor cancellation: %+v, %v", build, err)
	}
}
