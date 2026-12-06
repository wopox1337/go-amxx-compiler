package compiler_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func TestVirtualWorkspace(t *testing.T) {
	workspace := fstest.MapFS{
		"src/nested/main.sma":            {Data: []byte("#include \"child/constants.inc\"\n#include <common>\npublic plugin_init() {\nreturn VALUE + SDK_VALUE;\n}\n")},
		"src/nested/child/constants.inc": {Data: []byte("#include \"../local.inc\"\n")},
		"src/nested/local.inc":           {Data: []byte("#define VALUE 5\n")},
		"include/common.inc":             {Data: []byte("#include <sdk_value>\n")},
	}
	sdk := fstest.MapFS{
		"common.inc":    {Data: []byte("not correct Pawn; overridden by the workspace include\n")},
		"sdk_value.inc": {Data: []byte("#define SDK_VALUE 6\n")},
	}
	req := compiler.Request{
		SourcePath: "src/nested/main.sma", FS: workspace, SDK: sdk,
		IncludeDirs: []string{"include"}, Debug: compiler.DebugSymbols,
	}
	for _, kind := range []compiler.OutputKind{compiler.AMXX, compiler.Assembly, compiler.Listing} {
		t.Run(string(kind), func(t *testing.T) {
			req.Output = kind
			first, err := compiler.Compile(context.Background(), req)
			if err != nil {
				t.Fatalf("compile memory: %v: %+v", err, first)
			}
			second, err := compiler.Compile(context.Background(), req)
			if err != nil || !reflect.DeepEqual(first, second) {
				t.Fatalf("nondeterministic compilation: first=%+v second=%+v err=%v", first, second, err)
			}
			if first.Artifact == nil || first.Artifact.Name != "main."+string(kind) || len(first.Artifact.Bytes) < 20 {
				t.Fatalf("unexpected artifact: %+v", first.Artifact)
			}
			if kind == compiler.Listing && !bytes.Contains(first.Artifact.Bytes, []byte("#file src/nested/local.inc\n")) {
				t.Fatalf("missing canonical include name in listing:\n%s", first.Artifact.Bytes)
			}
		})
	}
}

func TestVirtualDeterministicDiagnostics(t *testing.T) {
	workspace := fstest.MapFS{
		"src/main.sma":        {Data: []byte("#include \"sub/problem.inc\"\npublic plugin_init() {}\n")},
		"src/sub/problem.inc": {Data: []byte("public bad() {\nreturn MissingConstant;\n}\n")},
	}
	result, err := compiler.Compile(context.Background(), compiler.Request{FS: workspace, SourcePath: "src/main.sma"})
	if !errors.Is(err, compiler.ErrCompilationFailed) {
		t.Fatalf("error = %v, result = %+v", err, result)
	}
	for _, diagnostic := range result.Diagnostics {
		if diagnostic.Code == 17 && diagnostic.File == "src/sub/problem.inc" && diagnostic.Line == 2 {
			return
		}
	}
	t.Fatalf("missing canonical source diagnostic: %+v", result.Diagnostics)
}

func TestVirtualWorkspaceNoHostInclude(t *testing.T) {
	hostFile := filepath.Join(t.TempDir(), "host.inc")
	if err := os.WriteFile(hostFile, []byte("#define HOST_VALUE 5\n"), 0600); err != nil {
		t.Fatal(err)
	}
	req := compiler.Request{FS: fstest.MapFS{"plugin.sma": {
		Data: []byte("#include \"" + filepath.ToSlash(hostFile) + "\"\npublic f() { return HOST_VALUE; }\n"),
	}}, SourcePath: "plugin.sma"}
	result, err := compiler.Compile(context.Background(), req)
	if !errors.Is(err, compiler.ErrCompilationFailed) || result.Artifact != nil {
		t.Fatalf("virtual include unexpectedly read a host file: %+v, %v", result, err)
	}
}

func TestVirtualPathsAndCancellation(t *testing.T) {
	for _, name := range []string{"/abs.sma", "../escape.sma", "src/../other.sma", `src\plugin.sma`, "D:/plugin.sma", ".pawn-sdk/plugin.sma", "bad=6.sma"} {
		if _, err := compiler.Compile(context.Background(), compiler.Request{FS: fstest.MapFS{}, SourcePath: name}); !errors.Is(err, compiler.ErrInvalidRequest) {
			t.Errorf("path %q: %v", name, err)
		}
	}

	fs := fstest.MapFS{"start.sma": {Data: []byte("#include \"cancel.inc\"\npublic f() {}\n")}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := compiler.Request{SourcePath: "start.sma", FS: cancelOnOpen{FS: fs, cancel: cancel}}
	result, err := compiler.Compile(ctx, req)
	if !errors.Is(err, context.Canceled) || result.Artifact != nil {
		t.Fatalf("in-flight cancellation: %+v, %v", result, err)
	}
	// The engine's serialization slot and parser state are released on abort.
	req.FS = fstest.MapFS{"start.sma": {Data: []byte("public f() {}\n")}}
	if result, err := compiler.Compile(context.Background(), req); err != nil || result.Artifact == nil {
		t.Fatalf("compile after cancellation: %+v, %v", result, err)
	}
}

type cancelOnOpen struct {
	fs.FS
	cancel context.CancelFunc
}

func (f cancelOnOpen) Open(name string) (fs.File, error) {
	if strings.HasSuffix(name, "cancel.inc") {
		f.cancel()
	}
	return f.FS.Open(name)
}

// A small source with no timestamp or path-dependent macros produces the same
// pinned artifact on both Linux and a WASI instance without any preopens.
func TestVirtualAMXXGolden(t *testing.T) {
	req := compiler.Request{
		SourcePath: "plugin.sma",
		FS: fstest.MapFS{
			"plugin.sma": {Data: []byte("#include <shared>\npublic result() { return VALUE; }\n")},
		},
		SDK: fstest.MapFS{
			"shared.inc": {Data: []byte("#define VALUE 42\n")},
		},
		Debug: compiler.DebugNone,
	}
	result, err := compiler.Compile(context.Background(), req)
	if err != nil {
		t.Fatalf("compile memory: %v: %+v", err, result)
	}
	got := fmt.Sprintf("%x", sha256.Sum256(result.Artifact.Bytes))
	const want = "6b1964fe030d4c4b5d9840eda430934e1c9ab265838b81fbe53f5e21a882488a"
	if got != want {
		t.Errorf("AMXX SHA-256 = %s; want %s", got, want)
	}
}

func TestVirtualReproducible(t *testing.T) {
	stamp := time.Date(2024, 1, 2, 4, 4, 5, 0, time.FixedZone("one hour east", 3600))
	req := compiler.Request{
		SourcePath: "src/plugin.sma",
		FS: fstest.MapFS{
			"src/plugin.sma": {Data: []byte("#include <shared>\npublic result() {\nlog_text(__FILE__);\nlog_text(__DATE__);\nlog_text(__TIME__);\nfrom_sdk();\n}\n")},
		},
		SDK: fstest.MapFS{
			"shared.inc": {Data: []byte("native log_text(const text[]);\nstock from_sdk() { log_text(__FILE__); }\n")},
		},
		Debug: compiler.DebugSymbols, Timestamp: &stamp,
	}
	result, err := compiler.Compile(context.Background(), req)
	if err != nil {
		t.Fatalf("compile memory: %v: %+v", err, result)
	}
	reader, err := zlib.NewReader(bytes.NewReader(result.Artifact.Bytes[24:]))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	image, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"01/02/2024", "03:04:05", "src/plugin.sma", ".pawn-sdk/shared.inc"} {
		var cells []byte
		for _, character := range []byte(value + "\x00") {
			cells = append(cells, character, 0, 0, 0)
		}
		if !bytes.Contains(image, cells) {
			t.Errorf("missing reproducible Pawn literal %q", value)
		}
	}
	for _, name := range []string{"src/plugin.sma", ".pawn-sdk/shared.inc"} {
		if !bytes.Contains(image, []byte(name+"\x00")) {
			t.Errorf("missing canonical debug path %q", name)
		}
	}
	stamp = stamp.Add(time.Second)
	changed, err := compiler.Compile(context.Background(), req)
	if err != nil || bytes.Equal(result.Artifact.Bytes, changed.Artifact.Bytes) {
		t.Fatalf("changing Timestamp did not change artifact: %v", err)
	}
}
