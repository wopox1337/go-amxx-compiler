package pawnlint

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func configured(t *testing.T, data string, extra ...Rule) *Engine {
	t.Helper()
	c, err := DecodeConfig(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := New(c, extra...)
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

const enabled = `{"rules":{"style.todo-comment":"info"}}`

func TestFindingPositionsAndOrdering(t *testing.T) {
	engine := configured(t, enabled, Rule{
		ID: "style.probe", Default: Info, Check: func(c *Context) {
			// Emit out of order and duplicate one finding.
			c.Emit(syntax.Span{Start: 21, End: 22}, "later")
			c.Emit(syntax.Span{Start: 0, End: 1}, "earlier")
			c.Emit(syntax.Span{Start: 21, End: 22}, "later")
		},
	})
	files := []File{
		{Path: "z.sma", Source: []byte("// Привет\r\n\t// TODO: update\r\n")},
		{Path: "a.sma", Source: []byte("// Привет\r\n\t// TODO: update\r\n")},
	}
	got, err := engine.Analyze(files...)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 6 {
		t.Fatalf("findings: %+v", got)
	}
	want := Finding{"a.sma", TODOComment, Info, Position{21, 2, 5}, Position{26, 2, 10}, "TODO comment"}
	// At the shared start, the narrower span is ordered before the TODO.
	if got[2] != want || got[0].Start.Offset != 0 || got[3].Path != "z.sma" {
		t.Fatalf("findings: %+v; want %+v followed by z.sma", got, want)
	}
	slices.Reverse(files)
	if other, err := engine.Analyze(files...); err != nil || !reflect.DeepEqual(got, other) {
		t.Fatalf("ordering depends on caller: %v %v", other, err)
	}
}

func TestOverridesAndConfigSnapshot(t *testing.T) {
	c, err := DecodeConfig(strings.NewReader(`{
	  "rules":{"style.todo-comment":"info"},
	  "overrides":[
	    {"files":"examples/**/*.sma","rules":{"style.todo-comment":"warning"}},
	    {"files":"examples/generated/**","rules":{"style.todo-comment":"off"}},
	    {"files":"examples/generated/keep.sma","rules":{"style.todo-comment":"error"}}
	  ]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	engine, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	c.Rules[TODOComment] = Off
	c.Overrides[0].Rules[TODOComment] = Off
	var files []File
	for _, path := range []string{"examples/direct.sma", "examples/ui/menu.sma", "examples/generated/skip.sma", "examples/generated/keep.sma", "src/main.sma", "examples/ui/menu.inc"} {
		files = append(files, File{Path: path, Source: []byte("// TODO: test")})
	}
	got, err := engine.Analyze(files...)
	if err != nil {
		t.Fatal(err)
	}
	gotLevels := map[string]Severity{}
	for _, f := range got {
		gotLevels[f.Path] = f.Severity
	}
	want := map[string]Severity{
		"examples/direct.sma": Warning, "examples/ui/menu.sma": Warning,
		"examples/generated/keep.sma": Error, "src/main.sma": Info, "examples/ui/menu.inc": Info,
	}
	if !reflect.DeepEqual(gotLevels, want) {
		t.Fatalf("got %v want %v", gotLevels, want)
	}
	empty := configured(t, "{}")
	if got, err := empty.Analyze(files...); err != nil || len(got) != 0 {
		t.Fatalf("default configuration: %v %v", got, err)
	}
}

func TestSuppressionAndUncertainSource(t *testing.T) {
	engine := configured(t, enabled)
	source := `// pawnlint-disable-next-line style.todo-comment -- existing backlog
// TODO: hidden
// TODO: visible
// pawnlint-disable-next-line style.unknown -- typo
// TODO: still visible
// pawnlint-disable-next-line style.todo-comment
// TODO: missing reason above
// pawnlint-disable-next-line style.todo-comment, style.unknown -- atomic
// TODO: not partially suppressed
// pawnlint-disable-next-line style.todo-comment -- no skip across a blank line

// TODO: remains visible
#if ENABLED
// pawnlint-disable-next-line style.unknown -- do not validate inactive text
// TODO: branch unknown
#else
// TODO: also unknown
#endif
// TODO: after conditional
#include <other>
// TODO: uncertain escape settings
#pragma ctrlchar
// TODO: definite again
public broken() {
    // TODO: recovery
    new v = ;
}
public valid() { return 7; } // TODO: after recovery
#endinput
// TODO: unreachable file suffix
`
	got, err := engine.Analyze(File{Path: "src/main.sma", Source: []byte(source)})
	if err != nil {
		t.Fatal(err)
	}
	want := []int{3, 4, 5, 6, 7, 8, 9, 12, 19, 23, 28}
	var lines []int
	for _, f := range got {
		lines = append(lines, f.Start.Line)
		if f.Start.Line == 4 || f.Start.Line == 6 || f.Start.Line == 8 {
			if f.Rule != SuppressionDiagnostic || f.Severity != Warning {
				t.Fatalf("not a typed suppression warning: %+v", f)
			}
		} else if f.Rule != TODOComment {
			t.Fatalf("unexpected finding: %+v", f)
		}
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("finding lines %v want %v; %+v", lines, want, got)
	}
}

func TestBadConfigurations(t *testing.T) {
	for _, raw := range []string{
		`null`, `{}` + `{}`, `{"bad":1}`, `{"rules":null}`, `{"rules":{"style.todo-comment":false}}`,
		`{"rules":{"style.todo-comment":"off","style.todo-comment":"info"}}`,
		`{"overrides":[{"files":"x","files":"y","rules":{}}]}`,
		`{"overrides":[{"files":"x","rule":{}}]}`,
		`{"overrides":[{"files":"x","rules":{}},]}`,
	} {
		if _, err := DecodeConfig(strings.NewReader(raw)); err == nil {
			t.Errorf("accepted JSON %s", raw)
		}
	}
	for _, cfg := range []Config{
		{Rules: map[RuleID]Severity{"style.unknown": Off}},
		{Rules: map[RuleID]Severity{TODOComment: "err"}},
		{Rules: map[RuleID]Severity{SuppressionDiagnostic: Off}},
		{Overrides: []Override{{"**", nil}}},
	} {
		if _, err := New(cfg); err == nil {
			t.Errorf("accepted config %+v", cfg)
		}
	}
	for _, glob := range []string{"../src/*.sma", "/src/*.sma", "src//*.sma", "src/**.sma", "[", `src\*.sma`} {
		if _, err := New(Config{Overrides: []Override{{glob, map[RuleID]Severity{TODOComment: Info}}}}); err == nil {
			t.Errorf("accepted glob %q", glob)
		}
	}
	for _, rule := range []Rule{
		{TODOComment, Info, checkTODO}, {"style.INVALID", Info, checkTODO},
		{"pawnlint.extra", Info, checkTODO}, {"style.nocheck", Info, nil},
	} {
		if _, err := New(Config{}, rule); err == nil {
			t.Errorf("accepted rule %+v", rule)
		}
	}
}

func TestBadInputsAndRuleFindings(t *testing.T) {
	engine := configured(t, "{}", Rule{"test.bad", Error, func(c *Context) {
		c.Emit(syntax.Span{Start: -1, End: 1}, "invalid")
	}})
	for _, paths := range [][]File{
		{{Path: "../x.sma"}}, {{Path: "/x.sma"}}, {{Path: "x.sma"}, {Path: "x.sma"}},
		{{Path: "x.sma", Source: []byte("// comment")}},
	} {
		if _, err := engine.Analyze(paths...); err == nil {
			t.Errorf("accepted %+v", paths)
		}
	}
}

func TestRuleUsesCSTAndCannotReportUncertainSpan(t *testing.T) {
	engine := configured(t, "{}", Rule{"test.function", Warning, func(c *Context) {
		var visit func(*syntax.Node)
		visit = func(n *syntax.Node) {
			if n.Kind == syntax.FunctionNode {
				c.Emit(n.Span, "function definition")
			}
			for _, child := range n.Children {
				visit(child)
			}
		}
		visit(c.Tree.Root)
	}})
	src := []byte(`public before() { return 1; }
#if FLAG
public hidden() { return 2; }
#endif
public after() { return 3; }
`)
	findings, err := engine.Analyze(File{Path: "test.sma", Source: src})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 || findings[0].Start.Line != 1 || findings[1].Start.Line != 5 {
		t.Fatalf("findings in definite raw functions: %+v", findings)
	}
}
