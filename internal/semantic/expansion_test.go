package semantic

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func getExpansion(t *testing.T, m *Model, name string) MacroExpansion {
	t.Helper()
	r := refs(m, name, ValueName)
	for _, ref := range r {
		if ref.Expansion != 0 {
			return m.Expansions[ref.Expansion-1]
		}
	}
	t.Fatalf("no expansion trace for %q: %+v", name, r)
	return MacroExpansion{}
}

func textPieces(m *Model, list []ExpansionPiece) string {
	var out string
	for _, p := range list {
		out += raw(m, p.Origin)
	}
	return out
}

func expansionDemo(t *testing.T) (*Model, Source, Source) {
	t.Helper()
	src := sourceFile(t, "expansion-demo.sma")
	inc := sourceFile(t, "expansion-defs.inc")
	m := Analyze(src, Options{EvaluateConditions: true, TraceMacroExpansions: true,
		ResolveInclude: func(req IncludeRequest) (Source, bool) { return inc, req.Path == inc.Name }})
	return m, src, inc
}

func TestExpansionProvenance(t *testing.T) {
	m, _, _ := expansionDemo(t)
	checkModel(t, m)
	e := getExpansion(t, m, "AGAIN")
	if e.Status != ExpansionComplete || raw(m, e.Invocation) != "AGAIN( ADD((1 + 2), 3) )" {
		t.Fatalf("outer invocation: %+v", e)
	}
	output, ok := m.ExpandedText(m.References[e.Reference-1].Expansion)
	if !ok || string(output) != "(( (((1 + 2))+( 3)) )+( 2))" {
		t.Fatalf("output %q, complete=%v", output, ok)
	}
	var names []string
	var parents []ExpansionFrameID
	for _, f := range e.Frames {
		names = append(names, m.Macros[f.Macro-1].Name)
		parents = append(parents, f.Parent)
	}
	if want := []string{"AGAIN", "SCALE", "ADD", "ADD", "VALUE", "UNIT"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("frames=%v want %v", names, want)
	}
	if want := []ExpansionFrameID{0, 1, 2, 3, 3, 5}; !reflect.DeepEqual(parents, want) {
		t.Fatalf("parents=%v want %v", parents, want)
	}
	if textPieces(m, e.Frames[0].Arguments[0].Pieces) != " ADD((1 + 2), 3) " ||
		textPieces(m, e.Frames[3].Arguments[1].Pieces) != " 3" {
		t.Fatalf("captured arguments do not preserve whitespace: %+v", e.Frames)
	}
	foundOriginal, foundInclude := false, false
	for _, p := range e.Pieces {
		if p.Origin.File == 1 && raw(m, p.Origin) == "(1 + 2)" {
			foundOriginal = true
			if raw(m, p.Placeholder) != "%0" || p.Frame != 4 {
				t.Fatalf("missing argument substitution edge: %+v", p)
			}
		}
		if p.Origin.File == 2 && raw(m, p.Origin) == "2" && p.Frame == 6 {
			foundInclude = true
		}
	}
	if !foundOriginal || !foundInclude {
		t.Fatalf("missing argument or include provenance: %+v", e.Pieces)
	}
}

func TestExpansionCompilerListingParity(t *testing.T) {
	m, src, inc := expansionDemo(t)
	e := getExpansion(t, m, "AGAIN")
	text, ok := m.ExpandedText(m.References[e.Reference-1].Expansion)
	if !ok {
		t.Fatalf("expansion incomplete: %+v", e)
	}
	want := append([]byte("    return "), text...)
	want = append(want, ';', '\n')
	dir := t.TempDir()
	path := filepath.Join(dir, src.Name)
	for _, f := range []Source{src, inc} {
		if err := os.WriteFile(filepath.Join(dir, f.Name), f.Bytes, 0600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := compiler.Compile(t.Context(), compiler.Request{SourcePath: path, Output: compiler.Listing})
	if err != nil || result.Artifact == nil || !bytes.Contains(result.Artifact.Bytes, want) {
		t.Fatalf("Go compiler preprocessed listing does not contain %q: err=%v result=%+v", want, err, result)
	}
	if ref := os.Getenv("AMXX_REFERENCE"); ref != "" {
		ref, err = filepath.Abs(ref)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), ref, src.Name, "-l", "-oout")
		cmd.Dir = dir
		log, runErr := cmd.CombinedOutput()
		// In listing mode the legacy wrapper can complain about missing AMX;
		// the artifact this test checks is the listing, not an AMX image.
		data, readErr := os.ReadFile(filepath.Join(dir, "out.lst"))
		if readErr != nil || !bytes.Contains(data, want) {
			t.Fatalf("pinned listing mismatch: want %q; run=%v read=%v output=%s listing=%s", want, runErr, readErr, log, data)
		}
	}
}

func TestExpansionUnknownIsNotFinalText(t *testing.T) {
	src := Source{Name: "uncertain.sma", Bytes: []byte(`#pragma semicolon 1
#define LOOP OTHER
#define OTHER LOOP
#define STR(%0) #%0
#define BAD(%0, %1) (%0 + %1)
#define NEED(%0) (%0)
#define WRAP NEED
#define xF x1
#define HEX 0xF
new cycle = LOOP;
new stringized[] = STR(hello);
new unsupported = BAD(1,2);
new boundary = WRAP(1);
new quoted = NEED("literal");
new ambiguous_number = HEX;
#define LOST 12
#include "unknown.inc"
new ambiguous = LOST;
`)}
	m := Analyze(src, Options{TraceMacroExpansions: true})
	for name, want := range map[string]ExpansionReason{
		"LOOP": MacroCycle, "STR": MacroReplacement, "BAD": MacroPattern,
		"WRAP": MacroBoundary, "NEED": MacroInvocation, "LOST": MacroEnvironment, "HEX": MacroBoundary,
	} {
		e := getExpansion(t, m, name)
		if e.Status != ExpansionUnknown || e.Reason != want || len(e.Pieces) != 0 {
			t.Fatalf("%s trace should stay unknown (%s): %+v", name, want, e)
		}
		if _, ok := m.ExpandedText(m.References[e.Reference-1].Expansion); ok {
			t.Fatalf("exported unknown replacement: %s", name)
		}
	}
}

func TestExpansionBudget(t *testing.T) {
	grow := []byte("#define X(%0) (%0)+(%0)\nnew out = ")
	for range 20 {
		grow = append(grow, []byte("X(")...)
	}
	grow = append(grow, '1')
	for range 20 {
		grow = append(grow, ')')
	}
	grow = append(grow, ';', '\n')
	m := Analyze(Source{Name: "grow.sma", Bytes: grow}, Options{TraceMacroExpansions: true})
	e := getExpansion(t, m, "X")
	if e.Status != ExpansionUnknown || e.Reason != MacroLimit || len(e.Frames) > maxExpansionSteps {
		t.Fatalf("unbounded growth or non-conservative output: %+v", e)
	}
}

func FuzzExpansionProvenance(f *testing.F) {
	for _, seed := range []string{"1", "OUT(2)", "(a + b)", "a, b", "\xff", "#%0", "OTHER(x)"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, arg []byte) {
		if len(arg) > 1024 {
			t.Skip()
		}
		src := append([]byte("#define OUT(%0) ((%0)+(%0))\n#define A 1\nnew v = OUT("), arg...)
		src = append(src, []byte(");\n")...)
		m := Analyze(Source{Name: "editor.sma", Bytes: src}, Options{TraceMacroExpansions: true})
		checkModel(t, m)
		checkPieces := func(parts []ExpansionPiece, frames int) {
			for _, p := range parts {
				if p.Origin.File <= 0 || int(p.Origin.File) > len(m.Files) || p.Frame < 0 || int(p.Frame) > frames || p.Origin.Start < 0 ||
					p.Origin.End <= p.Origin.Start || p.Origin.End > len(m.Files[p.Origin.File-1].Bytes) {
					t.Fatalf("invalid expansion piece %+v", p)
				}
				if p.Placeholder.File != 0 {
					s := raw(m, p.Placeholder)
					if len(s) != 2 || s[0] != '%' || !digitByte(s[1]) {
						t.Fatalf("bad placeholder %q", s)
					}
				}
			}
		}
		for i, trace := range m.Expansions {
			for j, frame := range trace.Frames {
				if frame.Macro <= 0 || int(frame.Macro) > len(m.Macros) || frame.Parent < 0 || int(frame.Parent) > j {
					t.Fatalf("invalid frame %+v", frame)
				}
				checkPieces(frame.Invocation, j)
				for _, arg := range frame.Arguments {
					checkPieces(arg.Pieces, j)
				}
			}
			checkPieces(trace.Pieces, len(trace.Frames))
			data, ok := m.ExpandedText(ExpansionID(i + 1))
			if ok != (trace.Status == ExpansionComplete) || len(data) > maxExpansionBytes || !ok && len(trace.Pieces) > 0 {
				t.Fatalf("incorrect trace status or limit: %+v", trace)
			}
		}
	})
}
