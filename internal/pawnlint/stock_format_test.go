package pawnlint

import (
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestCountFormatOperands(t *testing.T) {
	for _, tc := range []struct {
		format string
		want   int // -1 when refusing to model the literal.
	}{
		{"", 0}, {"progress: 100%%", 0}, {"%08x %-12s %.2f %%", 3},
		{"%%%d", 1}, {"%c %b %i %u %X %n %N", 7}, {"%.f", 1},
		{"%L %d", -1}, {"%l", -1}, {"%q %d", -1}, {"%a", -1},
		{"%0-8d", -1}, {"%*d", -1}, {"%+d", -1}, {"%", -1}, {"%0000000d", -1},
		{"%d ^0", -1}, {"%d \\0", -1}, {"%d \x00", -1},
	} {
		got, known := countFormatOperands(tc.format)
		if known != (tc.want >= 0) || known && got != tc.want {
			t.Errorf("%q: got %d/%t; want %d", tc.format, got, known, tc.want)
		}
	}
}

func TestLiteralFormatBinding(t *testing.T) {
	headers := map[string][]byte{
		"layer.inc":  []byte("#include <string>\n"),
		"string.inc": []byte("const MAX_FMT_LENGTH = 16;\nnative [MAX_FMT_LENGTH]fmt(const text[], any:...);\nnative format(buffer[], length, const text[], any:...);\nnative formatex(buffer[], length, const text[], any:...);\nnative vformat(buffer[], length, const text[], pos);\n"),
	}
	for _, tc := range []struct {
		name, source, want string
	}{
		{"format", `format(buf, 31, "%d");`, `"%d"`},
		{"formatex", `formatex(buf, 31, "%d %s", 1);`, `"%d %s"`},
		{"fmt", `fmt("%f");`, `"%f"`},
		{"fmt nested", `consume(fmt("%d %d", choose(1,2)));`, `"%d %d"`},
		{"positive positional", `format(buf, 31, "%d %% %s", 2, "text");`, ""},
		{"extra operands", `fmt("report", 1, 2);`, ""},
		{"named operands", `format(.buffer = buf, .length = 31, .text = "%d");`, ""},
		{"default placeholder", `format(buf, _, "%d");`, ""},
		{"forwarded vector", `vformat(buf, 31, "%d %d", 2);`, ""},
		{"unknown specifier following lookup", `fmt("%L %q");`, ""},
		{"unknown specifier", `fmt("%z %s");`, ""},
		{"dynamic builtin", `fmt(buf);`, ""},
		{"concatenated literal", `fmt("%d" + "%d");`, `"%d" + "%d"`},
		{"shadowed shape", `new fmt; fmt("%d");`, ""},
		{"name without call", `new ignored = fmt;`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <layer>\npublic run() { new buf[32]; " + tc.source + " }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = LiteralFormat, Warning
			checkLiteralFormat(&c)
			assertLiteralFormat(t, source, c.findings, tc.want)
		})
	}
}

func assertLiteralFormat(t *testing.T, source string, got []Finding, want string) {
	t.Helper()
	if want == "" {
		if len(got) != 0 {
			t.Fatalf("unexpected findings %+v", got)
		}
		return
	}
	if len(got) != 1 || got[0].Rule != LiteralFormat || got[0].Severity != Warning ||
		source[got[0].Start.Offset:got[0].End.Offset] != want ||
		!strings.Contains(got[0].Message, "variadic argument") {
		t.Fatalf("want finding for %s; got %+v", want, got)
	}
}

func TestStockAMXX1105490LiteralFormat(t *testing.T) {
	stock := pinnedFormatIncludes(t)
	override := *stock
	override.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := stock.ReadResolved(name)
		if name == "string.inc" {
			data = append(data, ' ')
		}
		return data, ok
	}
	modifiedCharsmax := *stock
	modifiedCharsmax.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := stock.ReadResolved(name)
		if name == "string_const.inc" {
			data = append(data, ' ')
		}
		return data, ok
	}
	engine := configured(t, `{"rules":{"amxx.literal-format":"warning"}}`)
	for _, tc := range []struct {
		name, body, want string
		sdk              *StockIncludes
	}{
		{"format", `format(buf, 31, "%d");`, `"%d"`, stock},
		{"stock charsmax capacity", `format(buf, charsmax(buf), "%d");`, `"%d"`, stock},
		{"unverified charsmax header", `format(buf, charsmax(buf), "%d");`, "", &modifiedCharsmax},
		{"complex macro operand", `format(buf, charsmax(unknown()), "%d");`, "", stock},
		{"similar spelling not a macro", `server_print("%d"); new charsmax_value;`, `"%d"`, stock},
		{"formatex", `formatex(buf, 31, "%d %s", 1);`, `"%d %s"`, stock},
		{"fmt", `fmt("%f");`, `"%f"`, stock},
		{"fmt supplied", `fmt("%f", 1.0);`, "", stock},
		{"grouped format", `server_print((("%d")));`, `"%d"`, stock},
		{"joined specifier", `server_print("Score %" + "d");`, `"Score %" + "d"`, stock},
		{"grouped joined specifier", `server_print(("Score %" + "d"));`, `"Score %" + "d"`, stock},
		{"joined escaped percent", `server_print("100%" + "%");`, "", stock},
		{"joined with matching operand", `server_print("Score %" + "d", 7);`, "", stock},
		{"joined with unknown specifier", `server_print("Score %" + "q");`, "", stock},
		{"joined without SDK proof", `server_print("Score %" + "d");`, "", nil},
		{"joined with packed segment", `server_print("Score %" + !"d");`, "", stock},
		{"joined with escape", `server_print("Score ^n%" + "d");`, "", stock},
		{"joined across source lines", "server_print(\"Score %\" +\n \"d\");", "", stock},
		{"not a join of literals", `server_print("%d" + buf);`, "", stock},
		{"joined raw single argument", `set_fail_state("Score %" + "d");`, "", stock},
		{"format with escaped whitespace", `server_print("Team^t%1d^r^nScore: %d", 7);`, `"Team^t%1d^r^nScore: %d"`, stock},
		{"escaped whitespace and all operands", `server_print("Team^t%1d^r^nScore: %d", 7, 9);`, "", stock},
		{"escaped whitespace and literal percent", `server_print("100%%^n");`, "", stock},
		{"escaped whitespace does not join a specifier", `server_print("%^nd");`, "", stock},
		{"escaped whitespace does not join two percent signs", `server_print("%^t%d");`, "", stock},
		{"colored prefix shortage", `client_print_color(0, 0, "^1[^3Shop^1] ^4%d ^2%s", 7);`, `"^1[^3Shop^1] ^4%d ^2%s"`, stock},
		{"colored prefix with all operands", `client_print_color(0, 0, "^1[^3Shop^1] ^4%d ^2%s", 7, "items");`, "", stock},
		{"terminated color before digit", `client_print_color(0, 0, "^4;9: %d");`, `"^4;9: %d"`, stock},
		{"multi-digit decimal stays unmodeled", `client_print_color(0, 0, "^10;%d");`, "", stock},
		{"hex decimal stays unmodeled", `client_print_color(0, 0, "^x4;%d");`, "", stock},
		{"color does not join two percent signs", `client_print_color(0, 0, "%^4%d");`, "", stock},
		{"color does not join a specifier", `client_print_color(0, 0, "%^4d");`, "", stock},
		{"colored escaped percent", `client_print_color(0, 0, "^4 100%%");`, "", stock},
		{"color join stays unmodeled", `client_print_color(0, 0, "^4%" + "d");`, "", stock},
		{"no color inference without SDK proof", `client_print_color(0, 0, "^4%d");`, "", nil},
		{"numeric escape may terminate the format", `server_print("Score ^0;%d^n");`, "", stock},
		{"other escapes stay unmodeled", `server_print("Score ^^%d^n");`, "", stock},
		{"no escaped whitespace inference without SDK proof", `server_print("Score %d^n");`, "", nil},
		{"raw fail state with escaped whitespace", `set_fail_state("Score %d^n");`, "", stock},
		{"stock zero pad before left adjust", `server_print("%0-8d / %d", 7);`, `"%0-8d / %d"`, stock},
		{"stock zero pad before left adjust supplied", `server_print("%0-8d / %d", 7, 9);`, "", stock},
		{"alternate flag order without width", `server_print("%0-d");`, "", stock},
		{"alternate flag order excessive width", `server_print("%0-1234567d");`, "", stock},
		{"alternate flag order unknown conversion", `server_print("%0-8q / %d");`, "", stock},
		{"alternate flag order without stock evidence", `server_print("%0-8d");`, "", nil},
		{"reported server print", `server_print("%s");`, `"%s"`, stock},
		{"next line skips server print", "// pawnlint-disable-next-line amxx.literal-format -- test\n" + `server_print("%s");`, "", stock},
		{"server print with operand", `server_print("%s", "hello");`, "", stock},
		{"server print percent", `server_print("100%%");`, "", stock},
		{"console print position", `console_print(0, "%s");`, `"%s"`, stock},
		{"client print position", `client_print(0, print_chat, "%d");`, `"%d"`, stock},
		{"colored print position", `client_print_color(0, 0, "%s", "hello");`, "", stock},
		{"log amx", `log_amx("%s %d", "hello");`, `"%s %d"`, stock},
		{"log message", `log_message("%f");`, `"%f"`, stock},
		{"HUD", `show_hudmessage(0, "%s");`, `"%s"`, stock},
		{"director HUD", `show_dhudmessage(0, "%d");`, `"%d"`, stock},
		{"sync HUD", `ShowSyncHudMsg(0, 0, "%s");`, `"%s"`, stock},
		{"engine print", `engclient_print(0, print_chat, "%d");`, `"%d"`, stock},
		{"console command", `console_cmd(0, "echo %s");`, `"echo %s"`, stock},
		{"client command", `client_cmd(0, "echo %s");`, `"echo %s"`, stock},
		{"client command with operand", `client_cmd(0, "echo %s", "hello");`, "", stock},
		{"server command", `server_cmd("echo %s");`, `"echo %s"`, stock},
		{"engine log", `elog_message("%s");`, `"%s"`, stock},
		{"file log position", `log_to_file("log-%s", "%d");`, `"%d"`, stock},
		{"AMXX log error position", `log_error(0, "%s");`, `"%s"`, stock},
		{"abort message", `abort(0, "%s");`, `"%s"`, stock},
		{"abort defaults", `abort(0);`, "", stock},
		{"precache event path", `precache_event(1, "events/%s.sc");`, `"events/%s.sc"`, stock},
		{"fprintf format", `fprintf(0, "%s");`, `"%s"`, stock},
		{"filesize path", `filesize("addons/%s");`, `"addons/%s"`, stock},
		{"fail state takes raw string without varargs", `set_fail_state("raw %s");`, "", stock},
		{"fail state shortage when formatting", `set_fail_state("Score %d of %d", 7);`, `"Score %d of %d"`, stock},
		{"fail state with all operands", `set_fail_state("Score %d of %d", 7, 9);`, "", stock},
		{"fail state escaped percent when formatting", `set_fail_state("Progress %d%%", 50);`, "", stock},
		{"fail state unverified SDK", `set_fail_state("Score %d of %d", 7);`, "", nil},
		{"fail state local reference shadows stock", `new set_fail_state; set_fail_state("Score %d of %d", 7);`, "", stock},
		{"engine command does not format", `engclient_cmd(0, "echo %s");`, "", stock},
		{"ordinary string", `new s[] = "%s";`, "", stock},
		{"unknown callee", `custom_print("%s");`, "", stock},
		{"no server print proof", `server_print("%s");`, "", nil},
		{"unverified string header", `fmt("%f");`, "", &override},
		{"no SDK proof", `fmt("%f");`, "", nil},
		{"rule suppression", "// pawnlint-disable-next-line amxx.literal-format -- test\n" + `fmt("%f");`, "", stock},
		{"forwarded vector", `vformat(buf, 31, "%d %d", 2);`, "", stock},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <amxmodx>\npublic plugin_init() {\nnew buf[32];\n" + tc.body + "\n}\n"
			got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: tc.sdk})
			if err != nil {
				t.Fatal(err)
			}
			assertLiteralFormat(t, source, got, tc.want)
		})
	}

	t.Run("custom ctrlchar leaves escaped formats unmodeled", func(t *testing.T) {
		source := "#include <amxmodx>\n#pragma ctrlchar 92\npublic plugin_init() { server_print(\"Score %d^n\"); }\n"
		got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: stock})
		if err != nil {
			t.Fatal(err)
		}
		assertLiteralFormat(t, source, got, "")
	})
	t.Run("translation argument lower bound", func(t *testing.T) {
		const wrapper = "stock make_text(out[], cap, const msg[], any:...) { return vformat(out, cap, msg, 4); }\n"
		eng := configured(t, `{"rules":{"amxx.literal-format":"warning","amxx.literal-format-type":"warning"}}`)
		for _, tc := range []struct {
			name, body, literal, detail string
			sdk                         *StockIncludes
		}{
			{"explicit", `server_print("%L", 0);`, `"%L"`, "at least 2 variadic arguments; only 1 supplied", stock},
			{"implicit", `server_print("%l");`, `"%l"`, "at least 1 variadic argument; only 0 supplied", stock},
			{"mixed and repeated", `server_print("%d %L %% %l %L", 7, 0, "KEY");`, `"%d %L %% %l %L"`, "at least 6 variadic arguments; only 3 supplied", stock},
			{"joined", `server_print("Score %" + "L");`, `"Score %" + "L"`, "at least 2 variadic arguments; only 0 supplied", stock},
			{"formatter wrapper", `make_text(buf, 31, "%L", 0);`, `"%L"`, "at least 2 variadic arguments; only 1 supplied", stock},
			{"dictionary may consume more", `server_print("%L %d", 0, "KEY", "extra", 7);`, "", "", stock},
			{"dynamic shift abstains on types", `server_print("%L %d", 0, "KEY", "maybe used by the dictionary");`, "", "", stock},
			{"exact minimum", `server_print("%L %l", 0, "KEY", "NAME");`, "", "", stock},
			{"unknown before", `server_print("%q %l");`, "", "", stock},
			{"unknown after", `server_print("%l %q");`, "", "", stock},
			{"escaped percent", `server_print("%%L %%l");`, "", "", stock},
			{"raw fail state", `set_fail_state("%L");`, "", "", stock},
			{"formatted fail state", `set_fail_state("%L", 0);`, `"%L"`, "at least 2 variadic arguments; only 1 supplied", stock},
			{"custom beside SDK", `audit_log("%L");`, "", "", stock},
			{"unmodeled value macro", `server_print("%L", LANG_SERVER);`, "", "", stock},
			{"unknown SDK", `server_print("%l");`, "", "", nil},
			{"modified header", `fmt("%l");`, "", "", &override},
		} {
			t.Run(tc.name, func(t *testing.T) {
				const custom = "// pawnlint-format 1 2\nnative audit_log(const text[], any:...);\n"
				source := "#include <amxmodx>\n" + custom + wrapper + "public plugin_init() { new buf[32]; " + tc.body + " }\n"
				got, err := eng.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: tc.sdk})
				if err != nil {
					t.Fatal(err)
				}
				assertLiteralFormat(t, source, got, tc.literal)
				if tc.detail != "" && !strings.Contains(got[0].Message, tc.detail) {
					t.Fatalf("want %q, got %q", tc.detail, got[0].Message)
				}
			})
		}
	})

	t.Run("annotated local native beside stock SDK calls", func(t *testing.T) {
		source := "#include <amxmodx>\n// pawnlint-format 2 4\nnative audit_log(id, const text[], flags, any:...);\npublic plugin_init() { audit_log(0, \"%d\", 0); server_print(\"ok\"); }\n"
		got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: stock})
		if err != nil {
			t.Fatal(err)
		}
		assertLiteralFormat(t, source, got, `"%d"`)
		got, err = engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: &override})
		if err != nil {
			t.Fatal(err)
		}
		assertLiteralFormat(t, source, got, "")
	})

	t.Run("source-proven stock format forwarding", func(t *testing.T) {
		const adapter = "stock make_text(out[], cap, const msg[], any:...) { return vformat(out, cap, msg, 4); }\n"
		check := func(body, caller string, sdk *StockIncludes, want string) {
			t.Helper()
			source := "#include <amxmodx>\n" + body + "public plugin_init() { new b[64]; " + caller + " }\n"
			got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: sdk})
			if err != nil {
				t.Fatal(err)
			}
			assertLiteralFormat(t, source, got, want)
		}
		check(adapter, `make_text(b, 63, "%d");`, stock, `"%d"`)
		check(adapter, `make_text(b, 63, "%d", 7);`, stock, "")
		check(adapter, `make_text(b, 63, "100%%");`, stock, "")
		check(adapter, `make_text(b, 63, "%d");`, &override, "")
		check(adapter, `make_text(b, 63, "%d");`, nil, "")
		check(strings.Replace(adapter, "msg, 4", "msg, 3", 1), `make_text(b, 63, "%d");`, stock, "")
		check(strings.Replace(adapter, "msg, 4", "\"fixed\", 4", 1), `make_text(b, 63, "%d");`, stock, "")
		check(strings.Replace(adapter, "return vformat", "if (cap) return vformat", 1), `make_text(b, 63, "%d");`, stock, "")
		check(strings.Replace(adapter, "return vformat", "new vformat; return vformat", 1), `make_text(b, 63, "%d");`, stock, "")
		check(adapter, `make_text(.out=b, .cap=63, .msg="%d");`, stock, "")
	})

	t.Run("buffered stock logger format forwarding", func(t *testing.T) {
		const logger = `stock audit(const msg[], any:...) {
			new buffer[128];
			vformat(buffer, sizeof(buffer) - 1, msg, 2);
			server_print("%s", buffer);
		}
		`
		for _, tc := range []struct {
			name, definition, call, want string
			sdk                          *StockIncludes
		}{
			{"missing", logger, `audit("Score: %d");`, `"Score: %d"`, stock},
			{"provided", logger, `audit("Score: %d", 7);`, "", stock},
			{"literal percent", logger, `audit("100%% ready");`, "", stock},
			{"stock macro", strings.Replace(logger, "sizeof(buffer) - 1", "charsmax(buffer)", 1), `audit("%d");`, `"%d"`, stock},
			{"static and return", strings.NewReplacer("new buffer", "static buffer", "server_print", "return log_amx").Replace(logger), `audit("%d");`, `"%d"`, stock},
			{"bad index", strings.Replace(logger, "msg, 2", "msg, 1", 1), `audit("%d");`, "", stock},
			{"conditional", strings.Replace(logger, "vformat(", "if (msg[0]) vformat(", 1), `audit("%d");`, "", stock},
			{"format mutation", strings.Replace(logger, "vformat(", "msg[0] = 0; vformat(", 1), `audit("%d");`, "", stock},
			{"shadowed logger", strings.Replace(logger, "server_print(", "new server_print; server_print(", 1), `audit("%d");`, "", stock},
			{"different format", strings.Replace(logger, "msg, 2", `"fixed", 2`, 1), `audit("%d");`, "", stock},
			{"unverified SDK", logger, `audit("%d");`, "", &override},
		} {
			t.Run(tc.name, func(t *testing.T) {
				source := "#include <amxmodx>\n" + tc.definition + "public plugin_init() { " + tc.call + " }\n"
				findings, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: tc.sdk})
				if err != nil {
					t.Fatal(err)
				}
				assertLiteralFormat(t, source, findings, tc.want)
			})
		}
	})

	t.Run("mixed project and pinned stock", func(t *testing.T) {
		sdk := *stock
		sdk.NoLocalShadows = true
		checkMixedProjectFormatContracts(t, &sdk, &override)
	})

}

// Exercise the forwarding matcher in the ordinary test matrix; the pinned
// SDK integration test separately proves macro and stock-header identity.
func TestBufferedStockFormatBinding(t *testing.T) {
	headers := map[string][]byte{
		"amxmodx.inc": []byte("#include <string>\nnative server_print(const fmt[], any:...);\n"),
		"string.inc":  []byte("native vformat(buffer[], length, const fmt[], vararg);\n"),
	}
	const wrapper = `stock audit(const pattern[], any:...) {
		new buf[128];
		vformat(buf, sizeof(buf) - 1, pattern, 2);
		server_print("%s", buf);
	}`
	for _, tc := range []struct{ name, definition, call, want string }{
		{"missing argument", wrapper, `audit("%d");`, `"%d"`},
		{"implicit terminators", "#pragma semicolon 0\n" + strings.ReplaceAll(wrapper, ";", ""), `audit("%d");`, `"%d"`},
		{"implicit terminators with argument", "#pragma semicolon 0\n" + strings.ReplaceAll(wrapper, ";", ""), `audit("%d", 7);`, ""},
		{"strict needs semicolons", "#pragma semicolon 1\n" + strings.ReplaceAll(wrapper, ";", ""), `audit("%d");`, ""},
		{"same line is not a terminator", strings.Replace(wrapper, ";\n\t\tvformat", " vformat", 1), `audit("%d");`, ""},
		{"with argument", wrapper, `audit("%d", 7);`, ""},
		{"wrong ABI index", strings.Replace(wrapper, "pattern, 2", "pattern, 3", 1), `audit("%d");`, ""},
		{"not the stock logger", strings.Replace(wrapper, "server_print", "another_logger", 1), `audit("%d");`, ""},
		{"conditional vformat", strings.Replace(wrapper, "vformat(", "if (pattern[0]) vformat(", 1), `audit("%d");`, ""},
		{"different buffer", strings.Replace(wrapper, `"%s", buf`, `"%s", pattern`, 1), `audit("%d");`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <amxmodx>\n" + tc.definition + "\npublic run() { " + tc.call + " }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = LiteralFormat, Warning
			checkLiteralFormat(&c)
			assertLiteralFormat(t, source, c.findings, tc.want)
		})
	}
}
