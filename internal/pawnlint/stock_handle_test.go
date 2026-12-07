package pawnlint

import (
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestStockHandleFamilies(t *testing.T) {
	// Bind genuine-looking native signatures to separate source namespaces
	// here; the entry test also requires byte-exact real stock SDK headers.
	headers := map[string][]byte{
		"celltrie.inc": []byte("native TrieDestroy(&Trie:h);\nnative TrieGetSize(Trie:h);\n"),
		"datapack.inc": []byte("native DestroyDataPack(&DataPack:h);\nnative GetPackPosition(DataPack:h);\n"),
		"layer.inc":    []byte("#include <celltrie>\n#include <datapack>\n"),
	}
	for _, tc := range []struct {
		name, body string
		want       RuleID
	}{
		{"trie", "new Trie:h; TrieDestroy(h); return TrieGetSize(h);", TrieAfterDestroy},
		{"pack", "new DataPack:h; DestroyDataPack(h); GetPackPosition(h);", DataPackAfterDestroy},
		{"no family crossing", "new h; DestroyDataPack(h); TrieGetSize(h);", ""},
		{"trie replaced", "new Trie:h; TrieDestroy(h); h = create(); TrieGetSize(h);", ""},
		{"pack condition", "new DataPack:h; if (flag) DestroyDataPack(h); GetPackPosition(h);", ""},
		{"trie different locals", "new Trie:h, Trie:other; TrieDestroy(h); TrieGetSize(other);", ""},
		{"pack label", "new DataPack:h; DestroyDataPack(h); jump: GetPackPosition(h);", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <layer>\npublic run(flag) { " + tc.body + " }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = TrieAfterDestroy, Warning
			checkTrieAfterDestroy(&c)
			c.rule = DataPackAfterDestroy
			checkDataPackAfterDestroy(&c)
			if tc.want == "" && len(c.findings) == 0 {
				return
			}
			if tc.want == "" || len(c.findings) != 1 || c.findings[0].Rule != tc.want ||
				source[c.findings[0].Start.Offset:c.findings[0].End.Offset] != "h" {
				t.Fatalf("want %q at h; got %+v", tc.want, c.findings)
			}
		})
	}
}
