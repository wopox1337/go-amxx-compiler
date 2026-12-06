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
	got, err := Build(c, Options{Roots: []string{"amxmodx.inc", "sockets.inc", "lang.inc"}})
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
		{"LookupLangKey", pawn.Native, "lang.inc", false},
	} {
		d, ok := m[w.name]
		if !ok || d.Kind != w.kind || d.Path != w.file || (d.Deprecated != nil) != w.deprecated {
			t.Errorf("%s: got %+v, present=%t (catalog %d declarations, %d gaps)", w.name, d, ok, len(got.Declarations), len(got.IncludeGaps))
		}
	}
	if got := m["LookupLangKey"].Signature; got != "native LookupLangKey(Output[], OutputSize, const Key[], const &id);" {
		t.Errorf("reference parameter was not recovered exactly: %q", got)
	}
	checkInventory(t, c, 66, 1266, 75, 12)
}

func TestPinnedReAPIIncludes(t *testing.T) {
	root := os.Getenv("AMXX_METADATA_REAPI_INCLUDES")
	if root == "" {
		t.Skip("set AMXX_METADATA_REAPI_INCLUDES to the pinned ReAPI 5.29.0.358 source include directory")
	}
	s := Snapshot{SDK: "reapi-5.29.0.358", Revision: "1c448d06e8c1cebaea061d6b81b94e85f6262649"}
	for name, h := range map[string]string{
		"cssdk_const.inc":         "88bfe602a7c01414436f49c8e38e6b6d82dea62fd398c4e9ba9bde94eedf3041",
		"reapi.inc":               "b704a522cf4fef7d1d2885c453f541d40dcb11b34d40c8847a72dbe5712379f1",
		"reapi_engine.inc":        "193238175a53206928d8b60d3c36c85bf82f3e09fcae1a564284cbc22a48f610",
		"reapi_engine_const.inc":  "5e5350230d96823153113dfb35ffdbcfbe7065561f56396b6a6cd5f940c0332d",
		"reapi_gamedll.inc":       "aba4fd8ffb97d040354b4a3d6e0c2f76a09e418aa4fe743775e080405568aed5",
		"reapi_gamedll_const.inc": "94db9c8c32799e05e43c07eb92434e42db7450e6a3ff1ccc363e77fbb552ab66",
		"reapi_rechecker.inc":     "5936efcaa1e80d69235ba942bd357ec60cba2ee460886a665fda84224eb8c177",
		"reapi_reunion.inc":       "0622b6a0365e33c4399dba6d90791748c6e8a6c11be61fc7794fc3de582b15d2",
		"reapi_vtc.inc":           "ff03d8612961065584745004bd0ba570669ebcf4139c8ac4a58f6010739f71a3",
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
	checkInventory(t, s, 9, 185, 2, 0)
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

func TestLayeredCustomCatalog(t *testing.T) {
	s := Snapshot{SDK: "amxx+third-party", Revision: "workspace-v2", Headers: []Header{
		header("app/main.inc", "#include <amxmodx>\n#include \"bridge\"\n"),
		header("sdk/amxx/amxmodx.inc", "#if defined SDK_INCLUDE_GUARD\n#endinput\n#endif\n#define SDK_INCLUDE_GUARD\nforward plugin_init();\n"),
		header("app/bridge.inc", "#include <reapi>\n#include \"private/api\"\n"),
		header("sdk/reapi/reapi.inc", "#include \"reapi_version\"\n#pragma deprecated Use modern_api()\nnative old_api();\n"),
		header("sdk/reapi/reapi_version.inc", "#define REAPI_VERSION_NUM 529\n"),
		header("sdk/amxx/reapi.p", "native wrong_sdk();\n"),
		header("app/private/api.pawn", "#if REAPI_VERSION_NUM >= 529\nnative custom_new();\n#else\nnative custom_old();\n#endif\n"),
	}}
	o := Options{Roots: []string{"app/main.inc"}, IncludeDirs: []string{"sdk/reapi", "sdk/amxx"}}
	got, err := Build(s, o)
	if err != nil {
		t.Fatal(err)
	}
	d := byName(got)
	if len(got.Declarations) != 3 || len(got.IncludeGaps) != 0 ||
		d["plugin_init"].Availability != Conditional || d["old_api"].Deprecated == nil ||
		d["old_api"].Path != "sdk/reapi/reapi.inc" || d["custom_new"].Path != "app/private/api.pawn" {
		t.Fatalf("unexpected catalog without initial guard evidence: %+v", got)
	}
	o.Conditions.Absent = map[string]bool{"SDK_INCLUDE_GUARD": true}
	got, err = Build(s, o)
	if err != nil {
		t.Fatal(err)
	}
	d = byName(got)
	if len(got.Declarations) != 3 || len(got.IncludeGaps) != 0 || d["plugin_init"].Availability != Observed ||
		d["custom_new"].Availability != Observed || d["old_api"].Availability != Observed {
		t.Fatalf("unexpected catalog with initial guard evidence: %+v", got)
	}
}

// The pinned fixture census analyzes every header as its own root and counts
// declarations in that header only, independent of resolution in other roots.
func checkInventory(t *testing.T, s Snapshot, headers, natives, forwards, deprecated int) {
	t.Helper()
	var nativeCount, forwardCount, deprecatedCount int
	for _, h := range s.Headers {
		c, err := Build(s, Options{Roots: []string{h.Path}})
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range c.Declarations {
			if d.Path != h.Path {
				continue
			}
			switch d.Kind {
			case pawn.Native:
				nativeCount++
			case pawn.Forward:
				forwardCount++
			}
			if d.Deprecated != nil {
				deprecatedCount++
			}
		}
	}
	got := [4]int{len(s.Headers), nativeCount, forwardCount, deprecatedCount}
	want := [4]int{headers, natives, forwards, deprecated}
	if got != want {
		t.Errorf("header, native, forward, annotated counts = %v; want %v", got, want)
	}
}
