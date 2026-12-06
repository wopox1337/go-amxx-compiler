package pawnlint

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func languageFixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "language", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestLanguageRulesComplementCompiler(t *testing.T) {
	engine := configured(t, string(languageFixture(t, "config.json")))
	raw := languageFixture(t, "positive.sma")
	got, err := engine.Analyze(File{Path: "positive.sma", Source: raw})
	if err != nil {
		t.Fatal(err)
	}
	type expectation struct {
		rule     RuleID
		severity Severity
		text     string
		line     int
	}
	var descriptions []expectation
	for _, f := range got {
		descriptions = append(descriptions, expectation{f.Rule, f.Severity, string(raw[f.Start.Offset:f.End.Offset]), f.Start.Line})
	}
	want := []expectation{
		{UnusedPrivateStock, Info, "abandoned", 3},
		{ParameterShadowsFunction, Warning, "score", 5},
		{UnreachableAfterBranch, Error, "return", 12},
		{RepeatedTagCast, Info, "Badge:", 16},
	}
	if !reflect.DeepEqual(descriptions, want) {
		t.Fatalf("got %+v want %+v; findings %+v", descriptions, want, got)
	}
	defaults := configured(t, "{}")
	if findings, err := defaults.Analyze(File{Path: "positive.sma", Source: raw}); err != nil || len(findings) != 0 {
		t.Fatalf("new findings changed default behavior: %+v %v", findings, err)
	}
	if ref := os.Getenv("AMXX_REFERENCE"); ref != "" {
		ref, err = filepath.Abs(ref)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "positive.sma"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), ref, "positive.sma", "-d0", "-E", "-oresult")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("reference compiler did not accept warning-free fixture: %v\n%s", err, out)
		}
		if data, err := os.ReadFile(filepath.Join(dir, "result.amxx")); err != nil || len(data) == 0 {
			t.Fatalf("reference compiler did not produce plugin: %v", err)
		}
	}
}

func TestLanguageRulesDoNotGuess(t *testing.T) {
	engine := configured(t, string(languageFixture(t, "config.json")))
	positive := languageFixture(t, "positive.sma")
	for _, tc := range []struct {
		name   string
		source []byte
	}{
		{"negative.sma", languageFixture(t, "negative.sma")},
		{"include.sma", append([]byte("#include <amxmodx>\n#pragma ctrlchar\n"), positive...)},
		{"macros.sma", append([]byte("#define callback(%0) %0\n"), positive...)},
		{"conditional.sma", append(append([]byte("#if UNKNOWN\n"), positive...), []byte("\n#endif\n")...)},
		{"aliases.sma", []byte("enum T:Size { First };\nnew T:value;\npublic main() { return _:T:_:value; }\n")},
		{"gotos.sma", []byte("public main(flag) { if (flag) { return 1; } else { exit 3; } end: return 4; }")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.Analyze(File{Path: tc.name, Source: tc.source})
			if err != nil || len(got) != 0 {
				t.Fatalf("unexpected findings %+v %v", got, err)
			}
		})
	}
}
