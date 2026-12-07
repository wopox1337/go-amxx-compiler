package pawnlintcli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

func put(t *testing.T, root, name, contents string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func invoke(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run("pawnlint", args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

const projectConfig = `{
  "rules":{"style.todo-comment":"info"},
  "overrides":[
    {"files":"examples/**","rules":{"style.todo-comment":"warning"}},
    {"files":"generated/**","rules":{"style.todo-comment":"off"}}
  ]
}`

func TestRecursivePathsAndDeterminism(t *testing.T) {
	root := t.TempDir()
	put(t, root, "lint.json", projectConfig)
	put(t, root, "examples/gui/demo.INC", "// TODO: GUI\n")
	put(t, root, "main.sma", "// TODO: main\n")
	put(t, root, ".git/sample.sma", "// TODO: ignored metadata\n")
	put(t, root, "generated/vendor.sma", "// TODO: ignored by config\n")
	put(t, root, "readme.md", "// TODO: not Pawn\n")
	put(t, root, "explicit.txt", "// TODO: explicit\n")
	opts := []string{"-root", root, "-config", "lint.json", "-format", "json"}
	code, out, errOut := invoke(t, "", append(opts, ".", "examples", filepath.Join(root, "explicit.txt"))...)
	if code != 1 || errOut != "" {
		t.Fatalf("run: %d %q %q", code, out, errOut)
	}
	var findings []pawnlint.Finding
	if err := json.Unmarshal([]byte(out), &findings); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range findings {
		paths = append(paths, f.Path)
	}
	if want := []string{"examples/gui/demo.INC", "explicit.txt", "main.sma"}; !reflect.DeepEqual(paths, want) ||
		findings[0].Severity != pawnlint.Warning || findings[1].Severity != pawnlint.Info {
		t.Fatalf("unexpected findings: %+v", findings)
	}
	code2, out2, errOut2 := invoke(t, "", append(opts, "explicit.txt", "examples", ".")...)
	if code != code2 || out != out2 || errOut2 != "" {
		t.Fatalf("different report after reordering inputs: %d %s %s", code2, out2, errOut2)
	}
}

func TestThresholdsAndStdin(t *testing.T) {
	root := t.TempDir()
	put(t, root, "lint.json", projectConfig)
	put(t, root, "examples/staged.sma", "// TODO: disk")
	for _, tc := range []struct {
		threshold string
		path      string
		code      int
		sev       string
	}{
		{"info", "draft.sma", 1, "info"},
		{"warning", "draft.sma", 0, "info"},
		{"warning", "examples/draft.sma", 1, "warning"},
		{"error", "examples/draft.sma", 0, "warning"},
		{"off", "examples/draft.sma", 0, "warning"},
	} {
		code, out, errOut := invoke(t, "// TODO: input\r\n", "-root", root, "-config", "lint.json",
			"-fail-on", tc.threshold, "-stdin-path", tc.path, "-")
		if want := tc.path + ":1:4: " + tc.sev + " style.todo-comment: TODO comment\n"; code != tc.code || out != want || errOut != "" {
			t.Errorf("%+v => %d %q %q; want %q", tc, code, out, errOut, want)
		}
	}
	code, out, errOut := invoke(t, "", "-root", root, "-format", "json")
	if code != 0 || out != "[]\n" || errOut != "" {
		t.Fatalf("no automatic config: %d %q %q", code, out, errOut)
	}
}

func TestSARIFReport(t *testing.T) {
	root := t.TempDir()
	put(t, root, "lint.json", projectConfig)
	code, out, errOut := invoke(t,
		`public ñame() { return 1; } // TODO: check
// pawnlint-disable-next-line style.unknown -- typo
`, "-root", root, "-config", "lint.json", "-format", "sarif", "-stdin-path", "test dir/space #.sma", "-")
	if code != 1 || errOut != "" {
		t.Fatalf("run: %d %q %q", code, out, errOut)
	}
	var doc sarif
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Version != "2.1.0" || doc.Schema == "" || len(doc.Runs) != 1 {
		t.Fatalf("invalid SARIF header: %s", out)
	}
	r := doc.Runs[0]
	if r.Tool.Driver.Name != "pawnlint" || r.ColumnKind != "unicodeCodePoints" || len(r.Tool.Driver.Rules) != 2 || len(r.Results) != 2 {
		t.Fatalf("invalid SARIF run: %+v", r)
	}
	a, b := r.Results[0], r.Results[1]
	if a.RuleID != pawnlint.TODOComment || a.RuleIndex != 1 || a.Level != "note" ||
		b.RuleID != pawnlint.SuppressionDiagnostic || b.RuleIndex != 0 || b.Level != "warning" {
		t.Fatalf("wrong SARIF levels or rule indexes: %+v", r.Results)
	}
	p := a.Locations[0].Physical
	if p.Artifact.URI != "test%20dir/space%20%23.sma" || p.Region.StartLine != 1 ||
		p.Region.EndLine != 1 || p.Region.StartColumn != 32 || p.Region.EndColumn != 37 {
		t.Fatalf("wrong SARIF location: %+v", p)
	}
}

func TestInputErrorsAndHelp(t *testing.T) {
	root := t.TempDir()
	put(t, root, "dup.sma", "")
	put(t, root, "invalid.json", "{")
	for _, args := range [][]string{
		{"-config", "invalid.json"}, {"-format", "xml"}, {"-fail-on", "warn"},
		{"-stdin-path", "dup.sma", "dup.sma", "-"}, {"-", "-"},
		{"-stdin-path", "../outside.sma", "-"}, {"-stdin-path", "dup.sma"},
		{"missing.sma"}, {"../outside.sma"},
	} {
		code, out, errOut := invoke(t, "", append([]string{"-root", root}, args...)...)
		if code != 2 || out != "" || !strings.Contains(errOut, "pawnlint:") {
			t.Errorf("%v => %d %q %q", args, code, out, errOut)
		}
	}
	code, out, errOut := invoke(t, "", "-help")
	if code != 0 || out != "" || !strings.Contains(errOut, "Usage: pawnlint") {
		t.Fatalf("help: %d %q %q", code, out, errOut)
	}
}

func TestSymlinkInputs(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	put(t, root, "lint.json", projectConfig)
	put(t, outside, "outside.sma", "// TODO: must not read")
	if err := os.Symlink(filepath.Join(outside, "outside.sma"), filepath.Join(root, "link.sma")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "outside")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("lint.json", filepath.Join(root, "config-link.json")); err != nil {
		t.Fatal(err)
	}
	opts := []string{"-root", root, "-config", "lint.json", "-format", "json"}
	if code, out, errOut := invoke(t, "", opts...); code != 0 || out != "[]\n" || errOut != "" {
		t.Fatalf("recursive scan followed symlink: %d %q %q", code, out, errOut)
	}
	for _, args := range [][]string{
		{"link.sma"}, {"outside"}, {"outside/outside.sma"}, {"-config", "config-link.json"},
		{filepath.Join(outside, "outside.sma")},
	} {
		code, _, errOut := invoke(t, "", append(opts, args...)...)
		if code != 2 || errOut == "" {
			t.Errorf("unsafe path %v: %d %q", args, code, errOut)
		}
	}
}

func TestProcessStatusAndStreams(t *testing.T) {
	if runtime.GOOS == "wasip1" {
		t.Skip("WASI has no process execution")
	}
	root := t.TempDir()
	put(t, root, "lint.json", projectConfig)
	exe := filepath.Join(root, "pawnlint")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	b := exec.CommandContext(t.Context(), "go", "build", "-o", exe, "../../cmd/pawnlint")
	if out, err := b.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-root", root, "-config", "lint.json", "-fail-on", "info", "-format", "json", "-")
	cmd.Stdin = strings.NewReader("// TODO: check")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || stderr.Len() != 0 ||
		!bytes.Contains(out, []byte(`"path":"stdin.sma","rule":"style.todo-comment","severity":"info"`)) {
		t.Fatalf("binary: %v %q %q", err, out, stderr.String())
	}
}

func TestReadLimitAndWriteError(t *testing.T) {
	if _, err := readLimited(strings.NewReader("abcd"), 3); err == nil {
		t.Fatal("strict read limit expected")
	}
	root := t.TempDir()
	if code := Run("pawnlint", []string{"-root", root, "-format", "json"}, strings.NewReader(""), failingWriter{}, io.Discard); code != 2 {
		t.Fatalf("write error exit = %d", code)
	}
	if got := printable("a\x1b[31m\u202eb"); got != `a\x1b[31m\u202eb` {
		t.Fatalf("unsanitized output %q", got)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestCyclomaticComplexityConfigAndExit(t *testing.T) {
	root := t.TempDir()
	put(t, root, "lint.json", `{"rules":{"flow.cyclomatic-complexity":"warning"},"complexity":{"max":1,"variant":"modified"}}`)
	args := []string{"-root", root, "-config", "lint.json", "-format", "json", "-"}
	src := "public think(x) { if (x) return 1; return 0; }\n"
	code, out, stderr := invoke(t, src, args...)
	if code != 1 || stderr != "" {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, stderr)
	}
	var got []pawnlint.Finding
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Rule != pawnlint.CyclomaticComplexity ||
		got[0].Message != `Function "think" has cyclomatic complexity 2 (maximum 1)` {
		t.Fatalf("got %+v", got)
	}
	put(t, root, "lint.json", `{"complexity":{"max":1,"variant":"classic","varaint":false}}`)
	if code, out, stderr := invoke(t, src, args...); code != 2 || out != "" || !strings.Contains(stderr, "unknown complexity field") {
		t.Fatalf("invalid config: exit %d, output %q, stderr %q", code, out, stderr)
	}
}
