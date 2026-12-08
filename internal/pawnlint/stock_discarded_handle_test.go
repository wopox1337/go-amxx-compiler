package pawnlint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestDiscardedHandleStatement(t *testing.T) {
	headers := map[string][]byte{
		"cellarray.inc": []byte("native Array:ArrayCreate(cellsize = 1, reserved = 32);\nnative ArrayDestroy(&Array:id);\n"),
	}
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"standalone", "ArrayCreate();", true},
		{"branch", "if (flag) ArrayCreate();", true},
		{"next line", "ArrayCreate()\n", true},
		{"assigned", "new Array:items = ArrayCreate(); ArrayDestroy(items);", false},
		{"forwarded", "consume(ArrayCreate());", false},
		{"returned", "return ArrayCreate();", false},
		{"tested", "if (ArrayCreate()) return 1;", false},
		{"wrong origin", "mine();", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "#include <cellarray>\nnative mine();\npublic run(flag) { " + tc.body + " }\n"
			tree := syntax.Parse("test.sma", []byte(src), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = DiscardedHandle, Warning
			checkDiscardedHandle(&c)
			if !tc.want && len(c.findings) == 0 {
				return
			}
			if !tc.want || len(c.findings) != 1 || src[c.findings[0].Start.Offset:c.findings[0].End.Offset] != "ArrayCreate" {
				t.Fatalf("unexpected findings %+v", c.findings)
			}
		})
	}
}

func TestStockAMXX1105490ResourceDiagnostics(t *testing.T) {
	root := os.Getenv("AMXX_UPSTREAM")
	if root == "" {
		t.Skip("set AMXX_UPSTREAM to the pinned AMX Mod X 1.10.0.5490 checkout")
	}
	sdk := &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, ReadResolved: func(name string) ([]byte, bool) {
		raw, err := os.ReadFile(filepath.Join(root, "plugins", "include", name))
		return raw, err == nil
	}}
	override := *sdk
	override.ReadResolved = func(name string) ([]byte, bool) {
		raw, ok := sdk.ReadResolved(name)
		if name == "cellarray.inc" {
			raw = append(raw, ' ')
		}
		return raw, ok
	}
	withoutProof := *sdk
	withoutProof.NoExternalSymbols = false

	src := `#include <amxmodx>
public run()
{
    ArrayCreate();
    ArrayCreate(0);
    TrieCreate();
    CreateDataPack();
    menu_create("Test", "MenuHandler");
    fopen("config.ini", "rt");
}
public MenuHandler(id, menu, item) { return 1; }
`
	engine := configured(t, `{"rules":{"amxx.discarded-handle":"warning","amxx.invalid-array-cell-size":"warning"}}`)
	tests := []struct {
		name, source string
		proof        *StockIncludes
		engine       *Engine
		want         int
	}{
		{"verified", src, sdk, engine, 6},
		{"missing SDK", src, nil, engine, 0},
		{"modified header", src, &override, engine, 0},
		{"external symbols unknown", src, &withoutProof, engine, 0},
		{"suppressed", strings.Replace(src, "    ArrayCreate();", "    // pawnlint-disable-next-line amxx.discarded-handle -- proof fixture\n    ArrayCreate();", 1), sdk, engine, 5},
		{"defaults", src, sdk, configured(t, `{}`), 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			findings, err := tc.engine.Analyze(File{Path: "test.sma", Source: []byte(tc.source), StockIncludes: tc.proof})
			if err != nil || len(findings) != tc.want {
				t.Fatalf("unexpected findings %+v (%v)", findings, err)
			}
			if tc.name == "verified" {
				names := []string{"ArrayCreate", "0", "TrieCreate", "CreateDataPack", "menu_create", "fopen"}
				for i, f := range findings {
					rule := DiscardedHandle
					if i == 1 {
						rule = InvalidArrayCellSize
					}
					if f.Rule != rule || f.Severity != Warning || src[f.Start.Offset:f.End.Offset] != names[i] {
						t.Fatalf("unexpected native finding %+v", f)
					}
				}
			}
		})
	}
}

func TestInvalidArrayCellSize(t *testing.T) {
	headers := map[string][]byte{
		"cellarray.inc": []byte("native Array:ArrayCreate(cellsize = 1, reserved = 32);\n"),
	}
	for _, tc := range []struct{ args, span string }{
		{"0", "0"}, {"-1", "-1"}, {"- 2, 0", "- 2"},
		{"", ""}, {"1", ""}, {"1, 0", ""}, {"1, -2", ""}, {"0x0", ""},
		{"flag", ""}, {"0 + 1", ""}, {"0, .reserved = 2", ""}, {".reserved = 0", ""},
		{"2147483648", ""}, {"-2147483649", ""},
	} {
		t.Run(tc.args, func(t *testing.T) {
			src := "#include <cellarray>\npublic run(flag) { return ArrayCreate(" + tc.args + "); }\n"
			tree := syntax.Parse("test.sma", []byte(src), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = InvalidArrayCellSize, Warning
			checkInvalidArrayCellSize(&c)
			if tc.span == "" && len(c.findings) == 0 {
				return
			}
			if tc.span == "" || len(c.findings) != 1 || src[c.findings[0].Start.Offset:c.findings[0].End.Offset] != tc.span {
				t.Fatalf("expected span %q, got %+v", tc.span, c.findings)
			}
		})
	}
}
