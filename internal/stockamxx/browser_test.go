package stockamxx

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestPlaygroundVersionHeaderDiffersOnlyByEOFTrailingTrivia(t *testing.T) {
	web, err := os.ReadFile("testdata/playground-amxmodx_version.inc")
	if err != nil {
		t.Fatal(err)
	}
	digest := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	if digest(web) != PlaygroundVersionSHA256 || !bytes.HasSuffix(web, []byte(";\n")) {
		t.Fatal("Playground SDK header bytes differ from the audited fixture")
	}
	official := append(bytes.Clone(web), ' ', ' ', ' ', ' ')
	if digest(official) != "0248742780367c2537d0505657c25d882db709795058247b6c3e313ddd35a3aa" {
		t.Fatal("four trailing ASCII spaces no longer reproduce the exact official generated header hash")
	}
	a, b := syntax.Lex("amxmodx_version.inc", web, syntax.Options{}),
		syntax.Lex("amxmodx_version.inc", official, syntax.Options{})
	if len(a.Diagnostics) != 0 || len(b.Diagnostics) != 0 ||
		!reflect.DeepEqual(a.Directives, b.Directives) || !reflect.DeepEqual(a.LineStarts, b.LineStarts) {
		t.Fatal("header variants differ in lexing, directive ranges or source lines")
	}
	tokens := func(r syntax.Result) []syntax.Item {
		var out []syntax.Item
		for _, item := range r.Items {
			if item.Kind != syntax.EOF && !item.Kind.IsTrivia() {
				out = append(out, item)
			}
		}
		return out
	}
	if !reflect.DeepEqual(tokens(a), tokens(b)) {
		t.Fatal("header variants differ in significant tokens")
	}
}
