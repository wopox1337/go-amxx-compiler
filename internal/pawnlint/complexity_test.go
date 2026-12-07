package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func complexityEngine(t *testing.T, opts ComplexityOptions) *Engine {
	t.Helper()
	engine, err := New(Config{Rules: map[RuleID]Severity{CyclomaticComplexity: Warning}, Complexity: opts})
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

func TestCyclomaticComplexity(t *testing.T) {
	const text = `#pragma semicolon 1
public complex(a, b, c)
{
    if (a && b || c) {
        while (a) {
            do {
                for (new i; i < c; i++) {
                    a = b ? i : c;
                }
            } while (b);
        }
    } else if (c) {
        switch (a) {
            case 1, 2, 5..10: return b;
            case 3: return c;
            case 4: {
                switch (b) {
                    case 1: return a;
                    case 2: return c;
                    default: return 0;
                }
            }
            default: return a;
        }
    }
    return 0;
}
plain(a) return a;
native alias(a) = alias_impl;
forward declaration(a);
`
	tree := syntax.Parse("plugin.sma", []byte(text), syntax.ParseOptions{})
	if len(tree.Diagnostics) > 0 {
		t.Fatalf("invalid fixture: %v", tree.Diagnostics)
	}
	for _, tc := range []struct {
		variant ComplexityVariant
		score   int
	}{{ComplexityClassic, 14}, {ComplexityModified, 11}} {
		for _, maxScore := range []int{tc.score - 1, tc.score} {
			e := complexityEngine(t, ComplexityOptions{Max: &maxScore, Variant: tc.variant})
			got, err := e.Analyze(File{Path: "plugin.sma", Source: []byte(text)})
			if err != nil {
				t.Fatal(err)
			}
			if maxScore == tc.score {
				if len(got) != 0 {
					t.Fatalf("%s score equal to max %d: unexpected %v", tc.variant, maxScore, got)
				}
				continue
			}
			want := fmt.Sprintf(`Function "complex" has cyclomatic complexity %d (maximum %d)`, tc.score, maxScore)
			if len(got) != 1 || got[0].Rule != CyclomaticComplexity || got[0].Message != want || got[0].Severity != Warning ||
				got[0].Start.Line != 2 || text[got[0].Start.Offset:got[0].End.Offset] != "complex" {
				t.Fatalf("%s threshold %d: got %+v; want %q at identifier", tc.variant, maxScore, got, want)
			}
		}
	}
}

func TestCyclomaticComplexityOnlyDefiniteBodies(t *testing.T) {
	const text = `#pragma semicolon 1
#define EXAMPLE(%1) if (%1) return 1
#if defined FEATURE
public hidden(a) { if (a) return 1; return 0; }
#endif
public partial(a) {
#if defined FEATURE
    if (a) return 1;
#endif
    return 0;
}
public f(a) {
    // if while && ||
    new x[] = "if a && b || c";
    /* if while && || */
    EXAMPLE(a);
    return x[0];
}
native alias(a) = alias_impl;
forward declaration(a);
// pawnlint-disable-next-line flow.cyclomatic-complexity -- reviewed
public suppressed(a) { if (a) return 1; return 0; }
public broken(a) { if (a) return ; missing(; }
`
	clean := syntax.Parse("plugin.sma", []byte(text), syntax.ParseOptions{})
	if len(clean.Diagnostics) == 0 {
		t.Fatal("broken fixture did not exercise syntax recovery")
	}
	e := complexityEngine(t, ComplexityOptions{Max: new(0)})
	got, err := e.Analyze(File{Path: "plugin.sma", Source: []byte(text)})
	if err != nil || len(got) != 1 || got[0].Message != `Function "f" has cyclomatic complexity 1 (maximum 0)` {
		t.Fatalf("got %+v (%v)", got, err)
	}
	unknown := File{Path: "test.sma", Source: []byte("#include <unknown>\npublic f(a) { if (a) return 1; return 0; }\n")}
	if got, err := e.Analyze(unknown); err != nil || len(got) != 0 {
		t.Fatalf("unresolved include must abstain: %v/%v", got, err)
	}
}

func TestCyclomaticComplexityDefaultsAndConfiguration(t *testing.T) {
	source := []byte("public run(x) {\n" + strings.Repeat(" if (x) x--;\n", 20) + "return x;\n}\n")
	e, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	src := File{Path: "plugin.sma", Source: source}
	if got, err := e.Analyze(src); err != nil || len(got) != 0 {
		t.Fatalf("off by default: %v/%v", got, err)
	}
	e = complexityEngine(t, ComplexityOptions{})
	got, err := e.Analyze(src)
	if err != nil || len(got) != 1 || !strings.Contains(got[0].Message, "21 (maximum 20)") {
		t.Fatalf("enabled default: %v/%v", got, err)
	}
	const good = `{"rules":{"flow.cyclomatic-complexity":"warning"},"complexity":{"max":0,"variant":"modified"}}`
	valid, err := DecodeConfig(strings.NewReader(good))
	if err != nil || valid.Complexity.Max == nil || *valid.Complexity.Max != 0 || valid.Complexity.Variant != ComplexityModified {
		t.Fatalf("decoded valid config %+v (%v)", valid, err)
	}
	for _, invalid := range []string{
		`{"complexity":null}`, `{"complexity":20}`, `{"complexity":[]}`,
		`{"complexity":{"max":null}}`, `{"complexity":{"max":"20"}}`, `{"complexity":{"max":-1}}`,
		`{"complexity":{"max":1.5}}`, `{"complexity":{"max":99999999999999999999999}}`,
		`{"complexity":{"max":5,"max":6}}`, `{"complexity":{"maximum":5}}`,
		`{"complexity":{"variant":false}}`, `{"complexity":{"variant":""}}`,
		`{"complexity":{"variant":"not-a-variant"}}`,
	} {
		if _, err := DecodeConfig(strings.NewReader(invalid)); err == nil {
			t.Errorf("accepted %s", invalid)
		}
	}
	if _, err := New(Config{Complexity: ComplexityOptions{Max: new(-1)}}); err == nil {
		t.Error("accepted programmatic negative threshold")
	}
	if _, err := New(Config{Complexity: ComplexityOptions{Variant: "other"}}); err == nil {
		t.Error("accepted programmatic invalid variant")
	}
	// The engine owns a detached copy even when an embedder passed a pointer.
	maximum := 20
	e = complexityEngine(t, ComplexityOptions{Max: &maximum})
	maximum++
	if got, err := e.Analyze(src); err != nil || len(got) != 1 {
		t.Errorf("mutating caller's max changed engine behavior: %v/%v", got, err)
	}
}

func TestStockAMXX1105490CyclomaticComplexity(t *testing.T) {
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
	e := complexityEngine(t, ComplexityOptions{Max: new(1)})
	fx := File{Path: "plugin.sma", Source: []byte("#include <amxmodx>\npublic plugin_init() { if (get_playersnum()) server_print(\"hello\"); }\n")}
	if got, err := e.Analyze(fx); err != nil || len(got) != 0 {
		t.Fatalf("unverified include: %+v (%v)", got, err)
	}
	fx.StockIncludes = &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, ReadResolved: func(name string) ([]byte, bool) {
		data, ok := headers[name]
		return []byte(data), ok
	}}
	if got, err := e.Analyze(fx); err != nil || len(got) != 1 || !strings.Contains(got[0].Message, "2 (maximum 1)") {
		t.Fatalf("verified include: %+v (%v)", got, err)
	}
}
