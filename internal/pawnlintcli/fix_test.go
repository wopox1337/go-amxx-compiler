package pawnlintcli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const lintFixSource = "#pragma semicolon 1\r\nenum Badge:BadgeCount { FirstBadge };\r\n" +
	"public badge(value) { return _:Badge:Badge:Badge:value; } // я🐱\r\n"

func TestSafeFixCLI(t *testing.T) {
	root := t.TempDir()
	path := "scripting/score.sma"
	put(t, root, path, lintFixSource)
	put(t, root, "lint.json", `{"rules":{"tags.repeated-cast":"warning"}}`)
	args := []string{"-root", root, "-config", "lint.json", "-format", "json"}
	target := filepath.Join(root, filepath.FromSlash(path))
	contents := func() string {
		t.Helper()
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	snapshot, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	normal, report, errLog := invoke(t, "", append(args, path)...)
	if normal != exitFindings || !strings.Contains(report, "tags.repeated-cast") || errLog != "" || contents() != lintFixSource {
		t.Fatalf("plain command changed state: %d %q %q", normal, report, errLog)
	}
	dry, preview, log := invoke(t, "", append(args, "--dry-run", "scripting")...)
	start := strings.Index(lintFixSource, "Badge:Badge:Badge:")
	step := len("Badge:")
	wantLog := fmt.Sprintf("pawnlint: %s: remove repeated tag at bytes [%d,%d)\npawnlint: %s: remove repeated tag at bytes [%d,%d)\n",
		path, start+step, start+2*step, path, start+2*step, start+3*step)
	if dry != normal || preview != report || log != wantLog || contents() != lintFixSource {
		t.Fatalf("dry run: %d %q %q", dry, preview, log)
	}
	if code, _, log := invoke(t, lintFixSource, append(args, "--dry-run", "-")...); code != exitFindings || !strings.Contains(log, "stdin.sma: remove") {
		t.Fatalf("dry run on stdin: %d %q", code, log)
	}
	if runtime.GOOS == "wasip1" {
		if code, _, log := invoke(t, "", append(args, "--fix", path)...); code != exitFailure || !strings.Contains(log, "permissions") {
			t.Fatalf("WASI fix must be rejected: %d %q", code, log)
		}
		return
	}
	for _, request := range [][]string{{"--fix", "--dry-run", path}, {"--fix"}, {"--fix", "scripting"}, {"--fix", "-"}, {"--fix", path, path}} {
		if code, _, log := invoke(t, "", append(args, request...)...); code != exitFailure || log == "" || contents() != lintFixSource {
			t.Fatalf("invalid request %v: %d %q", request, code, log)
		}
	}
	code, after, out := invoke(t, "", append(args, "--fix", path)...)
	want := strings.ReplaceAll(lintFixSource, "Badge:Badge:Badge:", "Badge:")
	if code != exitOK || after != "[]\n" || out != "" || contents() != want {
		t.Fatalf("fix: %d %q %q; content %q want %q", code, after, out, contents(), want)
	}
	stat, err := os.Stat(target)
	if err != nil || stat.Mode().Perm() != snapshot.Mode().Perm() {
		t.Fatalf("changed file permissions: %v, %v", stat, err)
	}
	code, after, out = invoke(t, "", append(args, "--fix", path)...)
	if code != exitOK || after != "[]\n" || out != "" || contents() != want {
		t.Fatalf("repeated fix: %d %q %q", code, after, out)
	}
	again, err := os.Stat(target)
	if err != nil || !os.SameFile(stat, again) {
		t.Fatalf("no-op fix rewrote the file: %v %v", again, err)
	}
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected temporary files: %v %v", entries, err)
	}
}

func TestFixReplaceKeepsConcurrentEdits(t *testing.T) {
	if runtime.GOOS == "wasip1" {
		t.Skip("WASI does not preserve mode bits")
	}
	root := t.TempDir()
	put(t, root, "script.sma", lintFixSource)
	path := filepath.Join(root, "script.sma")
	snapshot, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	other := bytes.ReplaceAll([]byte(lintFixSource), []byte("public badge"), []byte("public other"))
	if err := os.WriteFile(path, other, 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceLintSource(dir, "script.sma", snapshot, []byte(lintFixSource), []byte("fix output")); !errors.Is(err, errFixChanged) {
		t.Fatalf("changed input wasn't rejected: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(other, got) {
		t.Fatalf("concurrent edit lost: %q, %v", got, err)
	}
}
