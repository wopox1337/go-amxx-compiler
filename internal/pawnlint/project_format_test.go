package pawnlint

import (
	"strings"
	"testing"
)

func TestProjectNativeFormatContract(t *testing.T) {
	const header = "// pawnlint-format 2 4\nnative notify(id, const text[], flags, any:...);\n"
	const direct = "#include \"api/notify.inc\"\n"
	const bad = "public plugin_init() { notify(0, \"%d\", 0); }\n"
	f := func(path, source string) File { return File{Path: path, Source: []byte(source)} }
	engine, err := New(Config{Rules: map[RuleID]Severity{LiteralFormat: Warning}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, source, want string
		deps               []File
	}{
		{"direct quoted include", direct + bad, `"%d"`, []File{f("api/notify.inc", header)}},
		{"nested quoted include", "#include \"api/public.inc\"\n" + bad, `"%d"`, []File{f("api/public.inc", "#include \"notify.inc\"\n"), f("api/notify.inc", header)}},
		{"nested include ambiguity", "#include \"api/public.inc\"\n" + bad, "", []File{f("api/public.inc", "#include \"notify.inc\"\n"), f("api/notify.inc", header), f("notify.inc", "native notify(const text[], any:...);\n")}},
		{"oversized competing working-directory header", "#include \"api/public.inc\"\n" + bad, "", []File{f("api/public.inc", "#include \"notify.inc\"\n"), f("api/notify.inc", header), f("notify.inc", strings.Repeat(" ", 64<<10+1))}},
		{"case-variant working-directory header", "#include \"api/public.inc\"\n" + bad, "", []File{f("api/public.inc", "#include \"notify.inc\"\n"), f("api/notify.inc", header), f("NOTIFY.INC", "native notify(const text[], any:...);\n")}},
		{"case-variant sibling header", direct + bad, "", []File{f("api/notify.inc", header), f("API/NOTIFY.INC", "native notify(const text[], any:...);\n")}},
		{"different case is not exact resolution", direct + bad, "", []File{f("api/NOTIFY.INC", header)}},
		{"known compiler pragma in preamble", direct + "#pragma semicolon 1\n" + bad, `"%d"`, []File{f("api/notify.inc", header)}},
		{"one operand supplied", direct + "public plugin_init() { notify(0, \"%d\", 0, 7); }\n", "", []File{f("api/notify.inc", header)}},
		{"unrelated snapshot", bad, "", []File{f("api/notify.inc", header)}},
		{"does not match by basename", direct + bad, "", []File{f("other/notify.inc", header)}},
		{"does not guess angle search", "#include <api/notify.inc>\n" + bad, "", []File{f("api/notify.inc", header)}},
		{"unknown dependency", direct + "#include \"missing.inc\"\n" + bad, "", []File{f("api/notify.inc", header)}},
		{"conditional scope", "#if UNKNOWN\n" + direct + "#endif\n" + bad, "", []File{f("api/notify.inc", header)}},
		{"root macro", "#define notify(%0,%1,%2) %1\n" + direct + bad, "", []File{f("api/notify.inc", header)}},
		{"dependency changes mode", direct + bad, "", []File{f("api/notify.inc", "#pragma ctrlchar 92\n"+header)}},
		{"duplicate include", direct + direct + bad, "", []File{f("api/notify.inc", header)}},
		{"include cycle", direct + bad, "", []File{f("api/notify.inc", "#include \"notify.inc\"\n"+header)}},
		{"two candidates", direct + "#include \"other.inc\"\n" + bad, "", []File{f("api/notify.inc", header), f("other.inc", header)}},
		{"late include", "native another();\n" + direct + bad, "", []File{f("api/notify.inc", header)}},
		{"suppression", direct + "// pawnlint-disable-next-line amxx.literal-format -- test\n" + bad, "", []File{f("api/notify.inc", header)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := append([]File{f("plugin.sma", tc.source)}, tc.deps...)
			got, err := engine.Analyze(input...)
			if err != nil {
				t.Fatal(err)
			}
			assertLiteralFormat(t, tc.source, got, tc.want)
			if tc.want != "" && got[0].Path != "plugin.sma" {
				t.Fatalf("finding reported against the header: %+v", got)
			}
		})
	}
}

func TestProjectFormatTypeDoesNotEnableStockRules(t *testing.T) {
	engine, err := New(Config{Rules: map[RuleID]Severity{
		LiteralFormatType: Warning, MissingLiteralCallback: Warning,
	}})
	if err != nil {
		t.Fatal(err)
	}
	source := "#include \"notify.inc\"\npublic plugin_init() { notify(\"%d\", \"no\"); set_task(1.0, \"NotDefined\"); }\n"
	header := "// pawnlint-format 1 2\nnative notify(const text[], any:...);\nnative set_task(Float:delay, const callback[]);\n"
	findings, err := engine.Analyze(
		File{Path: "plugin.sma", Source: []byte(source)},
		File{Path: "notify.inc", Source: []byte(header)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Rule != LiteralFormatType ||
		source[findings[0].Start.Offset:findings[0].End.Offset] != `"no"` {
		t.Fatalf("want only custom format operand diagnostic, got %+v", findings)
	}
}
