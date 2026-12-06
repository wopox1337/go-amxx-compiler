package pawnfmt

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

var goldenOptions = Options{Indent: Spaces, Width: 2, Braces: SpaceBraces}

func goldenFixture(t *testing.T, name, suffix string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", name+"."+suffix+".pawn"))
	if err != nil {
		t.Fatal(err)
	}
	// Generate each newline variant independently of Git's checkout policy.
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func TestGoldenFormattingMatrix(t *testing.T) {
	for _, name := range []string{"menu", "modes", "statements", "malformed"} {
		input, golden := goldenFixture(t, name, "in"), goldenFixture(t, name, "golden")
		if bytes.Equal(input, golden) {
			t.Fatalf("fixture %s does not exercise formatting", name)
		}
		for _, style := range []struct {
			name, separator string
			final, bom      bool
		}{
			{"lf", "\n", true, false}, {"crlf-bom", "\r\n", true, true},
			{"crlf-no-final-break", "\r\n", false, false}, {"cr-no-final-break", "\r", false, false},
		} {
			configure := func(data []byte) []byte {
				if !style.final {
					data = bytes.TrimSuffix(data, []byte("\n"))
				}
				data = bytes.ReplaceAll(data, []byte("\n"), []byte(style.separator))
				if style.bom {
					data = append([]byte{0xef, 0xbb, 0xbf}, data...)
				}
				return data
			}
			t.Run(name+"/"+style.name, func(t *testing.T) {
				raw, want := configure(input), configure(golden)
				expect(t, string(raw), string(want), goldenOptions)
				assertRawTokens(t, raw, want)
				if name == "malformed" {
					marker := []byte("public broken()")
					_, before, okA := bytes.Cut(raw, marker)
					_, after, okB := bytes.Cut(want, marker)
					if !okA || !okB || !bytes.Equal(before, after) {
						t.Fatal("damaged region was rewritten")
					}
				}
			})
		}
	}
}

// Assert preservation independently of the formatter's structural guard.
func assertRawTokens(t *testing.T, source, formatted []byte) {
	t.Helper()
	before, after := syntax.Lex("test.sma", source, syntax.Options{}), syntax.Lex("test.sma", formatted, syntax.Options{})
	rawItems := func(lex syntax.Result) []syntax.Item {
		var result []syntax.Item
		for _, item := range lex.Items {
			if item.Kind != syntax.Whitespace || len(bytes.Trim(lex.Bytes(item.Span), " \t")) != 0 {
				result = append(result, item)
			}
		}
		return result
	}
	a, b := rawItems(before), rawItems(after)
	if len(a) != len(b) {
		t.Fatalf("non-whitespace item count changed from %d to %d", len(a), len(b))
	}
	for i, x := range a {
		y := b[i]
		if x.Kind != y.Kind || x.Flags != y.Flags || !bytes.Equal(before.Bytes(x.Span), after.Bytes(y.Span)) {
			t.Errorf("item %d changed from %q to %q", i, before.Bytes(x.Span), after.Bytes(y.Span))
		}
	}
}

func TestInvalidBytesOutsideEditedRegion(t *testing.T) {
	input := "public valid(){\nreturn 1\n}\n#if UNKNOWN\n  \xff\x00\v\f  #emit 0\n   \n#endif\n"
	want := "public valid() {\n  return 1\n}\n#if UNKNOWN\n  \xff\x00\v\f  #emit 0\n   \n#endif\n"
	expect(t, input, want, goldenOptions)
	assertRawTokens(t, []byte(input), []byte(want))
}

func TestGoldenStockImageMatrix(t *testing.T) {
	ref := stockReference(t)
	for _, name := range []string{"modes", "statements"} {
		a, b := goldenFixture(t, name, "in"), goldenFixture(t, name, "golden")
		for _, debug := range []string{"-d0", "-d2", "-d3"} {
			t.Run(name+"/"+debug, func(t *testing.T) { compareStockImage(t, ref, a, b, debug) })
		}
		if name == "modes" {
			t.Run(name+"/extra-branch", func(t *testing.T) { compareStockImage(t, ref, a, b, "-d2", "EXTRA_DEMO=1") })
		}
	}
	a, b := goldenFixture(t, "menu", "in"), goldenFixture(t, "menu", "golden")
	for _, sdk := range []struct{ name, variable string }{{"current", "AMXX_UPSTREAM"}, {"1.8.2", "AMXX_UPSTREAM_182"}, {"1.9", "AMXX_UPSTREAM_190"}} {
		t.Run("menu/"+sdk.name, func(t *testing.T) {
			root := os.Getenv(sdk.variable)
			if root == "" {
				t.Skipf("set %s to the pinned SDK checkout", sdk.variable)
			}
			include, err := filepath.Abs(filepath.Join(root, "plugins", "include"))
			if err != nil {
				t.Fatal(err)
			}
			compareStockImage(t, ref, a, b, "-d2", "-i"+include)
		})
	}
}

func TestUpstreamStockImageCorpus(t *testing.T) {
	ref := stockReference(t)
	root := os.Getenv("AMXX_UPSTREAM")
	if root == "" {
		t.Skip("set AMXX_UPSTREAM to the pinned upstream tree")
	}
	plugins, err := filepath.Abs(filepath.Join(root, "plugins"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"adminhelp.sma", "antiflood.sma", "nextmap.sma"} {
		t.Run(file, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(plugins, file))
			if err != nil {
				t.Fatal(err)
			}
			result, err := Format(file, raw, goldenOptions)
			if err != nil || result.Withheld {
				t.Fatalf("format upstream file: %v, withheld=%v", err, result.Withheld)
			}
			t.Logf("%d verified whitespace edits", len(result.Edits))
			assertRawTokens(t, raw, result.Source)
			compareStockImage(t, ref, raw, result.Source, "-d2", "-i"+filepath.Join(plugins, "include"))
		})
	}
}

func stockReference(t *testing.T) string {
	t.Helper()
	ref := os.Getenv("AMXX_REFERENCE")
	if runtime.GOOS != "linux" || ref == "" {
		t.Skip("set AMXX_REFERENCE to the pinned Linux stock compiler")
	}
	path, err := filepath.Abs(ref)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// The stock launcher dlopens amxxpc32.so from the pinned SDK directory.
// The fixture runs in a temporary working directory, not beside the launcher.
func stockCompilerCommand(reference string, args ...string) *exec.Cmd {
	cmd := exec.Command(reference, args...)
	libraryPath := filepath.Dir(reference)
	if prior := os.Getenv("LD_LIBRARY_PATH"); prior != "" {
		libraryPath += string(os.PathListSeparator) + prior
	}
	cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+libraryPath)
	return cmd
}

func compareStockImage(t *testing.T, reference string, original, formatted []byte, opts ...string) {
	t.Helper()
	dir := t.TempDir()
	compile := func(data []byte) []byte {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "test.sma"), data, 0600); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "test.amxx")
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		cmd := stockCompilerCommand(reference, append([]string{"test.sma", "-otest.amxx"}, opts...)...)
		cmd.Dir = dir
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("stock compile %v: %v\n%s", opts, err, log)
		}
		image, err := os.ReadFile(path)
		if err != nil || len(image) == 0 {
			t.Fatalf("stock produced no artifact %v: %v\n%s", opts, err, log)
		}
		return image
	}
	before, after := compile(original), compile(formatted)
	if bytes.Equal(before, after) {
		return
	}
	// The original compiler can append excess bytes after its actual debug
	// records (#922). Do not waive differences in non-debug images.
	a, memA, dbgA := meaningfulStockPayload(t, before)
	b, memB, dbgB := meaningfulStockPayload(t, after)
	if !dbgA || !dbgB || memA != memB || !bytes.Equal(a, b) {
		t.Fatalf("stock executable or debug records changed (%d vs %d bytes)", len(before), len(after))
	}
	t.Log("stock containers differ only in surplus bytes after the debug tables")
}
