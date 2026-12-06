package semantic

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func sourceFile(t *testing.T, name string) Source {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return Source{Name: name, Bytes: raw}
}

func raw(m *Model, l Location) string {
	return string(m.Files[l.File-1].Bytes[l.Start:l.End])
}

func refs(m *Model, name string, ns Namespace) []Reference {
	var out []Reference
	for _, r := range m.References {
		if r.Name == name && r.Namespace == ns {
			out = append(out, r)
		}
	}
	return out
}

func getSymbol(t *testing.T, m *Model, r Reference) Symbol {
	t.Helper()
	if r.Status != Resolved || len(r.Candidates) != 1 {
		t.Fatalf("%s not uniquely resolved: %+v", r.Name, r)
	}
	return m.Symbols[r.Candidates[0]-1]
}

func TestSemanticScopes(t *testing.T) {
	root := sourceFile(t, "scopes.sma")
	lib := sourceFile(t, "lib.inc")
	m := Analyze(root, Options{ResolveInclude: func(req IncludeRequest) (Source, bool) {
		if req.From != root.Name || req.Path != lib.Name || !req.Quoted || !req.LocalSearch || req.Optional {
			t.Fatalf("request %+v", req)
		}
		return lib, true
	}})
	checkModel(t, m)
	if len(m.Files) != 2 || m.Files[1].IncludedBy != 1 || m.Includes[0].File != 2 || m.Includes[0].Status != IncludeLoaded {
		t.Fatalf("wrong include provenance: %+v", m.Includes)
	}
	globals := refs(m, "global", ValueName)
	if len(globals) != 2 {
		t.Fatalf("global refs %+v", globals)
	}
	local, outer := getSymbol(t, m, globals[0]), getSymbol(t, m, globals[1])
	if local.Scope == outer.Scope || m.Scopes[local.Scope-1].Kind != BlockScope || m.Scopes[outer.Scope-1].Kind != FileScope {
		t.Fatalf("bad shadowing: local=%+v outer=%+v", local, outer)
	}
	report := refs(m, "report", ValueName)
	if len(report) < 1 || getSymbol(t, m, report[0]).Kind != Function {
		t.Fatalf("forward not paired: %+v", report)
	}
	is := refs(m, "i", ValueName)
	if len(is) != 4 || m.Scopes[getSymbol(t, m, is[2]).Scope-1].Kind != LoopScope || is[3].Status != Unresolved {
		t.Fatalf("for scope: %+v", is)
	}
	tags := refs(m, "Slot", TagName)
	if len(tags) != 1 || getSymbol(t, m, tags[0]).Kind != Tag {
		t.Fatalf("enum tag: %+v", tags)
	}
	custom := refs(m, "Custom", TagName)
	if len(custom) != 3 || custom[0].Tag != custom[2].Tag || custom[0].Status != Implicit {
		t.Fatalf("implicit tag identity: %+v", custom)
	}
	labels := refs(m, "done", LabelName)
	if len(labels) != 1 || getSymbol(t, m, labels[0]).Kind != Label {
		t.Fatalf("label: %+v", labels)
	}
	hidden := refs(m, "hidden", ValueName)
	if len(hidden) != 2 || getSymbol(t, m, hidden[0]).Location.File != 2 || hidden[1].Status != Unresolved {
		t.Fatalf("static include symbol escaped: %+v", hidden)
	}
}

func TestSemanticGuardsAndMacroProvenance(t *testing.T) {
	root := sourceFile(t, "preprocessor.sma")
	m := Analyze(root, Options{ResolveInclude: func(req IncludeRequest) (Source, bool) {
		if !req.Optional || req.Quoted || req.LocalSearch {
			t.Fatalf("request %+v", req)
		}
		if req.Path == "colors" {
			return Source{Name: "sdk/colors.inc", Bytes: []byte("#define GREEN 7\n")}, true
		}
		return Source{}, false
	}})
	checkModel(t, m)
	if len(m.Includes) != 2 || m.Includes[1].Status != IncludeUnavailable {
		t.Fatalf("includes: %+v", m.Includes)
	}
	b := refs(m, "branch_value", ValueName)
	if len(b) != 1 || b[0].Status != Conditional || len(b[0].Candidates) != 2 {
		t.Fatalf("unevaluated branches discarded or treated as active: %+v", b)
	}
	limits := refs(m, "LIMIT", ValueName)
	if len(limits) != 2 || limits[0].MacroStatus != Resolved || limits[1].MacroStatus != Unresolved ||
		raw(m, m.Macros[limits[0].MacroCandidates[0]-1].Replacement) != "20" {
		t.Fatalf("source-ordered macro provenance: %+v", limits)
	}
	cond := refs(m, "LIMIT", PreprocessorName)
	if len(cond) != 1 || cond[0].MacroStatus != Resolved {
		t.Fatalf("macro read in directive: %+v", cond)
	}
	double := refs(m, "DOUBLE", ValueName)
	if len(double) != 1 || double[0].MacroStatus != Conditional ||
		raw(m, m.Macros[double[0].MacroCandidates[0]-1].Pattern) != "DOUBLE(%1, %2)" {
		t.Fatalf("pattern provenance: %+v", double)
	}
	green := refs(m, "GREEN", ValueName)
	if len(green) != 1 || green[0].MacroStatus != Resolved {
		t.Fatalf("include macro provenance: %+v", green)
	}
	g := m.Macros[green[0].MacroCandidates[0]-1]
	if g.Location.File != 2 || raw(m, g.Replacement) != "7" {
		t.Fatalf("definition not in include: %+v", g)
	}
	unknown := refs(m, "NOT_KNOWN", ValueName)
	if len(unknown) != 1 || unknown[0].Status != Unknown || unknown[0].MacroStatus != Unknown {
		t.Fatalf("missing dependency was treated as definite: %+v", unknown)
	}
}

func TestSemanticBareIncludeUsesLocalSearch(t *testing.T) {
	m := Analyze(Source{Name: "root", Bytes: []byte("#include src/helpers.inc\n")}, Options{ResolveInclude: func(req IncludeRequest) (Source, bool) {
		if req.Path != "src/helpers.inc" || !req.LocalSearch || req.Quoted {
			t.Fatalf("request %+v", req)
		}
		return Source{Name: req.Path, Bytes: []byte("new helper;")}, true
	}})
	checkModel(t, m)
	if len(m.Files) != 2 || raw(m, m.Includes[0].Operand) != "src/helpers.inc" {
		t.Fatalf("bare include lost: %+v", m.Includes)
	}
}

func TestSemanticIncludeLimitsAndGuardShadow(t *testing.T) {
	src := Source{Name: "root", Bytes: []byte(`#include <cycle>
#include <DYNAMIC_PATH
#include <filled>
new value;
public run() {
#if MODE
    new value;
    use(value);
#else
    use(value);
#endif
    use(value);
}
`)}
	m := Analyze(src, Options{MaxIncludeBytes: 10, ResolveInclude: func(req IncludeRequest) (Source, bool) {
		if req.Path == "cycle" {
			return src, true
		}
		return Source{Name: "filled", Bytes: []byte("new more_than_budget;")}, true
	}})
	checkModel(t, m)
	if got := []IncludeStatus{m.Includes[0].Status, m.Includes[1].Status, m.Includes[2].Status}; !reflect.DeepEqual(got, []IncludeStatus{IncludeCycle, IncludeOpaque, IncludeLimited}) {
		t.Fatalf("wrong failures: %+v", m.Includes)
	}
	values := refs(m, "value", ValueName)
	if len(values) != 3 || getSymbol(t, m, values[0]).Scope == getSymbol(t, m, values[1]).Scope ||
		values[2].Status != Conditional || len(values[2].Candidates) != 2 {
		t.Fatalf("scope merge at unknown branches: %+v", values)
	}
}

func checkModel(t testing.TB, m *Model) {
	t.Helper()
	loc := func(l Location) {
		if l.File <= 0 || int(l.File) > len(m.Files) || l.Start < 0 || l.End < l.Start || l.End > len(m.Files[l.File-1].Bytes) {
			t.Fatalf("invalid location: %+v", l)
		}
	}
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil {
			t.Fatal("missing AST")
		}
		loc(n.Location)
		if n.Scope <= 0 || int(n.Scope) > len(m.Scopes) || int(n.Guard) > len(m.Guards) {
			t.Fatalf("invalid node scope/guard: %+v", n)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, f := range m.Files {
		walk(f.AST)
	}
	for _, s := range m.Symbols {
		loc(s.Location)
		if raw(m, s.Location) != s.Name {
			t.Fatalf("wrong symbol range: %+v", s)
		}
	}
	for _, r := range m.References {
		loc(r.Location)
		if raw(m, r.Location) != r.Name {
			t.Fatalf("wrong ref range: %+v", r)
		}
		for _, id := range r.Candidates {
			if m.Symbols[id-1].Name != r.Name {
				t.Fatalf("wrong candidate: %+v", r)
			}
		}
		for _, id := range r.MacroCandidates {
			if m.Macros[id-1].Name != r.Name {
				t.Fatalf("wrong macro: %+v", r)
			}
		}
	}
}

func TestSemanticUpstreamSDK(t *testing.T) {
	root := os.Getenv("AMXX_CST_SDK")
	if root == "" {
		t.Skip("set AMXX_CST_SDK to an AMXX checkout")
	}
	n := 0
	if err := filepath.WalkDir(filepath.Join(root, "plugins"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch filepath.Ext(path) {
		case ".sma", ".inc":
		default:
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		m := Analyze(Source{Name: path, Bytes: raw}, Options{})
		checkModel(t, m)
		n++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no Pawn source files in checkout")
	}
	t.Logf("%d source files analyzed; semantic locations point back to original bytes", n)
}

func FuzzSemanticLocations(f *testing.F) {
	for _, s := range []string{"", "new x = ;", "public f(x) { return x; }", "#if X\n#else\n\xff\n#endif", strings.Repeat("x+y;", 50)} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		if len(src) > 16<<10 {
			t.Skip()
		}
		checkModel(t, Analyze(Source{Name: "editor.sma", Bytes: src}, Options{Syntax: syntax.ParseOptions{}}))
	})
}

func TestFunctionArrayReturnExtentIsNotDeclarationName(t *testing.T) {
	source := Source{Name: "array-return.sma", Bytes: []byte(`const MAX_FMT_LENGTH = 16;
native [MAX_FMT_LENGTH]fmt(const input[], any:...);
new counts[MAX_FMT_LENGTH];
public run() { fmt("label"); }
`)}
	m := Analyze(source, Options{})
	checkModel(t, m)
	found := refs(m, "fmt", ValueName)
	if len(found) != 1 {
		t.Fatalf("fmt references: %+v", found)
	}
	sym := getSymbol(t, m, found[0])
	if sym.Kind != Native || raw(m, sym.Location) != "fmt" {
		t.Fatalf("unexpected declaration %+v", sym)
	}
	for _, s := range m.Symbols {
		if s.Kind == Native && s.Name == "MAX_FMT_LENGTH" {
			t.Fatalf("size constant incorrectly declared native: %+v", s)
		}
	}
	for _, name := range []string{"input", "counts"} {
		var hasDeclaration bool
		for _, s := range m.Symbols {
			hasDeclaration = hasDeclaration || s.Name == name
		}
		if !hasDeclaration {
			t.Errorf("missing ordinary post-name array declarator %s", name)
		}
	}
}
