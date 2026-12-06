package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHelpAndUnknownCommand(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		text string
	}{
		{nil, 0, "Usage: pawn"},
		{[]string{"--help"}, 0, "build"},
		{[]string{"build", "--help"}, 0, "-i<name>"},
		{[]string{"fmt", "--help"}, 0, "Usage: pawn fmt"},
		{[]string{"lint", "--help"}, 0, "Usage: pawn lint"},
		{[]string{"unknown"}, 2, "unknown command"},
	} {
		var out, errOut bytes.Buffer
		if code := run(tc.args, nil, &out, &errOut); code != tc.code || !strings.Contains(out.String()+errOut.String(), tc.text) {
			t.Fatalf("%v: exit %d, stdout %q, stderr %q", tc.args, code, &out, &errOut)
		}
	}
}

func TestInstalledPawnDoesNotNeedOtherExecutables(t *testing.T) {
	dir, bin, legacyBin := t.TempDir(), t.TempDir(), t.TempDir()
	exe := func(name string) string {
		location := legacyBin
		if name == "pawn" {
			location = bin
		}
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return filepath.Join(location, name)
	}
	for name, target := range map[string]string{"pawn": ".", "amxxpc": "../amxxpc", "pawnfmt": "../pawnfmt", "pawnlint": "../pawnlint"} {
		if out, err := exec.Command("go", "build", "-o", exe(name), target).CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", name, err, out)
		}
	}
	call := func(program string, args []string, want int) string {
		t.Helper()
		cmd := exec.Command(exe(program), args...)
		cmd.Dir = dir
		// Check without access to any companion executable.
		cmd.Env = append(os.Environ(), "PATH=")
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("%s %v: %v", program, args, err)
			}
			code = exit.ExitCode()
		}
		if code != want {
			t.Fatalf("%s %v: exit %d want %d\n%s", program, args, code, want, out)
		}
		return string(out)
	}
	source := []byte("public plugin_init() {\r\nreturn 1\r\n}\r\n")
	path := filepath.Join(dir, "test.sma")
	if err := os.WriteFile(path, source, 0600); err != nil {
		t.Fatal(err)
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := call("pawn", []string{"fmt", "--check", "test.sma"}, 1),
		call("pawnfmt", []string{"--check", "test.sma"}, 1); got != want {
		t.Fatalf("check mismatch: got %q want %q", got, want)
	}
	after, err := os.ReadDir(dir)
	if err != nil || len(before) != len(after) || !bytes.Equal(read("test.sma"), source) {
		t.Fatalf("--check wrote files or changed source: %v", err)
	}
	lintPath := filepath.Join(dir, "check.sma")
	if err := os.WriteFile(lintPath, []byte("// TODO: review\npublic plugin_init() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	config := []byte(`{"rules":{"style.todo-comment":"warning"}}`)
	if err := os.WriteFile(filepath.Join(dir, "lint.json"), config, 0600); err != nil {
		t.Fatal(err)
	}
	lintArgs := []string{"--config", "lint.json", "--format", "json", "check.sma"}
	if got, want := call("pawn", append([]string{"lint"}, lintArgs...), 1),
		call("pawnlint", lintArgs, 1); got != want || !strings.Contains(got, "style.todo-comment") {
		t.Fatalf("lint mismatch: got %q want %q", got, want)
	}
	call("pawn", []string{"build", "test.sma", "-d0", "-onew"}, 0)
	call("amxxpc", []string{"test.sma", "-d0", "-oold"}, 0)
	if !bytes.Equal(read("new.amxx"), read("old.amxx")) {
		t.Fatal("pawn build differs from standalone amxxpc")
	}
}

func TestCheckReadonlyAndExplicit(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	body := "public plugin_init() {\r\nreturn 1\r\n}\r\n"
	for name, source := range map[string]string{
		"a.sma":       body,
		"b.inc":       "// TODO: check\r\n",
		"clean.sma":   "public plugin_init() {}\n",
		"config.json": `{"rules":{"style.todo-comment":"warning"}}`,
	} {
		if err := os.WriteFile(name, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	execCheck := func(want int, args ...string) string {
		t.Helper()
		var out, errs bytes.Buffer
		if got := run(append([]string{"check"}, args...), nil, &out, &errs); got != want {
			t.Fatalf("%v: exit %d, want %d; stdout %q stderr %q", args, got, want, out.String(), errs.String())
		}
		return out.String()
	}
	out := execCheck(1, "--lint-config", "config.json", "b.inc", "./a.sma", "a.sma")
	if strings.Count(out, "a.sma: needs formatting") != 1 || !strings.Contains(out, "b.inc:1:") || !strings.Contains(out, "style.todo-comment") {
		t.Fatalf("unexpected report: %q", out)
	}
	if execCheck(0, "clean.sma") != "" || execCheck(0, "b.inc") != "" {
		t.Fatal("clean or explicitly disabled rule emitted a report")
	}
	for _, paths := range [][]string{{}, {"--write", "a.sma"}, {"a.sma", "--fix"}, {"--", "-"}, {"."}, {"../a.sma"}, {filepath.Join(dir, "a.sma")}, {"missing.inc"}} {
		if out := execCheck(2, paths...); out != "" {
			t.Fatalf("reported partial results for %v: %q", paths, out)
		}
	}
	got, err := os.ReadFile("a.sma")
	entries, errRead := os.ReadDir(".")
	if err != nil || errRead != nil || string(got) != body || len(entries) != 4 {
		t.Fatalf("check wrote or changed input: %v / %v / %v", err, errRead, entries)
	}
}
