package pawnfmt

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const strictDemo = `#include <amxmodx>
#pragma semicolon 1

public     plugin_init     (       )


{
	register_plugin("Format Demo", "1.0", "Playground");
	if (      get_playersnum(   )>0)        {
		server_print       ("Players are online.");


` + "        " + `
	}
}
`

const strictDemoGolden = `#include <amxmodx>
#pragma semicolon 1

public plugin_init()
{
    register_plugin("Format Demo", "1.0", "Playground");
    if (get_playersnum() > 0)
    {
        server_print("Players are online.");
    }
}
`

func strictPreset(t *testing.T) Options {
	t.Helper()
	opts, err := Preset("strict")
	if err != nil {
		t.Fatal(err)
	}
	return opts
}

func TestStrictVerifiedPlaygroundSource(t *testing.T) {
	opts := strictPreset(t)
	for _, eol := range []string{"\n", "\r\n"} {
		raw := []byte(strings.ReplaceAll(strictDemo, "\n", eol))
		want := strings.ReplaceAll(strictDemoGolden, "\n", eol)
		result, err := FormatResolved("test.sma", raw, opts, knownSnapshot())
		if err != nil || result.Withheld || string(result.Source) != want || len(result.Edits) != 1 {
			t.Fatalf("strict formatting: withheld=%v err=%v\ngot:\n%s\nwant:\n%s", result.Withheld, err, result.Source, want)
		}
		again, err := FormatResolved("test.sma", result.Source, opts, knownSnapshot())
		if err != nil || again.Withheld || len(again.Edits) != 0 || !bytes.Equal(again.Source, result.Source) {
			t.Fatalf("not idempotent: %+v, %v", again, err)
		}
	}
}

func TestStrictSemicolonsOnlyAtProvenBoundaries(t *testing.T) {
	source := "public count( start ) {\nnew result=start // keep this comment\nfor (new i=0;i<3;i++) {\nresult += i\n}\nreturn result\n}"
	want := "public count(start)\n{\n    new result = start; // keep this comment\n    for (new i = 0; i < 3; i++)\n    {\n        result += i;\n    }\n    return result;\n}"
	got, err := Format("test.sma", []byte(source), strictPreset(t))
	if err != nil || got.Withheld || string(got.Source) != want {
		t.Fatalf("got %q withheld=%v %v; want %q", got.Source, got.Withheld, err, want)
	}
}

func TestStrictWithholdsAmbiguousAndLineSensitiveSources(t *testing.T) {
	for _, raw := range []string{
		"#include <custom>\npublic x(){\nreturn 1\n}",
		"#define CUSTOM(%1) %1\npublic x(){\nreturn CUSTOM(1)\n}",
		"#if UNKNOWN\npublic x(){\nreturn 1\n}\n#endif",
		"public x(){\nreturn __LINE__\n}",
		"public x(){\nassert 1;\nreturn 1\n}",
		"public x(){\nreturn charsmax(1)\n}",
		"#pragma semicolon 1\npublic x(){\nreturn 1\n}",
	} {
		result, err := Format("test.sma", []byte(raw), strictPreset(t))
		if err != nil || !result.Withheld || string(result.Source) != raw || len(result.Edits) != 0 {
			t.Fatalf("should leave %q alone: %+v %v", raw, result, err)
		}
	}
	snapshot := knownSnapshot()
	snapshot.SDKDigests = maps.Clone(snapshot.SDKDigests)
	delete(snapshot.SDKDigests, "core.inc")
	result, err := FormatResolved("test.sma", []byte(strictDemo), strictPreset(t), snapshot)
	if err != nil || !result.Withheld || string(result.Source) != strictDemo {
		t.Fatalf("unverified include was rewritten: %+v %v", result, err)
	}
}

func TestStrictPinnedStockParity(t *testing.T) {
	ref := stockReference(t)
	sdk := os.Getenv("AMXX_FORMAT_SDK")
	if sdk == "" {
		upstream := os.Getenv("AMXX_UPSTREAM")
		if upstream == "" {
			t.Skip("set AMXX_FORMAT_SDK to the pinned release include directory or AMXX_UPSTREAM to its source checkout")
		}
		// Native CI already checks out the pinned C compiler and SDK. The
		// version header is a source template there; stage the byte-reviewed
		// Playground version that the resolved formatter already accepts.
		sdk = t.TempDir()
		for key := range amxx5490Closure {
			path := filepath.Join(upstream, "plugins", "include", key)
			if key == "amxmodx_version.inc" {
				path = "../stockamxx/testdata/playground-amxmodx_version.inc"
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sdk, key), raw, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	sdk, err := filepath.Abs(sdk)
	if err != nil {
		t.Fatal(err)
	}
	snap := IncludeSnapshot{WorkspacePaths: []string{"test.sma"}, SDKDigests: map[string]string{}}
	for key := range amxx5490Closure {
		raw, err := os.ReadFile(filepath.Join(sdk, key))
		if err != nil {
			t.Fatal(err)
		}
		snap.SDKDigests[key] = digestOf(string(raw))
	}
	opts := strictPreset(t)
	for _, raw := range []string{strictDemo, "public calc( x ) {\nnew y=x+1\nreturn y\n}"} {
		result, err := FormatResolved("test.sma", []byte(raw), opts, snap)
		if err != nil || result.Withheld || len(result.Edits) != 1 {
			t.Fatalf("strict candidate missing: %+v, %v", result, err)
		}
		// Moving physical lines can legitimately change debug maps. Compare
		// the entire executable image in non-debug mode instead.
		compareStockImage(t, ref, []byte(raw), result.Source, "-d0", "-i"+sdk)
	}
}
