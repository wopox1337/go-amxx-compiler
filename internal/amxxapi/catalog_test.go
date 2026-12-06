package amxxapi

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/pawn"
)

func header(name, contents string) Header {
	sum := sha256.Sum256([]byte(contents))
	return Header{Path: name, Text: contents, SHA256: hex.EncodeToString(sum[:])}
}

func byName(c Catalog) map[string]Declaration {
	m := make(map[string]Declaration)
	for _, d := range c.Declarations {
		m[d.Name] = d
	}
	return m
}

func TestIndexStockAndCustomHeaders(t *testing.T) {
	const reapi = `#pragma deprecated Use newer() instead.
native Fancy:legacy(const id, const value[] = "a b");

forward on_native(id, &Float:time);

/**
 * Two-line docs.
 * @deprecated
 */
forward old_callback();

#if defined HAS_CUSTOM
native maybe_native();
#endif

#if 0
native invisible();
#endif

stock helper() { return 1; }
`
	s := Snapshot{SDK: "test-sdk", Revision: "v1", Headers: []Header{
		header("roots/plugin.inc", `#include <reapi>
#include "custom"
#include <missing>
`),
		header("sdk/reapi.inc", reapi),
		header("roots/custom.inc", "native nearby();\n"),
		header("sdk/custom.inc", "native wrong();\n"),
	}}
	o := Options{Roots: []string{"roots/plugin.inc", "sdk/reapi.inc"}, IncludeDirs: []string{"sdk"}}
	c, err := Build(s, o)
	if err != nil {
		t.Fatal(err)
	}
	found := byName(c)
	if len(c.Declarations) != 5 || len(found) != 5 {
		t.Fatalf("declarations %+v", c.Declarations)
	}
	d := found["legacy"]
	if d.Kind != pawn.Native || d.Signature != `native Fancy:legacy(const id, const value[] = "a b");` ||
		d.Path != "sdk/reapi.inc" || d.Line != 2 || d.Availability != Observed ||
		d.Deprecated == nil || *d.Deprecated != (Deprecation{"pragma", "Use newer() instead."}) ||
		reapi[d.Span.Start:d.Span.End] != d.Signature {
		t.Fatalf("legacy %+v", d)
	}
	d = found["old_callback"]
	if d.Kind != pawn.Forward || d.Deprecated == nil || d.Deprecated.Source != "doc-comment" || d.Deprecated.Message != "" {
		t.Fatalf("old callback %+v", d)
	}
	if found["maybe_native"].Availability != Conditional || found["nearby"].Path != "roots/custom.inc" ||
		c.SDK != "test-sdk" || c.Revision != "v1" ||
		!reflect.DeepEqual(c.IncludeGaps, []IncludeGap{{"roots/plugin.inc", "missing", pawn.IncludeUnavailable}}) {
		t.Fatalf("catalog %+v", c)
	}
	s.Headers[1], s.Headers[3] = s.Headers[3], s.Headers[1]
	o.Roots[0], o.Roots[1] = o.Roots[1], o.Roots[0]
	got, err := Build(s, o)
	if err != nil || !reflect.DeepEqual(got, c) {
		t.Fatalf("catalog order changed: %+v %v", got, err)
	}
}

func TestRefusesUnpinnedAndUnsafeOrIncompleteInput(t *testing.T) {
	good := header("api.inc", "native verified();\n")
	for _, h := range [][]Header{
		{{Path: good.Path, Text: good.Text, SHA256: "not-a-hash"}},
		{{Path: good.Path, Text: good.Text + "\n", SHA256: good.SHA256}},
		{good, good},
		{header("../api.inc", good.Text)},
	} {
		if _, err := Build(Snapshot{"sdk", "v1", h}, Options{Roots: []string{"api.inc"}}); err == nil {
			t.Fatalf("accepted invalid headers %v", h)
		}
	}
	txt := `#if defined PREBUILT
native shared(x);
#else
native shared(x, y);
#endif
/** @deprecated only this stock */
stock localhelper() { return 1; }
native fine(const name[], ...);
native broken(;
#include "../offscreen.inc"
`
	s := Snapshot{"sdk", "v1", []Header{header("api.inc", txt)}}
	c, err := Build(s, Options{Roots: []string{"api.inc"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.IncludeGaps) != 1 || c.IncludeGaps[0].Status != pawn.IncludeUnavailable || len(c.Declarations) != 3 ||
		c.Declarations[0].Availability != Conditional || c.Declarations[1].Availability != Conditional ||
		c.Declarations[2].Name != "fine" || c.Declarations[2].Deprecated != nil {
		t.Fatalf("catalog %+v", c)
	}
	c, err = Build(s, Options{Roots: []string{"api.inc"}, Conditions: pawn.ConditionInputs{Absent: map[string]bool{"PREBUILT": true}}})
	if err != nil || len(c.Declarations) != 2 || c.Declarations[0].Signature != "native shared(x, y);" {
		t.Fatalf("conditional selection %+v, %v", c, err)
	}
}

func TestPinnedAMXXPlaygroundArchive(t *testing.T) {
	p := os.Getenv("AMXX_METADATA_SDK_GZIP")
	if p == "" {
		t.Skip("set AMXX_METADATA_SDK_GZIP to the exact stock Playground 1.10.0.5490 includes.json.gz")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	if got := hex.EncodeToString(digest[:]); got != "abe167411b0fe9f748b4c7caec14ee4997c5464588b60597074adb6934e4fe99" {
		t.Fatalf("not the pinned SDK archive: %s", got)
	}
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var src map[string]string
	if err := json.NewDecoder(r).Decode(&src); err != nil {
		t.Fatal(err)
	}
	c := Snapshot{SDK: "amxx-1.10.0.5490", Revision: "edfa842d75d261bce362d40642a8c9731f75529e"}
	for name, text := range src {
		c.Headers = append(c.Headers, header(name, text))
	}
	got, err := Build(c, Options{Roots: []string{"amxmodx.inc", "sockets.inc"}})
	if err != nil {
		t.Fatal(err)
	}
	m := byName(got)
	for _, w := range []struct {
		name       string
		kind       pawn.SymbolKind
		file       string
		deprecated bool
	}{
		{"register_plugin", pawn.Native, "amxmodx.inc", false},
		{"plugin_init", pawn.Forward, "amxmodx.inc", false},
		{"client_disconnect", pawn.Forward, "amxmodx.inc", true},
		{"md5", pawn.Native, "amxmodx.inc", true},
		{"socket_change", pawn.Native, "sockets.inc", true},
		{"socket_is_readable", pawn.Native, "sockets.inc", false},
	} {
		d, ok := m[w.name]
		if !ok || d.Kind != w.kind || d.Path != w.file || (d.Deprecated != nil) != w.deprecated {
			t.Errorf("%s: got %+v, present=%t (catalog %d declarations, %d gaps)", w.name, d, ok, len(got.Declarations), len(got.IncludeGaps))
		}
	}
	t.Logf("%d source declarations, %d include gaps", len(got.Declarations), len(got.IncludeGaps))
}

func TestPinnedReAPIIncludes(t *testing.T) {
	root := os.Getenv("AMXX_METADATA_REAPI_INCLUDES")
	if root == "" {
		t.Skip("set AMXX_METADATA_REAPI_INCLUDES to the pinned ReAPI 5.29.0.358 source include directory")
	}
	s := Snapshot{SDK: "reapi-5.29.0.358", Revision: "1c448d06e8c1cebaea061d6b81b94e85f6262649"}
	for name, h := range map[string]string{
		"reapi.inc":         "b704a522cf4fef7d1d2885c453f541d40dcb11b34d40c8847a72dbe5712379f1",
		"reapi_engine.inc":  "193238175a53206928d8b60d3c36c85bf82f3e09fcae1a564284cbc22a48f610",
		"reapi_gamedll.inc": "aba4fd8ffb97d040354b4a3d6e0c2f76a09e418aa4fe743775e080405568aed5",
	} {
		src, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		s.Headers = append(s.Headers, Header{Path: name, Text: string(src), SHA256: h})
	}
	got, err := Build(s, Options{Roots: []string{"reapi.inc", "reapi_engine.inc", "reapi_gamedll.inc"}})
	if err != nil {
		t.Fatal(err)
	}
	decls := byName(got)
	for k, want := range map[string]string{
		"rg_create_entity": "native rg_create_entity(const classname[], const bool:useHashTable = false);",
		"set_member":       "native set_member(const index, any:member, any:...);",
	} {
		if d := decls[k]; d.Kind != pawn.Native || d.Signature != want || d.Path != "reapi_gamedll.inc" {
			t.Errorf("%s: %+v", k, d)
		}
	}
	t.Logf("%d source declarations, %d include gaps", len(got.Declarations), len(got.IncludeGaps))
}

func TestLookupOrderAndSDKRevisions(t *testing.T) {
	s := Snapshot{SDK: "custom", Revision: "v1", Headers: []Header{
		header("workspace/entry.inc", "#include \"arg\"\n#include <angle>\n"),
		header("arg.p", "native cwd_priority(v1);\n"),
		header("workspace/arg.inc", "native sibling();\n"),
		header("sdk/arg.inc", "native searchpath();\n"),
		header("angle.inc", "native wrong();\n"),
		header("sdk/angle.pawn", "forward correct();\n"),
	}}
	o := Options{Roots: []string{"workspace/entry.inc"}, IncludeDirs: []string{"sdk"}}
	v1, err := Build(s, o)
	if err != nil || len(v1.Declarations) != 2 || byName(v1)["cwd_priority"].Signature != "native cwd_priority(v1);" || byName(v1)["correct"].Path != "sdk/angle.pawn" {
		t.Fatalf("v1: %+v %v", v1, err)
	}
	s.Revision = "v2"
	s.Headers[1] = header("arg.p", "native cwd_priority(v2, other);\n")
	v2, err := Build(s, o)
	if err != nil || v2.Revision != "v2" || byName(v2)["cwd_priority"].Signature != "native cwd_priority(v2, other);" ||
		v1.Revision != "v1" || byName(v1)["cwd_priority"].Signature != "native cwd_priority(v1);" {
		t.Fatalf("v1: %+v; v2: %+v; %v", v1, v2, err)
	}
}
