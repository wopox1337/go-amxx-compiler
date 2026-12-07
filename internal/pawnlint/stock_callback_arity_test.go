package pawnlint

import (
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestStockLiteralCallbackArity(t *testing.T) {
	headers := map[string][]byte{"amxmodx.inc": []byte("native register_clcmd(cmd[], function[]);\nnative set_task(Float:delay, function[]);\n")}
	for _, tc := range []struct {
		name, decl, call string
		want             bool
	}{
		{"too many", "public Command(id, level, cid, extra) {}", "register_clcmd(\"x\", \"Command\")", true},
		{"exact", "public Command(id, level, cid) {}", "register_clcmd(\"x\", \"Command\")", false},
		{"ignores trailing cells", "public Command(id) {}", "register_clcmd(\"x\", \"Command\")", false},
		{"unknown callback", "", "register_clcmd(\"x\", \"Command\")", false},
		{"dynamic name", "public Command(id, level, cid, extra) {}", "register_clcmd(\"x\", name)", false},
		{"valid task", "public Command(id) {}", "set_task(1.0, \"Command\")", false},
		{"forward declaration", "forward Command(id, level, cid, extra);\npublic Command(id, level, cid, extra) {}", "register_clcmd(\"x\", \"Command\")", false},
		{"private function", "Command(id, level, cid, extra) {}", "register_clcmd(\"x\", \"Command\")", false},
		{"state labels", "public Command(id, level, cid, extra)<ready> {}", "register_clcmd(\"x\", \"Command\")", false},
		{"variadic", "public Command(id, level, cid, extra, ...) {}", "register_clcmd(\"x\", \"Command\")", false},
		{"defaulted", "public Command(id, level, cid, extra = 1) {}", "register_clcmd(\"x\", \"Command\")", false},
		{"shadowed native", "register_clcmd(const cmd[], const function[]) {}\npublic Command(id, level, cid, extra) {}", "register_clcmd(\"x\", \"Command\")", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <amxmodx>\n" + tc.decl + "\npublic run() { " + tc.call + "; }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = LiteralCallbackArity, Warning
			checkLiteralCallbackArity(&c)
			assertCallbackArity(t, source, c.findings, tc.want)
		})
	}
}

func assertCallbackArity(t *testing.T, source string, got []Finding, want bool) {
	t.Helper()
	if !want {
		if len(got) != 0 {
			t.Fatalf("unexpected findings: %+v", got)
		}
		return
	}
	if len(got) != 1 || got[0].Rule != LiteralCallbackArity ||
		source[got[0].Start.Offset:got[0].End.Offset] != "extra" ||
		!strings.Contains(got[0].Message, "4 required parameters") ||
		!strings.Contains(got[0].Message, "supplies only 3") {
		t.Fatalf("expected one warning on the extra formal; got %+v", got)
	}
}

func TestStockLiteralTaskCallbackArity(t *testing.T) {
	headers := map[string][]byte{"amxmodx.inc": []byte("native set_task(Float:delay, const function[], id = 0, const any:data[] = \"\", len = 0, const flags[] = \"\", repeat = 0);\n")}
	for _, tc := range []struct {
		name, formals, args, suffix string
	}{
		{"default length", "id, extra", "", "1"},
		{"valid id", "id", "", ""},
		{"valid ignore everything", "", ", 123", ""},
		{"string data without length", "data[], id", ", 123, \"tag\"", "1"},
		{"explicit zero", "data[], id", ", 123, \"tag\", 0", "1"},
		{"explicit data exact", "data[], id", ", 123, \"tag\", 4", ""},
		{"explicit data excess", "data[], id, extra", ", 123, \"tag\", 4, \"a\", 2", "2"},
		{"flags do not affect shape", "data[], id", ", 123, \"tag\", 0, \"b\"", "1"},
		{"dynamic length", "data[], id", ", 123, \"tag\", len", ""},
		{"named length", "data[], id", ", .len = 0", ""},
		{"hex length", "data[], id", ", 123, \"tag\", 0x0", ""},
		{"negative length", "data[], id", ", 123, \"tag\", -1", ""},
		{"parenthesized length", "data[], id", ", 123, \"tag\", (0)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <amxmodx>\npublic TaskTick(" + tc.formals +
				") {}\npublic run() { set_task(1.0, \"TaskTick\"" + tc.args + "); }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = LiteralCallbackArity, Warning
			checkLiteralCallbackArity(&c)
			assertTaskCallbackArity(t, source, c.findings, tc.suffix)
		})
	}
}

func assertTaskCallbackArity(t *testing.T, source string, got []Finding, expected string) {
	t.Helper()
	if expected == "" {
		if len(got) != 0 {
			t.Fatalf("unexpected findings: %+v", got)
		}
		return
	}
	formal := "extra"
	if expected == "1" && strings.Contains(source, "TaskTick(data[], id)") {
		formal = "id"
	}
	if len(got) != 1 || got[0].Rule != LiteralCallbackArity ||
		source[got[0].Start.Offset:got[0].End.Offset] != formal ||
		!strings.HasSuffix(got[0].Message, "set_task supplies only "+expected) {
		t.Fatalf("expected a warning on the extra formal for %s supplied args; got %+v", expected, got)
	}
}

func TestStockCallbackArityReportsFirstExtraFormalOnce(t *testing.T) {
	headers := map[string][]byte{"amxmodx.inc": []byte("native register_clcmd(cmd[], function[]);\n")}
	const source = `#include <amxmodx>
public Handler(id, level, cid,
    const Float:extra[2],
    another) {}
public run() {
    register_clcmd("one", "Handler");
    register_clcmd("two", "Handler");
}
`
	tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
	if len(tree.Diagnostics) != 0 {
		t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
	}
	c := newContextWithResolvedModes(&tree, true)
	c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
	c.rule, c.severity = LiteralCallbackArity, Warning
	checkLiteralCallbackArity(&c)
	got := c.findings
	if len(got) != 1 || got[0].Start.Line != 3 ||
		source[got[0].Start.Offset:got[0].End.Offset] != "const Float:extra[2]" ||
		!strings.Contains(got[0].Message, "5 required parameters") {
		t.Fatalf("expected one warning on the first extra formal; got %+v", got)
	}
}
