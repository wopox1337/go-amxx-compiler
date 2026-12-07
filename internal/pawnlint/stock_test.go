package pawnlint

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Synthetic fixtures deliberately model angle-only stock resolution.
func analyzeStockBindings(tree *syntax.Tree, opts syntax.ParseOptions, headers map[string][]byte) *pawn.Analysis {
	return analyzeVerifiedBindings(tree, opts, headers, false)
}

func TestVerifiedStockClosureProof(t *testing.T) {
	headers := map[string]string{
		"amxmodx.inc": "#if defined _amxmodx_included\n#endinput\n#endif\n#define _amxmodx_included\n#include <core>\n",
		"core.inc":    "#if FEATURE\n#define MAYBE(v) 2\n#else\n#define xF x1\n#endif\n",
	}
	hashes := map[string][]string{}
	for name, text := range headers {
		sum := sha256.Sum256([]byte(text))
		hashes[name] = []string{hex.EncodeToString(sum[:])}
	}
	for _, tc := range []struct {
		name, source string
		replace      bool
		want         bool
	}{
		{"safe", "#include <amxmodx>\npublic run() { return 1; }", false, true},
		{"quoted", "#include \"amxmodx.inc\"\npublic run() { return 1; }", false, false},
		{"do not join split paths", "#include <amx modx>\npublic run() { return 1; }", false, false},
		{"edited transitive header", "#include <amxmodx>\npublic run() { return 1; }", true, false},
		{"conditionally defined macro", "#include <amxmodx>\npublic run() { return MAYBE(1); }", false, false},
		{"numeric suffix macro", "#include <amxmodx>\npublic run() { return 0xF; }", false, false},
		{"late include", "public f() { return 1; }\n#include <amxmodx>\n", false, false},
		{"raw preprocessor branch", "#include <amxmodx>\n#if 1\npublic run() { return 1; }\n#endif", false, false},
		{"unknown custom root include", "#include <custom>\npublic run() { return 1; }", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := syntax.Parse("root.sma", []byte(tc.source), syntax.ParseOptions{})
			got := proveStockFlow(&tree, func(name string) ([]byte, bool) {
				text, ok := headers[name]
				if tc.replace && name == "core.inc" {
					text += "// modified\n"
				}
				return []byte(text), ok
			}, hashes, false)
			if got != tc.want {
				t.Fatalf("proof=%v want %v", got, tc.want)
			}
		})
	}
}

func TestStockAMXX1105490Flow(t *testing.T) {
	dir := os.Getenv("AMXX_STOCK_INCLUDE_DIR")
	if dir == "" {
		t.Skip("set AMXX_STOCK_INCLUDE_DIR to the pinned SDK include directory")
	}
	engine := configured(t, string(languageFixture(t, "config.json")))
	base := "#include <amxmodx>\n" + string(languageFixture(t, "positive.sma"))
	origin := &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, ReadResolved: func(name string) ([]byte, bool) {
		data, err := os.ReadFile(filepath.Join(dir, name))
		return data, err == nil
	}}
	changed := *origin
	changed.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := origin.ReadResolved(name)
		if name == "core.inc" {
			data = append(data, []byte("\n// custom shadow\n")...)
		}
		return data, ok
	}
	withPrefix := *origin
	withPrefix.NoImplicitPrefix = false

	for _, tc := range []struct {
		name, source string
		sdk          *StockIncludes
		want         bool
	}{
		{"resolved stock", base, origin, true},
		{"no resolver", base, nil, false},
		{"changed transitive SDK content", base, &changed, false},
		{"implicit prefix not excluded", base, &withPrefix, false},
		{"custom include path", strings.Replace(base, "#include <amxmodx>", "#include \"amxmodx.inc\"", 1), origin, false},
		{"macro use", strings.Replace(base, "return 2;", "return PLUGIN_CONTINUE;", 1), origin, false},
		{"changed source", strings.Replace(base, "exit 3;", "return 3;", 1), origin, false},
		{"implicit semicolon", strings.Replace(base, "return 2;", "return 2", 1), origin, false},
		{"suppressed", strings.Replace(base, "    return 4;", "    // pawnlint-disable-next-line flow.unreachable-after-branch -- intentional fixture\n    return 4;", 1), origin, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.Analyze(File{Path: "fixture.sma", Source: []byte(tc.source), StockIncludes: tc.sdk})
			if err != nil {
				t.Fatal(err)
			}
			if tc.want {
				if len(got) != 1 || got[0].Rule != UnreachableAfterBranch || got[0].Start.Line != 13 ||
					tc.source[got[0].Start.Offset:got[0].End.Offset] != "return" {
					t.Fatalf("want only the proven stock flow finding: %+v", got)
				}
			} else if len(got) != 0 {
				t.Fatalf("unsupported environment or source produced a finding: %+v", got)
			}
		})
	}
	if ref := os.Getenv("AMXX_REFERENCE"); ref != "" {
		ref, err := filepath.Abs(ref)
		if err != nil {
			t.Fatal(err)
		}
		run := t.TempDir()
		if err := os.WriteFile(filepath.Join(run, "fixture.sma"), []byte(base), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), ref, "fixture.sma", "-d0", "-E", "-oresult", "-i"+dir)
		cmd.Dir = run
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("stock compiler should accept it without warnings: %v\n%s", err, out)
		}
		if data, err := os.ReadFile(filepath.Join(run, "result.amxx")); err != nil || len(data) == 0 {
			t.Fatalf("stock compiler did not emit plugin: %v", err)
		}
	}
}

func TestStockProofPlaygroundVersionHeader(t *testing.T) {
	actual, err := os.ReadFile("../stockamxx/testdata/playground-amxmodx_version.inc")
	if err != nil {
		t.Fatal(err)
	}
	entry := syntax.Parse("plugin.sma", []byte("#include <amxmodx_version>\npublic test() { return 1; }\n"), syntax.ParseOptions{})
	for _, tc := range []struct {
		name string
		raw  []byte
		want bool
	}{
		{"browser bytes", actual, true},
		{"unreviewed near match", append([]byte(string(actual)), ' '), false},
		{"new mode directive", append([]byte(string(actual)), []byte("#pragma ctrlchar 92\n")...), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			read := func(name string) ([]byte, bool) { return tc.raw, name == "amxmodx_version.inc" }
			if got := verifiedStockFlow(&entry, syntax.ParseOptions{}, &StockIncludes{
				SDK: StockAMXX1105490, NoImplicitPrefix: true, ReadResolved: read,
			}); got != tc.want {
				t.Fatalf("verified stock proof = %v, want %v", got, tc.want)
			}
		})
	}
}
