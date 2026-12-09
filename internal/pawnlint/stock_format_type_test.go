package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestLiteralFormatTypeBinding(t *testing.T) {
	headers := map[string][]byte{
		"string.inc": []byte("const MAX_FMT_LENGTH = 16;\nnative [MAX_FMT_LENGTH]fmt(const text[], any:...);\nnative format(buffer[], length, const text[], any:...);\nnative formatex(buffer[], length, const text[], any:...);\n"),
	}
	for _, tc := range []struct {
		name, body, want, reason string
	}{
		{"string to integer", `fmt("%d", "text");`, `"text"`, "operand 1 for %d"},
		{"integer to string", `format(buf, 31, "%s", 42);`, "42", "operand 1 for %s"},
		{"rational to integer", `formatex(buf, 31, "%i", 1.5);`, "1.5", "operand 1 for %i"},
		{"literal percent", `fmt("%% %d %8s", 7, 42);`, "42", "operand 2 for %s"},
		{"valid literals", `fmt("%s %d %.2f", "text", 7, 1.5);`, "", ""},
		{"integer with float placeholder not inferred", `fmt("%f", 0);`, "", ""},
		{"macro or cast not inferred", `fmt("%d", _:view); fmt("%s", SOME_CONSTANT);`, "", ""},
		{"unknown specifier", `fmt("%L %s", 0, "LABEL", 42);`, "", ""},
		{"computed format", `fmt(buf, 42);`, "", ""},
		{"missing values are separate rule", `fmt("%s");`, "", ""},
		{"local binding shadows stock", `new fmt; fmt("%s", 42);`, "", ""},
		{"declared scalar to string", `new total = 3; fmt("%s", total);`, "total", "a declared scalar"},
		{"declared array to integer", `new values[2]; format(buf, 31, "%d", values);`, "values", "a declared array"},
		{"declared Float scalar to string", `formatex(buf, 31, "%s", view);`, "view", "a declared scalar"},
		{"valid variable shapes", `new value, values[2]; fmt("%s %d %f", values, value, view);`, "", ""},
		{"outer array does not shadow a scalar", `new values[2]; { new values = 4; fmt("%s", values); }`, "values", "a declared scalar"},
		{"array element not inferred", `new values[2]; fmt("%s", values[1]);`, "", ""},
		{"unknown identifier not inferred", `fmt("%s", external_value);`, "", ""},
		{"local macros keep shapes unproven", "\n#define LOCAL_TEST 2\nnew count; fmt(\"%s\", count);", "", ""},
		{"conditional use keeps shape unproven", "\nnew count;\n#if MAYBE\nfmt(\"%s\", count);\n#endif\n", "", ""},
		{"unicode before operand", `new count; fmt("Привет %s", count);`, "count", "a declared scalar"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "#include <string>\npublic run() { new buf[32], Float:view; " + tc.body + " }\n"
			tree := syntax.Parse("test.sma", []byte(src), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = LiteralFormatType, Warning
			checkLiteralFormat(&c)
			assertLiteralType(t, src, c.findings, tc.want, tc.reason)
		})
	}
}

func assertLiteralType(t *testing.T, source string, got []Finding, want, reason string) {
	t.Helper()
	if want == "" && len(got) == 0 {
		return
	}
	if want == "" || len(got) != 1 || got[0].Rule != LiteralFormatType || got[0].Severity != Warning ||
		source[got[0].Start.Offset:got[0].End.Offset] != want ||
		!strings.Contains(strings.ToLower(got[0].Message), reason) {
		t.Fatalf("want warning at %q (%q); got %+v", want, reason, got)
	}
}

func pinnedFormatIncludes(t *testing.T) *StockIncludes {
	t.Helper()
	var read func(string) ([]byte, bool)
	if path := os.Getenv("AMXX_METADATA_SDK_GZIP"); path != "" {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		var headers map[string]string
		if err := json.NewDecoder(z).Decode(&headers); err != nil {
			t.Fatal(err)
		}
		read = func(name string) ([]byte, bool) {
			data, ok := headers[name]
			return []byte(data), ok
		}
	} else if root := os.Getenv("AMXX_UPSTREAM"); root != "" {
		read = func(name string) ([]byte, bool) {
			data, err := os.ReadFile(filepath.Join(root, "plugins", "include", name))
			return data, err == nil
		}
	} else {
		t.Skip("requires the pinned AMX Mod X checkout or Playground includes.json.gz")
	}
	return &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, ReadResolved: read}
}

func TestStockAMXX1105490LiteralFormatTypes(t *testing.T) {
	stock := pinnedFormatIncludes(t)
	override := *stock
	override.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := stock.ReadResolved(name)
		if name == "string.inc" {
			data = append(data, ' ')
		}
		return data, ok
	}
	eng := configured(t, `{"rules":{"amxx.literal-format-type":"warning"}}`)
	def, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, signature, body, want, reason string
		sdk                                 *StockIncludes
	}{
		{"scalar", "count", `server_print("%s", count);`, "count", "a declared scalar", stock},
		{"grouped scalar", "count", `server_print("%s", ((count)));`, "count", "a declared scalar", stock},
		{"const scalar", "const count", `server_print("%s", count);`, "count", "a declared scalar", stock},
		{"array", "const names[]", `server_print("%d", names);`, "names", "a declared array", stock},
		{"sized array", "const names[8]", `server_print("%d", names);`, "names", "a declared array", stock},
		{"Float with default", "Float:ratio = 0.0", `server_print("%i", ratio);`, "ratio", "a declared float scalar", stock},
		{"valid shapes", "count, const name[], Float:ratio", `server_print("%d %s %f", count, name, ratio);`, "", "", stock},
		{"ambiguous formals", "&count, const &other, {Float,_}:alternatives", `server_print("%s %s %s", count, other, alternatives);`, "", "", stock},
		{"shadowed", "count", `{ new count[2]; server_print("%s", count); }`, "", "", stock},
		{"array element", "const name[]", `server_print("%s", name[0]);`, "", "", stock},
		{"unverified SDK", "count", `server_print("%s", count);`, "", "", &override},
	} {
		t.Run("parameter "+tc.name, func(t *testing.T) {
			source := "#include <amxmodx>\nstock demo(" + tc.signature + ") {\n" + tc.body + "\n}\n"
			got, err := eng.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: tc.sdk})
			if err != nil {
				t.Fatal(err)
			}
			assertLiteralType(t, source, got, tc.want, tc.reason)
		})
	}
	t.Run("verified forwarder", func(t *testing.T) {
		const source = `#include <amxmodx>
stock make_text(out[], cap, const pattern[], any:...)
{
    return vformat(out, cap, pattern, 4);
}
public plugin_init()
{
    new buf[32];
    make_text(buf, charsmax(buf), "%f", 7);
}
`
		got, err := eng.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: stock})
		if err != nil {
			t.Fatal(err)
		}
		assertLiteralType(t, source, got, "7", "a decimal integer literal")
	})
	for _, tc := range []struct {
		engine             *Engine
		body, want, reason string
		sdk                *StockIncludes
	}{
		{eng, `server_print(fmt("score: %d", "text"));`, `"text"`, "operand 1 for %d", stock},
		{eng, `server_print("Name:^t%s^n", 42);`, "42", "operand 1 for %s", stock},
		{eng, `server_print("Name:^t%s^n", "player");`, "", "", stock},
		{eng, `server_print(("Score %" + "d"), "oops");`, `"oops"`, "operand 1 for %d", stock},
		{eng, `server_print("%d", "text");`, `"text"`, "operand 1 for %d", stock},
		{eng, `set_fail_state("Score: %d", "oops");`, `"oops"`, "operand 1 for %d", stock},
		{eng, `set_fail_state("Literal %d");`, "", "", stock},
		{eng, `client_print(0, print_chat, "%s", "hello");`, "", "", stock},
		{eng, `format(buf, 31, "name: %s", 42);`, "42", "operand 1 for %s", stock},
		{eng, `formatex(buf, 31, "%i", 1.5);`, "1.5", "operand 1 for %i", stock},
		{eng, `new total = 3; fmt("%s", total);`, "total", "a declared scalar", stock},
		{eng, `new values[2]; format(buf, 31, "%d", values);`, "values", "a declared array", stock},
		{eng, `new Float:view; formatex(buf, 31, "%s", view);`, "view", "a declared scalar", stock},
		{eng, `new Float:view = 1.5; fmt("%d", view);`, "view", "a declared float scalar", stock},
		{eng, `new Float:view = 1.5; format(buf, 31, "%u", view);`, "view", "a declared float scalar", stock},
		{eng, `new Float:view = 1.5; fmt("%f %x", view, view);`, "", "", stock},
		{eng, `new Float:view = 1.5; fmt("%d", _:view);`, "", "", stock},
		{eng, `new value; fmt("%f", value);`, "", "", stock},
		{eng, `server_print("%.2f", (42));`, "42", "a decimal integer literal", stock},
		{eng, `fmt("%f", 8388607);`, "8388607", "a decimal integer literal", stock},
		{eng, `fmt("%f", 8388608);`, "", "", stock},
		{eng, `fmt("%f", 0);`, "", "", stock},
		{eng, `fmt("%f", 42.0);`, "", "", stock},
		{eng, `fmt("%f", 0x3f800000);`, "", "", stock},
		{eng, `fmt("%f", 0x2a);`, "", "", stock},
		{eng, `fmt("%f", Float:42);`, "", "", stock},
		{eng, `fmt("%f", 1 + 2);`, "", "", stock},
		{eng, `fmt("%f", 42);`, "", "", &override},
		{def, `fmt("%f", 42);`, "", "", stock},
		{eng, `server_print("%d", ("players"));`, `"players"`, "a string literal", stock},
		{eng, `server_print("%s", ((42)));`, "42", "a scalar literal", stock},
		{eng, `server_print("%d", (1.5));`, "1.5", "a rational literal", stock},
		{eng, `new values[2]; server_print("%d", ((values)));`, "values", "a declared array", stock},
		{eng, `new Float:ratio = 1.5; server_print("%d", (ratio));`, "ratio", "a declared float scalar", stock},
		{eng, `server_print("%d %s %.2f", ((3)), ("players"), (1.5));`, "", "", stock},
		{eng, `new values[2]; server_print("%s", ((values[1])));`, "", "", stock},
		{eng, `new Float:ratio = 1.5; server_print("%d", (_:ratio));`, "", "", stock},
		{eng, `new count = 3; server_print("%s", (count + 1));`, "", "", stock},
		{eng, `server_print("%d", ("players"));`, "", "", &override},
		{eng, `new Float:view[2]; fmt("%d", view);`, "view", "a declared array", stock},
		{eng, `new Float:view; fmt("%d", view);`, "", "", &override},
		{def, `new Float:view; fmt("%d", view);`, "", "", stock},
		{eng, `new value, values[2]; fmt("%s %d", values, value);`, "", "", stock},
		{eng, `new total = 3; fmt("%s", total);`, "", "", &override},
		{def, `new total = 3; fmt("%s", total);`, "", "", stock},

		{eng, `fmt("%d", "text");`, "", "", &override},
		{eng, `fmt("%d", "text");`, "", "", nil},
		{def, `fmt("%d", "text");`, "", "", stock},
	} {
		source := "#include <amxmodx>\npublic plugin_init() {\nnew buf[32];\n" + tc.body + "\n}\n"
		got, err := tc.engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: tc.sdk})
		if err != nil {
			t.Fatal(err)
		}
		assertLiteralType(t, source, got, tc.want, tc.reason)
	}
}
