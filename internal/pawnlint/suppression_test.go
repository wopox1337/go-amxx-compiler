package pawnlint

import (
	"slices"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestFileSuppressionIsScopedAndComposes(t *testing.T) {
	probe := Rule{
		ID: "style.probe", Default: Info, Check: func(c *Context) {
			for _, item := range c.Tree.Lexed.Items {
				if item.Kind == syntax.LineComment && string(c.Tree.Lexed.Bytes(item.Span)) == "// Probe" {
					c.Emit(item.Span, "probe")
				}
			}
		},
	}
	engine := configured(t, enabled, probe)
	inputs := []File{
		{Path: "a.sma", Source: []byte("\ufeff/* Copyright */\r\n\t// pawnlint-disable-file style.todo-comment -- imported source\r\n// pawnlint-disable-next-line style.probe -- known local issue\r\n// Probe\r\n// TODO: suppressed\r\n// Probe\r\n")},
		{Path: "b.inc", Source: []byte("// TODO: not suppressed by a.sma\n// Probe\n")},
		{Path: "c.sma", Source: []byte("// pawnlint-disable-file style.todo-comment -- imported source\n// pawnlint-disable-file style.probe -- tracked separately\n// TODO: suppressed\n// Probe\n")},
	}
	got, err := engine.Analyze(inputs...)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Path != "a.sma" || got[0].Start.Line != 6 || got[0].Rule != "style.probe" ||
		got[1].Path != "b.inc" || got[1].Rule != TODOComment || got[2].Path != "b.inc" || got[2].Rule != "style.probe" {
		t.Fatalf("unexpected findings: %+v", got)
	}
}

func TestInvalidFileSuppressionDoesNotMute(t *testing.T) {
	const prefix = "// pawnlint-disable-file "
	for _, test := range []struct {
		name, before string
		want         []RuleID
	}{
		{"unknown ID atomically rejects directive", prefix + "style.todo-comment, style.unknown -- typo\n", []RuleID{SuppressionDiagnostic, TODOComment}},
		{"duplicate ID", prefix + "style.todo-comment, style.todo-comment -- typo\n", []RuleID{SuppressionDiagnostic, TODOComment}},
		{"missing reason", prefix + "style.todo-comment -- \n", []RuleID{SuppressionDiagnostic, TODOComment}},
		{"wildcard", prefix + "* -- not supported\n", []RuleID{SuppressionDiagnostic, TODOComment}},
		{"after code", "new x;\n" + prefix + "style.todo-comment -- too late\n", []RuleID{SuppressionDiagnostic, TODOComment}},
		{"after directive", "#pragma semicolon 1\n" + prefix + "style.todo-comment -- too late\n", []RuleID{SuppressionDiagnostic, TODOComment}},
		{"inside conditional", "#if UNKNOWN\n" + prefix + "style.todo-comment -- only in this branch\n#endif\n", []RuleID{TODOComment}},
		{"inside macro", "#define SKIP 1 " + prefix + "style.todo-comment -- belongs to directive\n", []RuleID{TODOComment}},
		{"inside block comment", "/*\n" + prefix + "style.todo-comment -- sample\n*/\n", []RuleID{TODOComment}},
		{"inside string", "new text[] = \"" + prefix + "style.todo-comment -- example\";\n", []RuleID{TODOComment}},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := configured(t, enabled)
			results, err := e.Analyze(File{Path: "test.sma", Source: []byte(test.before + "// TODO: visible\n")})
			var got []RuleID
			for _, f := range results {
				got = append(got, f.Rule)
			}
			if err != nil || !slices.Equal(got, test.want) {
				t.Fatalf("got %v, %v; want %v (%+v)", got, err, test.want, results)
			}
		})
	}
}

func TestFileSuppressionOnResolvedStockContext(t *testing.T) {
	const code = `#include <amxmodx>
public Handler(id, level, cid, extra) {}
public run() { register_clcmd("one", "Handler"); }
`
	headers := map[string][]byte{"amxmodx.inc": []byte("native register_clcmd(cmd[], function[]);\n")}
	for _, muted := range []bool{false, true} {
		src := code
		if muted {
			src = "// pawnlint-disable-file amxx.literal-callback-arity -- imported declaration\n" + src
		}
		tree := syntax.Parse("test.sma", []byte(src), syntax.ParseOptions{})
		c := newContextWithResolvedModes(&tree, true)
		c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
		c.rule, c.severity = LiteralCallbackArity, Warning
		var diagnostics []Finding
		c.readSuppressions(map[RuleID]bool{LiteralCallbackArity: true}, &diagnostics)
		checkLiteralCallbackArity(&c)
		if len(diagnostics) != 0 || (len(c.findings) == 0) != muted {
			t.Fatalf("muted %v: got findings %+v, diagnostics %+v", muted, c.findings, diagnostics)
		}
	}
}
