package pawnlint

import "testing"

func TestCustomLiteralFormatContract(t *testing.T) {
	const annotation = "// pawnlint-format 2 4\n"
	const declaration = "native custom_print(id, const text[], flags, any:...);\n"
	const bad = `custom_print(0, "%d", 0);`
	for _, tc := range []struct {
		name, prefix, body, want string
	}{
		{"missing operand after fixed flags", annotation + declaration, bad, `"%d"`},
		{"operand present", annotation + declaration, `custom_print(0, "%d", 0, 7);`, ""},
		{"ordinary native not inferred", declaration, bad, ""},
		{"escaped percent", annotation + declaration, `custom_print(0, "100%%", 0);`, ""},
		{"not a dynamic format", annotation + declaration, `new s[2]; custom_print(0, s, 0);`, ""},
		{"ambiguous macro", "#define custom_print(%0,%1,%2) %1\n" + annotation + declaration, bad, ""},
		{"extra fixed parameter", "// pawnlint-format 2 3\n" + declaration, bad, ""},
		{"disconnected comment", annotation + "\n" + declaration, bad, ""},
		{"scalar format unsupported", annotation + "native custom_print(id, text, flags, any:...);\n", bad, ""},
		{"unknown specifier", annotation + declaration, `custom_print(0, "%z", 0);`, ""},
		{"guarded declaration", "#if UNKNOWN\n" + annotation + declaration + "#endif\n", bad, ""},
		{"in-line directive not standalone", "native other(); " + annotation + declaration, bad, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + "public run() { " + tc.body + " }\n"
			engine, err := New(Config{Rules: map[RuleID]Severity{LiteralFormat: Warning}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source)})
			if err != nil {
				t.Fatal(err)
			}
			assertLiteralFormat(t, source, got, tc.want)
		})
	}
}
