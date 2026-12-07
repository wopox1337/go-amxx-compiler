package pawnfmt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const resolvedSource = `#include <amxmodx>
#define PLUGIN "Watched"
public plugin_init(){
register_plugin(PLUGIN, "1.0", "Pawn");
new name[24];
get_user_name(1, name, charsmax(name));
server_print("%s (%d)", name, __LINE__);
}
`

const resolvedGolden = `#include <amxmodx>
#define PLUGIN "Watched"
public plugin_init(){
  register_plugin(PLUGIN, "1.0", "Pawn");
  new name[24];
get_user_name(1, name, charsmax(name));
  server_print("%s (%d)", name, __LINE__);
}
`

func knownSnapshot() IncludeSnapshot {
	return IncludeSnapshot{SDKDigests: maps.Clone(amxx5490Closure), WorkspacePaths: []string{"test.sma", "unrelated.inc"}}
}

func TestResolvedIncludeGolden(t *testing.T) {
	proof := VerifyIncludes(knownSnapshot())
	opts := Options{Width: 2, Braces: SpaceBraces}
	defaulted, err := Format("test.sma", []byte(resolvedSource), opts)
	if err != nil || len(defaulted.Edits) != 0 {
		t.Fatalf("ordinary formatting implicitly trusted an include: %+v, %v", defaulted, err)
	}
	for _, cfg := range []struct {
		name, nl string
		bom      bool
	}{
		{"LF", "\n", false}, {"CRLF", "\r\n", false}, {"CRLF-BOM", "\r\n", true},
	} {
		t.Run(cfg.name, func(t *testing.T) {
			withLines := func(text string) string {
				text = strings.ReplaceAll(text, "\n", cfg.nl)
				if cfg.bom {
					text = "\ufeff" + text
				}
				return text
			}
			raw, want := withLines(resolvedSource), withLines(resolvedGolden)
			after, err := FormatVerified("test.sma", []byte(raw), opts, proof)
			if err != nil || after.Withheld || string(after.Source) != want || len(after.Edits) != 3 {
				t.Fatalf("format result err=%v withheld=%v changed=%d; got:\n%q\nwant:\n%q", err, after.Withheld, len(after.Edits), after.Source, want)
			}
			assertRawTokens(t, []byte(raw), after.Source)
			again, err := FormatVerified("test.sma", after.Source, opts, proof)
			if err != nil || again.Withheld || len(again.Edits) != 0 || !bytes.Equal(again.Source, after.Source) {
				t.Fatal("verified formatting did not reach a fixed point")
			}
		})
	}
}

func TestResolvedIncludeHazardsFallBack(t *testing.T) {
	opts := Options{Width: 2, Braces: SpaceBraces}
	for _, mutate := range []struct {
		name string
		edit func(*IncludeSnapshot)
	}{
		{"unknown SDK", func(s *IncludeSnapshot) { s.SDKDigests = nil }},
		{"missing nested digest", func(s *IncludeSnapshot) { delete(s.SDKDigests, "cellarray.inc") }},
		{"nested escape change", func(s *IncludeSnapshot) { s.SDKDigests["cellarray.inc"] = digestOf("#pragma ctrlchar 92\n") }},
		{"nested semicolon change", func(s *IncludeSnapshot) { s.SDKDigests["cellarray.inc"] = digestOf("#pragma semicolon 1\n") }},
		{"workspace root shadow", func(s *IncludeSnapshot) { s.WorkspacePaths = append(s.WorkspacePaths, "amxmodx.inc") }},
		{"workspace nested shadow", func(s *IncludeSnapshot) { s.WorkspacePaths = append(s.WorkspacePaths, "elsewhere/CellArray.p") }},
		{"project default prefix", func(s *IncludeSnapshot) { s.WorkspacePaths = append(s.WorkspacePaths, "scripting/default.inc") }},
		{"SDK extensionless shadow", func(s *IncludeSnapshot) { s.SDKDigests["amxmodx"] = digestOf("#pragma semicolon 1\n") }},
		{"SDK default prefix", func(s *IncludeSnapshot) { s.SDKDigests["default.inc"] = digestOf("#pragma ctrlchar 92\n") }},
		{"unknown source", func(s *IncludeSnapshot) { s.WorkspacePaths = []string{"different.sma"} }},
	} {
		t.Run(mutate.name, func(t *testing.T) {
			snap := knownSnapshot()
			mutate.edit(&snap)
			got, err := FormatResolved("test.sma", []byte(resolvedSource), opts, snap)
			if err != nil || got.Withheld || len(got.Edits) != 0 || !bytes.Equal(got.Source, []byte(resolvedSource)) {
				t.Fatalf("hazard did not fall back, got %+v, %v", got, err)
			}
		})
	}
	for _, prefix := range []string{
		"#include <amxmodx> garbage",
		"#include <amxmodx",
		"#include \"amxmodx\"",
		"#tryinclude <amxmodx>",
		"#if UNKNOWN\n#include <amxmodx>\n#endif",
		"#include <amxmodx> \\\n ",
		"#include <amxmodx>\n#pragma ctrlchar ESC",
		"#include <amxmodx>\n#pragma semicolon WANTED",
		"#include <amxmodx>\n#define STRINGIZE(%1) #%1",
		"#include <amxmodx>\n#define charsmax(%1) (sizeof(%1)-2)",
	} {
		raw := prefix + "\npublic run(){\nreturn 1\n}\n"
		got, err := FormatResolved("test.sma", []byte(raw), opts, knownSnapshot())
		ordinary, defaultErr := Format("test.sma", []byte(raw), opts)
		if err != nil || defaultErr != nil || !bytes.Equal(got.Source, ordinary.Source) {
			t.Errorf("expected ordinary formatting for %q: %q, %v", prefix, got.Source, err)
		}
	}
}

func TestVerifiedIncludeDoesNotResolveLaterConditionalInclude(t *testing.T) {
	source := "#include <amxmodx.inc> // inspected\npublic before(){\nreturn 1\n}\n" +
		"#if UNKNOWN\n#include <project>\n#else\n  public mixed(){}\n#endif\npublic after(){\nreturn 2\n}\n"
	want := strings.Replace(source, "\nreturn 1", "\n    return 1", 1)
	got, err := FormatResolved("test.sma", []byte(source), Options{}, knownSnapshot())
	if err != nil || got.Withheld || string(got.Source) != want {
		t.Fatalf("uncertain region not isolated: %q, %v", got.Source, err)
	}
}

func TestResolvedIncludePinnedStockParity(t *testing.T) {
	ref := stockReference(t)
	sdk := os.Getenv("AMXX_FORMAT_SDK")
	if sdk == "" {
		t.Skip("set AMXX_FORMAT_SDK to the AMXX 1.10.0.5490 release scripting/include directory")
	}
	sdk, err := filepath.Abs(sdk)
	if err != nil {
		t.Fatal(err)
	}
	snap := IncludeSnapshot{WorkspacePaths: []string{"test.sma"}, SDKDigests: map[string]string{}}
	err = filepath.WalkDir(sdk, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(sdk, p)
		if err != nil {
			return err
		}
		snap.SDKDigests[filepath.ToSlash(rel)] = digestOf(string(raw))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := FormatResolved("test.sma", []byte(resolvedSource), Options{Width: 2, Braces: SpaceBraces}, snap)
	if err != nil || string(got.Source) != resolvedGolden || got.Withheld {
		t.Fatalf("actual SDK did not activate verified formatting: %q, %+v", got.Source, err)
	}
	// The charsmax call is deliberately not indented. The original C
	// compiler must produce exactly the same bytes with edits elsewhere.
	compareStockImage(t, ref, []byte(resolvedSource), got.Source, "-d0", "-i"+sdk)
	opts, err := Preset("default")
	if err != nil {
		t.Fatal(err)
	}
	withTightSemicolon, err := FormatResolved("test.sma", []byte(defaultSemicolonSource), opts, snap)
	if err != nil || withTightSemicolon.Withheld || len(withTightSemicolon.Edits) != 1 {
		t.Fatalf("real SDK did not activate default semicolon spacing: %+v, %v", withTightSemicolon, err)
	}
	compareStockImage(t, ref, []byte(defaultSemicolonSource), withTightSemicolon.Source, "-d0", "-i"+sdk)
}

func digestOf(s string) string {
	d := sha256.Sum256([]byte(s))
	return hex.EncodeToString(d[:])
}

func TestResolvedIncludePlaygroundVersionHeader(t *testing.T) {
	version, err := os.ReadFile("../stockamxx/testdata/playground-amxmodx_version.inc")
	if err != nil {
		t.Fatal(err)
	}
	snap := knownSnapshot()
	source := []byte("#include <amxmodx>\npublic test() {\nreturn 1\n}\n")
	for _, tc := range []struct {
		name   string
		digest string
		want   string
	}{
		{"browser stock digest", digestOf(string(version)), "#include <amxmodx>\npublic test() {\n    return 1\n}\n"},
		{"an unreviewed alternate digest", digestOf(string(version) + " "), string(source)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snap.SDKDigests["amxmodx_version.inc"] = tc.digest
			got, err := FormatResolved("test.sma", source, Options{}, snap)
			if err != nil || got.Withheld || string(got.Source) != tc.want {
				t.Fatalf("format %q, err=%v; want %q", got.Source, err, tc.want)
			}
		})
	}
}

const defaultSemicolonSource = "#include <amxmodx>\r\npublic plugin_init()\r\n{\r\n    register_plugin(\"Hello Pawn\", \"1.0\", \"Playground\") \t  ; // keep space ;\r\n    server_print(\"literal ;\");\r\n}"

func TestDefaultTightensExistingSemicolonWithVerifiedAMXX(t *testing.T) {
	raw := defaultSemicolonSource
	want := strings.Replace(raw, ") \t  ;", ");", 1)
	opts, err := Preset("default")
	if err != nil {
		t.Fatal(err)
	}
	snapshot := knownSnapshot()
	result, err := FormatResolved("test.sma", []byte(raw), opts, snapshot)
	if err != nil || result.Withheld || len(result.Edits) != 1 || string(result.Source) != want {
		t.Fatalf("got %+v (%q), %v; want %q", result, result.Source, err, want)
	}
	again, err := FormatResolved("test.sma", result.Source, opts, snapshot)
	if err != nil || again.Withheld || len(again.Edits) != 0 || string(again.Source) != want {
		t.Fatalf("second pass changed source: %+v, %v", again, err)
	}
	snapshot.SDKDigests["amxmodx.inc"] = ""
	untrusted, err := FormatResolved("test.sma", []byte(raw), opts, snapshot)
	if err != nil || string(untrusted.Source) != raw {
		t.Fatalf("unverified include changed source: %q, %v", untrusted.Source, err)
	}
}

func TestDefaultSemicolonSpacingLeavesUnknownMacrosAndTrivia(t *testing.T) {
	opts, err := Preset("default")
	if err != nil {
		t.Fatal(err)
	}
	const source = "public main() {\n    new n = 1 \t ; // keep space ;\n    new s[] = \"keep space ;\";\n    n++ /* keep padding */  ;\n    return n + s[0];\n}\n"
	want := strings.Replace(source, "1 \t ;", "1;", 1)
	for _, test := range []struct{ source, want string }{
		{source, want},
		{"#define SYMBOL 1  ;\n" + source, "#define SYMBOL 1  ;\n" + source},
	} {
		got, err := Format("test.sma", []byte(test.source), opts)
		if err != nil || got.Withheld || string(got.Source) != test.want {
			t.Fatalf("got %q, %v; want %q", got.Source, err, test.want)
		}
	}
}
