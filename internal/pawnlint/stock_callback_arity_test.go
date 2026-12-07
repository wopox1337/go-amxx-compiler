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
		{"another native", "public Command(id, level, cid, extra) {}", "set_task(1.0, \"Command\")", false},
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
		source[got[0].Start.Offset:got[0].End.Offset] != "\"Command\"" ||
		!strings.Contains(got[0].Message, "4 required parameters") ||
		!strings.Contains(got[0].Message, "supplies only 3") {
		t.Fatalf("expected one warning on callback literal; got %+v", got)
	}
}
