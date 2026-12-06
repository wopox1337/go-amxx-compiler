package compat

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlintcli"
)

func TestSafeLintFixPreservesAMXImage(t *testing.T) {
	compiler := buildCompiler(t)
	root := t.TempDir()
	path := filepath.Join(root, "tag_probe.sma")
	const before = "#pragma semicolon 1\r\n" +
		"enum Badge:BadgeCount { FirstBadge };\r\n" +
		"public badge(value) { return _:Badge:Badge:Badge:value; } // café 🐱\r\n"
	writeFile(t, path, before)
	writeFile(t, filepath.Join(root, "lint.json"), `{"rules":{"tags.repeated-cast":"warning"}}`)

	build := func() []byte {
		t.Helper()
		if err := os.Remove(filepath.Join(root, "result.amxx")); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		result := runCompiler(t, compiler, root, []string{"tag_probe.sma", "-d0", "-C-", "-oresult"})
		plugin := result.files["result.amxx"]
		if result.exit != 0 || len(plugin) == 0 {
			t.Fatalf("compile exit %d: %s", result.exit, result.stdout)
		}
		_, image := decodePlugin(t, plugin)
		return image
	}
	original := build()
	var report, diagnostics bytes.Buffer
	args := []string{"-root", root, "-config", "lint.json", "--fix", "tag_probe.sma"}
	if exit := pawnlintcli.Run("pawnlint", args, strings.NewReader(""), &report, &diagnostics); exit != 0 {
		t.Fatalf("fix exit %d: %s %s", exit, report.String(), diagnostics.String())
	}
	want := strings.Replace(before, "Badge:Badge:Badge:", "Badge:", 1)
	if fixed, err := os.ReadFile(path); err != nil || string(fixed) != want {
		t.Fatalf("fix produced %q, want %q (error: %v)", fixed, want, err)
	}
	if changed := build(); !bytes.Equal(original, changed) {
		t.Fatal("safe tag cleanup changed the compiled AMX image")
	}
}
