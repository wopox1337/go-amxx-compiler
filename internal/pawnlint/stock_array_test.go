package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestArrayAfterDestroyAnalysis(t *testing.T) {
	headers := map[string][]byte{
		"cellarray.inc": []byte("native ArrayDestroy(&Array:which);\nnative ArraySize(Array:which);\n"),
	}
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"adjacent calls", "new Array:items; ArrayDestroy(items); ArraySize(items);", true},
		{"return use", "new Array:items; ArrayDestroy(items); return ArraySize(items);", true},
		{"comment between", "new Array:items; ArrayDestroy(items); /* released */ ArraySize(items);", true},
		{"reinitialized", "new Array:items; ArrayDestroy(items); items = create(); ArraySize(items);", false},
		{"unknown callee in between", "new Array:items; ArrayDestroy(items); use(items); ArraySize(items);", false},
		{"conditional destroy", "new Array:items; if (flag) ArrayDestroy(items); ArraySize(items);", false},
		{"different locals", "new Array:items, Array:other; ArrayDestroy(items); ArraySize(other);", false},
		{"label can bypass", "new Array:items; ArrayDestroy(items); again: ArraySize(items);", false},
		{"new scope", "new Array:items; ArrayDestroy(items); { new Array:items; ArraySize(items); }", false},
		{"composite expression", "new Array:items; ArrayDestroy(items); return ArraySize(items) + 1;", false},
		{"comma expression", "new Array:items; ArrayDestroy(items), use(items); ArraySize(items);", false},
		{"array element", "new Array:items[2]; ArrayDestroy(items[0]); ArraySize(items[0]);", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <cellarray>\npublic run(flag) { " + tc.body + " }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = ArrayAfterDestroy, Warning
			checkArrayAfterDestroy(&c)
			assertArrayAfterDestroy(t, source, c.findings, tc.want)
		})
	}
}

func assertArrayAfterDestroy(t *testing.T, source string, findings []Finding, want bool) {
	t.Helper()
	if !want && len(findings) == 0 {
		return
	}
	if !want || len(findings) != 1 || findings[0].Rule != ArrayAfterDestroy || findings[0].Severity != Warning ||
		source[findings[0].Start.Offset:findings[0].End.Offset] != "items" ||
		!strings.Contains(findings[0].Message, "immediately after ArrayDestroy") {
		t.Fatalf("want finding=%t at items; got %+v", want, findings)
	}
}

func TestStockAMXX1105490ArrayAfterDestroy(t *testing.T) {
	path := os.Getenv("AMXX_METADATA_SDK_GZIP")
	if path == "" {
		t.Skip("set AMXX_METADATA_SDK_GZIP to the pinned stock Playground includes.json.gz")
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
	override := *stock
	override.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := stock.ReadResolved(name)
		if name == "cellarray.inc" {
			data = append(data, ' ')
		}
		return data, ok
	}
	t.Run("Trie and DataPack with exact stock SDK", func(t *testing.T) {
		for _, tc := range []struct {
			id   RuleID
			body string
		}{
			{TrieAfterDestroy, "new Trie:handle = TrieCreate(); TrieDestroy(handle); return TrieGetSize(handle);"},
			{DataPackAfterDestroy, "new DataPack:handle = CreateDataPack(); DestroyDataPack(handle); GetPackPosition(handle);"},
		} {
			t.Run(string(tc.id), func(t *testing.T) {
				src := "#include <amxmodx>\npublic plugin_init() { " + tc.body + " }\n"
				eng := configured(t, `{"rules":{"amxx.trie-after-destroy":"warning","amxx.datapack-after-destroy":"warning"}}`)
				got, err := eng.Analyze(File{Path: "test.sma", Source: []byte(src), StockIncludes: stock})
				if err != nil || len(got) != 1 || got[0].Rule != tc.id || src[got[0].Start.Offset:got[0].End.Offset] != "handle" {
					t.Fatalf("unexpected findings %+v (%v)", got, err)
				}
			})
		}
	})
	engine := configured(t, `{"rules":{"amxx.array-after-destroy":"warning"}}`)
	const base = "#include <amxmodx>\npublic plugin_init() {\nnew Array:items = ArrayCreate();\nArrayDestroy(items);\nreturn ArraySize(items);\n}\n"
	defaults, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	withoutOptIn, err := defaults.Analyze(File{Path: "test.sma", Source: []byte(base), StockIncludes: stock})
	if err != nil || len(withoutOptIn) != 0 {
		t.Fatalf("rule must be off by default, got %v (%v)", withoutOptIn, err)
	}
	for _, tc := range []struct {
		source string
		sdk    *StockIncludes
		want   bool
	}{
		{base, stock, true},
		{base, nil, false},
		{base, &override, false},
		{strings.Replace(base, "return ArraySize", "// pawnlint-disable-next-line amxx.array-after-destroy -- fixture\nreturn ArraySize", 1), stock, false},
	} {
		got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(tc.source), StockIncludes: tc.sdk})
		if err != nil {
			t.Fatal(err)
		}
		assertArrayAfterDestroy(t, tc.source, got, tc.want)
	}
}
