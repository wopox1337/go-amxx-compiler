package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestEmptyStockArrayReadAnalysis(t *testing.T) {
	headers := map[string][]byte{
		"cellarray.inc": []byte("native Array:ArrayCreate(cellsize = 1, reserved = 32);\nnative ArrayClear(Array:h);\nnative ArrayGetCell(Array:h, item, block = 0, bool:asChar = false);\n"),
	}
	for _, tc := range []struct {
		name, body, want string
	}{
		{"fresh", "new Array:items = ArrayCreate(); return ArrayGetCell(items, 0);", "0"},
		{"reserved capacity", "new Array:items = ArrayCreate(1, 16); ArrayGetCell(items, 0x1);", "0x1"},
		{"after clear", "new Array:items; ArrayClear(items); ArrayGetCell(items, 2);", "2"},
		{"populated", "new Array:items = ArrayCreate(); ArrayPushCell(items, 4); ArrayGetCell(items, 0);", ""},
		{"after clear repopulated", "new Array:items; ArrayClear(items); ArrayResize(items, 3); ArrayGetCell(items, 0);", ""},
		{"other array", "new Array:a; new Array:b; ArrayClear(a); ArrayGetCell(b, 0);", ""},
		{"index call", "new Array:items = ArrayCreate(); ArrayGetCell(items, update(items));", ""},
		{"static init", "static Array:items = ArrayCreate(); ArrayGetCell(items, 0);", ""},
		{"multi-variable init", "new Array:items = ArrayCreate(), next = use(items); ArrayGetCell(items, 0);", ""},
		{"conditional clear", "new Array:items; if (flag) ArrayClear(items); ArrayGetCell(items, 0);", ""},
		{"label may skip clear", "new Array:items; ArrayClear(items); read: ArrayGetCell(items, 0);", ""},
		{"named arg", "new Array:items; ArrayClear(items); ArrayGetCell(.h = items, .item = 0);", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <cellarray>\npublic run(flag) { " + tc.body + " }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid syntax fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = EmptyArrayRead, Warning
			checkEmptyArrayRead(&c)
			assertEmptyArrayRead(t, source, c.findings, tc.want)
		})
	}
}

func assertEmptyArrayRead(t *testing.T, source string, findings []Finding, want string) {
	t.Helper()
	if want == "" && len(findings) == 0 {
		return
	}
	if want == "" || len(findings) != 1 || findings[0].Rule != EmptyArrayRead ||
		findings[0].Severity != Warning || source[findings[0].Start.Offset:findings[0].End.Offset] != want {
		t.Fatalf("want warning at %q; got %+v", want, findings)
	}
}

func TestStockAMXX1105490EmptyArrayRead(t *testing.T) {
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
	eng := configured(t, `{"rules":{"amxx.empty-array-read":"warning"}}`)
	def, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	const source = "#include <amxmodx>\npublic plugin_init() {\nnew Array:items = ArrayCreate(1, 16);\nreturn ArrayGetCell(items, 0);\n}\n"
	for _, tc := range []struct {
		engine *Engine
		source string
		sdk    *StockIncludes
		want   string
	}{
		{eng, source, stock, "0"},
		{eng, strings.Replace(source, "return ArrayGetCell", "ArrayClear(items);\nreturn ArrayGetCell", 1), stock, "0"},
		{eng, strings.Replace(source, "return ArrayGetCell", "ArrayPushCell(items, 42);\nreturn ArrayGetCell", 1), stock, ""},
		{eng, strings.Replace(source, "return ArrayGetCell", "// pawnlint-disable-next-line amxx.empty-array-read -- fixture\nreturn ArrayGetCell", 1), stock, ""},
		{eng, source, &override, ""},
		{eng, source, nil, ""},
		{def, source, stock, ""},
	} {
		got, err := tc.engine.Analyze(File{Path: "test.sma", Source: []byte(tc.source), StockIncludes: tc.sdk})
		if err != nil {
			t.Fatal(err)
		}
		assertEmptyArrayRead(t, tc.source, got, tc.want)
	}
}
