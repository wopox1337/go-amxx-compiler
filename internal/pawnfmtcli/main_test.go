package pawnfmtcli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const before = "public plugin_init() {\r\nreturn __LINE__\r\n}"
const after = "public plugin_init() {\r\n    return __LINE__\r\n}"

func TestStdinModes(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"default", nil, 0, after},
		{"tabs", []string{"--indent=tabs", "-"}, 0, strings.Replace(after, "    return", "\treturn", 1)},
		{"check", []string{"--check", "--stdin-filename=stdin.sma"}, 1, "stdin.sma\n"},
		{"diff", []string{"--diff", "--stdin-filename=stdin.sma", "-"}, 0,
			"--- stdin.sma\n+++ stdin.sma\n@@ -1,3 +1,3 @@\n public plugin_init() {\r\n-return __LINE__\r\n+    return __LINE__\r\n }\n\\ No newline at end of file\n"},
		{"reject-write", []string{"--write", "-"}, 2, ""},
		{"reject-mixed", []string{"--check", "-", "test.sma"}, 2, ""},
		{"reject-flags", []string{"--write", "--diff"}, 2, ""},
		{"reject-style", []string{"--indent=other"}, 2, ""},
		{"reject-width", []string{"--width=0"}, 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, log bytes.Buffer
			if status := Run("pawnfmt", tc.args, strings.NewReader(before), &out, &log); status != tc.code || out.String() != tc.want {
				t.Fatalf("exit %d, stdout=%q, stderr=%q; want %d, stdout=%q", status, &out, &log, tc.code, tc.want)
			}
			if tc.code != 2 && log.Len() != 0 || tc.code == 2 && log.Len() == 0 {
				t.Fatalf("unexpected stderr: %q", &log)
			}
		})
	}
}

func TestRecursiveModesOnlyWriteChangedRegularSources(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	dotgit := filepath.Join(root, ".git")
	if err := os.Mkdir(dotgit, 0700); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(root, "main.SMA")
	include := filepath.Join(sub, "test.inc")
	clean := filepath.Join(sub, "clean.pwn")
	nonPawn := filepath.Join(root, "keep.txt")
	gitMeta := filepath.Join(dotgit, "leave.sma")
	sources := map[string]string{main: before, include: before, clean: after, nonPawn: before, gitMeta: before}
	stats := make(map[string]os.FileInfo)
	for path, content := range sources {
		if err := os.WriteFile(path, []byte(content), 0640); err != nil {
			t.Fatal(err)
		}
		stats[path] = stat(t, path)
	}
	var out, log bytes.Buffer
	for _, flag := range []string{"--check", "--diff"} {
		out.Reset()
		log.Reset()
		want := 0
		if flag == "--check" {
			want = 1
		}
		if code := Run("pawnfmt", []string{flag, root, main}, strings.NewReader(""), &out, &log); code != want {
			t.Fatalf("%s exit %d: %s", flag, code, &log)
		}
		if !strings.Contains(out.String(), main) || !strings.Contains(out.String(), include) ||
			strings.Contains(out.String(), clean) || strings.Contains(out.String(), nonPawn) ||
			strings.Contains(out.String(), gitMeta) || strings.Contains(out.String(), ".pawnfmt-") {
			t.Fatalf("%s selected incorrect paths: %s", flag, &out)
		}
		if flag == "--check" && out.String() != main+"\n"+include+"\n" {
			t.Fatalf("duplicate or misordered check output: %s", &out)
		}
		for name, snapshot := range stats {
			if data := read(t, name); data != sources[name] || !sameSnapshot(snapshot, stat(t, name)) {
				t.Fatalf("%s changed %s", flag, name)
			}
		}
	}
	log.Reset()
	if code := Run("pawnfmt", []string{"--write", root}, strings.NewReader(""), io.Discard, &log); code != 0 {
		t.Fatalf("write exit %d: %s", code, &log)
	}
	for name, snapshot := range stats {
		st := stat(t, name)
		data := read(t, name)
		if name == main || name == include {
			if data != after || st.Mode() != snapshot.Mode() || os.SameFile(snapshot, st) {
				t.Fatalf("expected replacement of %s with unchanged mode; data=%q, mode=%v", name, data, st.Mode())
			}
		} else if data != sources[name] || !sameSnapshot(snapshot, st) {
			t.Fatalf("changed unselected or clean file %s", name)
		}
	}
	files, err := filepath.Glob(filepath.Join(root, ".pawnfmt-*.tmp"))
	if err != nil || len(files) != 0 {
		t.Fatalf("left temporary files: %v, %v", files, err)
	}
}

func TestExplicitAndDiscoveredSymlinks(t *testing.T) {
	external := t.TempDir()
	target := filepath.Join(external, "external.sma")
	if err := os.WriteFile(target, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	fileLink := filepath.Join(root, "linked.inc")
	dirLink := filepath.Join(root, "linked-dir")
	if err := os.Symlink(target, fileLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(external, dirLink); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{fileLink, dirLink + string(filepath.Separator)} {
		var log bytes.Buffer
		if code := Run("pawnfmt", []string{"--write", path}, strings.NewReader(""), io.Discard, &log); code != 2 {
			t.Fatalf("explicit symlink treated as source: %d, %s", code, &log)
		}
	}
	var log bytes.Buffer
	if code := Run("pawnfmt", []string{"--write", root}, strings.NewReader(""), io.Discard, &log); code != 0 {
		t.Fatalf("recursive write with links: %d, %s", code, &log)
	}
	if got := read(t, target); got != before {
		t.Fatalf("changed symlink target: %q", got)
	}
}

func TestReplacementRefusesChangedFileAndCleansTemp(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "main.sma")
	if err := os.WriteFile(name, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot := stat(t, name)
	dir, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	const concurrently = "editor changed this file"
	if err := os.WriteFile(name, []byte(concurrently), 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceRegular(dir, "main.sma", snapshot, []byte(before), []byte(after)); !errors.Is(err, changedFile) {
		t.Fatalf("concurrent change not refused: %v", err)
	}
	if data := read(t, name); data != concurrently {
		t.Fatalf("overwrote concurrent change: %q", data)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary file not removed: %v, %v", entries, err)
	}
}

func TestRealCommandExitCodes(t *testing.T) {
	filename := "pawnfmt"
	if runtime.GOOS == "windows" {
		filename += ".exe"
	}
	bin := filepath.Join(t.TempDir(), filename)
	build := exec.Command("go", "build", "-o", bin, "../../cmd/pawnfmt")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build command: %v\n%s", err, out)
	}
	path := filepath.Join(t.TempDir(), "test.sma")
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"--check", path}, 1},
		{[]string{"--diff", path}, 0},
		{[]string{"--write", path}, 0},
		{[]string{"--check", path}, 0},
		{[]string{"--write", filepath.Join(filepath.Dir(path), "missing.inc")}, 2},
	} {
		cmd := exec.Command(bin, tc.args...)
		out, err := cmd.CombinedOutput()
		got := 0
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("launch %v: %v\n%s", tc.args, err, out)
			}
			got = exit.ExitCode()
		}
		if got != tc.want {
			t.Fatalf("pawnfmt %v exit %d, want %d\n%s", tc.args, got, tc.want, out)
		}
	}
}

func stat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func read(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
