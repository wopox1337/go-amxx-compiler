package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestDeprecatedNativeBinding(t *testing.T) {
	headers := map[string][]byte{
		"stock.inc": []byte("#if defined _stock_included\n#endinput\n#endif\n#define _stock_included\n#pragma deprecated use modern()\nnative old(x);\nnative modern(x);\n"),
	}
	proofCheck := func(body string) []Finding {
		p := "#include <stock>\n" + body
		tree := syntax.Parse("test.sma", []byte(p), syntax.ParseOptions{})
		c := newContextWithResolvedModes(&tree, true)
		c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
		c.rule, c.severity = DeprecatedNative, Warning
		checkDeprecatedNative(&c)
		if c.err != nil {
			t.Fatal(c.err)
		}
		for _, f := range c.findings {
			if p[f.Start.Offset:f.End.Offset] != "old" || !strings.Contains(f.Message, "use modern()") {
				t.Fatalf("incorrect finding %+v", f)
			}
		}
		return c.findings
	}
	for _, tc := range []struct {
		name, source string
		want         int
	}{
		{"direct native call", "public f() { return old(1); }\n", 1},
		{"no call", "public f() { return old; }\n", 0},
		{"other native", "public f() { return modern(1); }\n", 0},
		{"local name", "public f() { new old = 1; return old(1); }\n", 0},
		{"name from unknown include", "#include <unknown>\npublic f() { return old(1); }\n", 0},
		{"colliding declaration", "native old(x);\npublic f() { return old(1); }\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := proofCheck(tc.source); len(got) != tc.want {
				t.Fatalf("wanted %d findings; got %+v", tc.want, got)
			}
		})
	}
}

func TestStockAMXX1105490DeprecatedNative(t *testing.T) {
	path := os.Getenv("AMXX_METADATA_SDK_GZIP")
	if path == "" {
		t.Skip("set AMXX_METADATA_SDK_GZIP to the stock Playground 1.10.0.5490 includes.json.gz")
	}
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
	stock := &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, ReadResolved: func(name string) ([]byte, bool) {
		data, ok := headers[name]
		return []byte(data), ok
	}}
	withDefines := *stock
	withDefines.NoExternalSymbols = false
	modified := *stock
	modified.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := stock.ReadResolved(name)
		if name == "core.inc" {
			data = append(data, ' ')
		}
		return data, ok
	}
	engine := configured(t, `{"rules":{"amxx.deprecated-native":"warning"}}`)
	base := "#include <amxmodx>\npublic f() {\n    new buffer[34];\n    md5(\"input\", buffer);\n}\n"
	for _, tc := range []struct {
		name, source string
		sdk          *StockIncludes
		line         int
	}{
		{"proof", base, stock, 4},
		{"no evidence", base, nil, 0},
		{"external defines", base, &withDefines, 0},
		{"modified transitive header", base, &modified, 0},
		{"custom include", strings.Replace(base, "<amxmodx>", "\"amxmodx\"", 1), stock, 0},
		{"conditional root", strings.Replace(base, "public f()", "#if 1\npublic f()", 1) + "#endif\n", stock, 0},
		{"suppressed", strings.Replace(base, "    md5", "    // pawnlint-disable-next-line amxx.deprecated-native -- compatibility fixture\n    md5", 1), stock, 0},
		{"no input include", strings.TrimPrefix(base, "#include <amxmodx>\n"), stock, 0},
		{"raw local native", strings.Replace(base, "#include <amxmodx>\n", "native md5(x, y);\n", 1), stock, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(tc.source), StockIncludes: tc.sdk})
			if err != nil {
				t.Fatal(err)
			}
			if tc.line == 0 {
				if len(got) != 0 {
					t.Fatalf("expected no finding: %+v", got)
				}
			} else if len(got) != 1 || got[0].Rule != DeprecatedNative || got[0].Start.Line != tc.line ||
				tc.source[got[0].Start.Offset:got[0].End.Offset] != "md5" ||
				!strings.Contains(got[0].Message, "hash_string") {
				t.Fatalf("expected versioned deprecated md5 finding: %+v", got)
			}
		})
	}
}
