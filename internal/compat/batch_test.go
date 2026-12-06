package compat

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/batch"
	"github.com/wopox1337/go-amxx-compiler/internal/identity"
)

const batchSource = "public plugin_init() {\n    return 17;\n}\n"

func TestCompileBatch(t *testing.T) {
	dir := batchFixture(t)
	executable := buildBatch(t, dir)
	first := batchRun(t, dir, executable)
	if !strings.Contains(first, "one.sma") || !strings.Contains(first, "two words.sma") {
		t.Fatal(first)
	}
	for _, name := range []string{"one.amxx", "two words.amxx"} {
		data, err := os.ReadFile(filepath.Join(dir, "compiled", name))
		if err != nil {
			t.Fatal(err)
		}
		decodePlugin(t, data)
	}
	if runtime.GOOS == "windows" {
		second := batchRun(t, dir, executable, "one.sma", "missing.sma")
		if !strings.Contains(second, "// Already compiled.") || !strings.Contains(second, "// File not found.") {
			t.Fatal(second)
		}
		if _, err := os.Stat(filepath.Join(dir, "compile.dat")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBatchAgainstReference(t *testing.T) {
	reference := os.Getenv("AMXX_BATCH_REFERENCE")
	if reference == "" {
		t.Skip("set AMXX_BATCH_REFERENCE to the original compile.sh or compile.exe")
	}
	refDir := batchFixture(t)
	goDir := batchFixture(t)
	candidate := buildBatch(t, goDir)
	for _, dir := range []string{refDir, goDir} {
		// The Unix script expands its source glob without quoting filenames.
		if err := os.Rename(filepath.Join(dir, "two words.sma"), filepath.Join(dir, "two.sma")); err != nil {
			t.Fatal(err)
		}
	}

	refArgs := []string{absolute(t, reference)}
	if runtime.GOOS == "windows" {
		refExe := filepath.Join(refDir, "reference.exe")
		stageBinary(t, refArgs[0], refExe)
		refArgs = []string{refExe}
	} else {
		refArgs = append([]string{"bash"}, refArgs...)
	}
	want := batchRun(t, refDir, refArgs...)
	got := batchRun(t, goDir, candidate)
	if runtime.GOOS == "windows" {
		header := "// " + identity.Name + "\r\n// " + identity.Copyright + "\r\n// " + identity.Port + "\r\n"
		got = strings.Replace(got, header, "", 1)
	}
	elapsed := regexp.MustCompile(`Compilation Time: [^\r\n]+ sec`)
	if elapsed.ReplaceAllString(want, "Compilation Time: <elapsed>") != elapsed.ReplaceAllString(got, "Compilation Time: <elapsed>") {
		t.Fatalf("batch output differs\nwant:\n%s\ngot:\n%s", want, got)
	}
	for _, name := range []string{"one.amxx", "two.amxx"} {
		a, err := os.ReadFile(filepath.Join(refDir, "compiled", name))
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(goDir, "compiled", name))
		if err != nil {
			t.Fatal(err)
		}
		_, expected := decodePlugin(t, a)
		_, actual := decodePlugin(t, b)
		// compile.exe passes absolute source paths that can appear in the AMX
		// debug table. Compare the code/data for these different fixture roots.
		if runtime.GOOS == "windows" {
			expected = codeImage(t, expected)
			actual = codeImage(t, actual)
		}
		if !bytes.Equal(expected, actual) {
			t.Errorf("%s differs from the original batch output", name)
		}
	}

	if runtime.GOOS == "windows" {
		stageBinary(t, candidate, filepath.Join(refDir, "compile.exe"))
		got := batchRun(t, refDir, filepath.Join(refDir, "compile.exe"), "one.sma")
		if !strings.Contains(got, "// Already compiled.") {
			t.Fatalf("did not read the original compile.dat: %s", got)
		}
		stageBinary(t, refArgs[0], filepath.Join(goDir, "reference.exe"))
		want := batchRun(t, goDir, filepath.Join(goDir, "reference.exe"), "one.sma")
		if !strings.Contains(want, "// Already compiled.") {
			t.Fatalf("legacy compiler did not recognize the new compile.dat: %s", want)
		}
	}
}

func TestInteractiveWorkerArtifacts(t *testing.T) {
	dir := t.TempDir()
	executable := buildBatch(t, dir)
	source := filepath.Join(dir, "sample.sma")
	writeFile(t, source, batchSource)
	for _, tc := range []struct {
		mode batch.Mode
		name string
	}{
		{batch.Plugin, "sample.amxx"},
		{batch.Assembly, "sample.asm"},
		{batch.Listing, "sample.lst"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jobs, err := (batch.Options{Directory: dir, Mode: tc.mode, Debug: "0"}).Plan([]string{source})
			if err != nil {
				t.Fatal(err)
			}
			result := jobs[0].Build(t.Context(), executable)
			if result.Err != nil || result.ExitCode != 0 {
				t.Fatalf("worker failed: %+v", result)
			}
			target := filepath.Join(dir, "compiled", tc.name)
			data, err := os.ReadFile(target)
			if err != nil || len(data) == 0 {
				t.Fatalf("missing artifact %s: %v", target, err)
			}
			if tc.mode == batch.Plugin {
				decodePlugin(t, data)
			}
		})
	}
	original, err := os.ReadFile(filepath.Join(dir, "compiled", "sample.asm"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, source, "public fn() {\n    return unknown_symbol;\n}\n")
	jobs, err := (batch.Options{Directory: dir, Mode: batch.Assembly}).Plan([]string{source})
	if err != nil {
		t.Fatal(err)
	}
	result := jobs[0].Build(t.Context(), executable)
	if result.Err != nil || result.ExitCode != 1 || !strings.Contains(result.Stdout, "undefined symbol") {
		t.Fatalf("expected a compiler error: %+v", result)
	}
	data, err := os.ReadFile(jobs[0].Target)
	if err != nil || !bytes.Equal(data, original) {
		t.Fatal("a failed build replaced an existing artifact")
	}
}

func codeImage(t *testing.T, image []byte) []byte {
	t.Helper()
	if len(image) < 56 {
		t.Fatal("short AMX image")
	}
	size := binary.LittleEndian.Uint32(image)
	if uint64(size) > uint64(len(image)) {
		t.Fatal("invalid AMX image size")
	}
	return image[:size]
}

func batchFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	stageBinary(t, buildCompiler(t), filepath.Join(dir, batch.CompilerName()))
	// A sub-second timestamp exercises the DOS conversion used by Delphi, even
	// when the runner happens to create files on an exact two-second boundary.
	stamp := time.Date(2026, time.November, 12, 10, 5, 21, 625*int(time.Millisecond), time.UTC)
	for _, name := range []string{"one.sma", "two words.sma"} {
		path := filepath.Join(dir, name)
		writeFile(t, path, batchSource)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func stageBinary(t *testing.T, source, dest string) {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, data, 0o755); err != nil {
		t.Fatal(err)
	}
}

func buildBatch(t *testing.T, dir string) string {
	t.Helper()
	name := "compile"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	if existing := os.Getenv("AMXX_GO_BATCH"); existing != "" {
		stageBinary(t, existing, path)
		return path
	}
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", path, "./cmd/compile")
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build compile: %v\n%s", err, out)
	}
	return path
}

func batchRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("\n")
	cmd.Env = append(os.Environ(), "TERM=dumb")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compile: %v\n%s", err, output)
	}
	return string(output)
}
