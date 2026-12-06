package compiler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/compiler"
	"github.com/wopox1337/go-amxx-compiler/internal/driver"
)

func writeFile(t *testing.T, path, source string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readDiagnostics(t *testing.T, output *bytes.Buffer) []compiler.Diagnostic {
	t.Helper()
	var records []compiler.Diagnostic
	decoder := json.NewDecoder(output)
	for {
		var d compiler.Diagnostic
		if err := decoder.Decode(&d); errors.Is(err, io.EOF) {
			return records
		} else if err != nil {
			t.Fatal(err)
		}
		records = append(records, d)
	}
}

func TestCompileParity(t *testing.T) {
	project, include := t.TempDir(), t.TempDir()
	path := filepath.Join(project, "fixture.project.sma")
	writeFile(t, path, "#include <values>\npublic result() {\n    new unused;\n    return BASE + DELTA;\n}\n")
	writeFile(t, filepath.Join(include, "values.inc"), "#define BASE 20\n")
	for _, tc := range []struct {
		kind  compiler.OutputKind
		debug compiler.DebugLevel
		flags []string
	}{
		{compiler.AMXX, compiler.DebugNone, []string{"-d0"}},
		{compiler.AMXX, compiler.DebugSymbols, []string{"-d2", "-C+"}},
		{compiler.AMXX, compiler.DebugNoOptimize, []string{"-d3"}},
		{compiler.Assembly, compiler.DebugNone, []string{"-d0", "-a"}},
		{compiler.Listing, compiler.DebugDefault, []string{"-l"}},
	} {
		t.Run(string(tc.kind)+"_"+strings.Join(tc.flags, "_"), func(t *testing.T) {
			req := compiler.Request{SourcePath: path, IncludeDirs: []string{include}, Output: tc.kind, Debug: tc.debug,
				Defines: map[string]int32{"DELTA": -3}, Compact: tc.debug == compiler.DebugSymbols}
			result, err := compiler.Compile(context.Background(), req)
			if err != nil {
				t.Fatalf("API: %v: %+v", err, result)
			}
			if result.Artifact == nil || result.Artifact.Kind != tc.kind || result.Artifact.Name != "fixture.project."+string(tc.kind) {
				t.Fatalf("wrong artifact: %+v", result.Artifact)
			}
			matches, err := filepath.Glob(filepath.Join(project, "fixture.project.*"))
			if err != nil || len(matches) != 1 || matches[0] != path {
				t.Fatalf("API wrote into the source directory: %v (%v)", matches, err)
			}
			cliDir := t.TempDir()
			// Give the driver the same output basename as the API; paths to
			// sources and includes are identical across the two invocations.
			out := filepath.Join(cliDir, result.Artifact.Name)
			args := []string{filepath.Join(cliDir, "amxxpc"), path, "-o" + out, "-i" + include, "DELTA=-3", "--diagnostics=json"}
			args = append(args, tc.flags...)
			var diag, stderr bytes.Buffer
			if status := driver.Run(args, strings.NewReader(""), &diag, &stderr); status != 0 {
				t.Fatalf("CLI exited %d: %s %s", status, diag.String(), stderr.String())
			}
			expected, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(result.Artifact.Bytes, expected) {
				t.Fatalf("API artifact differs from corresponding CLI output: %d / %d bytes", len(result.Artifact.Bytes), len(expected))
			}
			if !reflect.DeepEqual(result.Diagnostics, readDiagnostics(t, &diag)) {
				t.Fatalf("API and CLI diagnostics differ: %+v", result.Diagnostics)
			}
			if tc.kind != compiler.Listing && (result.ExitCode != 1 || len(result.Diagnostics) != 1 ||
				result.Diagnostics[0].Severity != compiler.SeverityWarning || result.Diagnostics[0].Code != 203 || result.Diagnostics[0].File != path) {
				t.Fatalf("missing typed warning: %+v", result)
			}
		})
	}
}

func TestCompileFailures(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.sma")
	writeFile(t, path, "#include <not_installed>\npublic result() { return 0; }\n")
	result, err := compiler.Compile(context.Background(), compiler.Request{SourcePath: path})
	if !errors.Is(err, compiler.ErrCompilationFailed) || result.ExitCode != 2 || result.Artifact != nil ||
		len(result.Diagnostics) == 0 || result.Diagnostics[0].Code != 100 || result.Diagnostics[0].Severity != compiler.SeverityFatal {
		t.Fatalf("expected a typed fatal diagnostic without an artifact, got %+v, %v", result, err)
	}

	writeFile(t, path, "public result() {\n    new unused;\n    return 0;\n}\n")
	result, err = compiler.Compile(context.Background(), compiler.Request{SourcePath: path, WarningsAsErrors: true})
	if !errors.Is(err, compiler.ErrCompilationFailed) || result.Artifact != nil || len(result.Diagnostics) != 1 ||
		result.Diagnostics[0].Code != 203 || result.Diagnostics[0].Severity != compiler.SeverityError {
		t.Fatalf("expected warning promoted to an error, got %+v, %v", result, err)
	}
	// The same source can compile immediately afterward, using default settings.
	result, err = compiler.Compile(context.Background(), compiler.Request{SourcePath: path})
	if err != nil || result.Artifact == nil || result.Artifact.Kind != compiler.AMXX || len(result.Diagnostics) != 1 || result.Diagnostics[0].Severity != compiler.SeverityWarning {
		t.Fatalf("a failed request changed the next build: %+v, %v", result, err)
	}
}

func TestCompileArgumentValidationAndCanceledContext(t *testing.T) {
	for _, req := range []compiler.Request{
		{}, {SourcePath: "missing-extension"}, {SourcePath: "bad=symbol.sma"}, {SourcePath: "bad\x00name.sma"},
		{SourcePath: "valid.sma", Output: "exe"}, {SourcePath: "valid.sma", Debug: 99},
		{SourcePath: "valid.sma", Defines: map[string]int32{"INVALID=0": 1}},
		{SourcePath: "valid.sma", IncludeDirs: []string{"bad\x00name"}},
	} {
		result, err := compiler.Compile(context.Background(), req)
		if !errors.Is(err, compiler.ErrInvalidRequest) || result.Artifact != nil || len(result.Diagnostics) != 0 {
			t.Fatalf("expected invalid request for %+v, got %+v, %v", req, result, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := compiler.Compile(ctx, compiler.Request{SourcePath: "does-not-exist.sma"})
	if !errors.Is(err, context.Canceled) || result.Artifact != nil || len(result.Diagnostics) != 0 {
		t.Fatalf("canceled request unexpectedly compiled: %+v, %v", result, err)
	}
}

func TestCompileIgnoresWorkingDirectoryPawnConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, "pawn.cfg", "-a\n")
	writeFile(t, "tiny.sma", "public answer() { return 42; }\n")
	result, err := compiler.Compile(context.Background(), compiler.Request{SourcePath: "tiny.sma"})
	if err != nil || result.Artifact == nil || result.Artifact.Kind != compiler.AMXX || len(result.Diagnostics) != 0 {
		t.Fatalf("ambient pawn.cfg changed a typed request: %+v, %v", result, err)
	}
	for _, name := range []string{"tiny.amxx", "tiny.amx", "tiny.asm", "tiny.lst"} {
		if _, err := os.Stat(name); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("API wrote unexpected output %s: %v", name, err)
		}
	}
}
