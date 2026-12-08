package pawnlint

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const fixBefore = "#pragma semicolon 1\r\nenum Badge:BadgeCount { FirstBadge };\r\n" +
	"public badge_value(value) { return _:Badge:Badge:Badge:value; } // я🐱\r\n" +
	"public badge_index(values[]) { return _:Badge:Badge:values[0]; }\r\n" +
	"public badge_spaced(value) { return _:Badge:\tBadge: Badge:value; }\r\n"

func withoutRepeatedBadges(source string) string {
	return strings.NewReplacer("Badge:Badge:Badge:", "Badge:", "Badge:Badge:", "Badge:",
		"Badge:\tBadge: Badge:", "Badge:\t ").Replace(source)
}

func TestSafeCastFixPlanAndIdempotence(t *testing.T) {
	e := configured(t, `{"rules":{"tags.repeated-cast":"warning"}}`)
	file := File{Path: "script.sma", Source: []byte(fixBefore)}
	initial := bytes.Clone(file.Source)
	edits, err := e.PlanSafeEdits(file)
	if err != nil || len(edits) != 5 {
		t.Fatalf("plan %+v; %v", edits, err)
	}
	for i, edit := range edits {
		if string(file.Source[edit.Start:edit.End]) != "Badge:" || (i > 0 && edits[i-1].End > edit.Start) {
			t.Fatalf("bad edit %v (%v)", edit, edits)
		}
	}
	repeat, err := e.PlanSafeEdits(file)
	if err != nil || !reflect.DeepEqual(edits, repeat) {
		t.Fatalf("non-deterministic plan %+v and %+v: %v", edits, repeat, err)
	}
	got, err := ApplySafeEdits(file.Source, edits)
	want := []byte(withoutRepeatedBadges(fixBefore))
	if err != nil || !bytes.Equal(got, want) || !bytes.Equal(file.Source, initial) {
		t.Fatalf("got %q want %q; error %v", got, want, err)
	}
	file.Source = got
	again, err := e.PlanSafeEdits(file)
	if err != nil || len(again) != 0 {
		t.Fatalf("non-idempotent fix %+v: %v", again, err)
	}

	// Optional exact compatibility oracle. Both versions use the same path
	// in a scratch directory with no include or implicit prefix.
	if ref := os.Getenv("AMXX_REFERENCE"); ref != "" {
		dir := t.TempDir()
		path := filepath.Join(dir, "script.sma")
		run := func(source []byte) []byte {
			t.Helper()
			if err := os.WriteFile(path, source, 0600); err != nil {
				t.Fatal(err)
			}
			artifact := filepath.Join(dir, "script.amxx")
			_ = os.Remove(artifact)
			cmd := exec.CommandContext(t.Context(), ref, "script.sma", "-p", "-d0", "-E")
			cmd.Dir = dir
			if log, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compiler rejected source: %v\n%s", err, log)
			}
			out, err := os.ReadFile(artifact)
			if err != nil || len(out) == 0 {
				t.Fatalf("compiler produced no .amxx: %v", err)
			}
			return out
		}
		if !bytes.Equal(run(initial), run(got)) {
			t.Fatal("before and after produced different compatibility bytecode")
		}
	}
}

func TestSafeCastFixDeclinesUnprovenCases(t *testing.T) {
	e := configured(t, `{"rules":{"tags.repeated-cast":"warning"},"overrides":[{"files":"skip/**","rules":{"tags.repeated-cast":"off"}}]}`)
	for _, tc := range []struct{ path, source string }{
		{"sdk.inc", fixBefore},
		{"skip/script.sma", fixBefore},
		{"macros.sma", "#define Badge Something\n" + fixBefore},
		{"conditional.sma", "#if UNKNOWN\nnew unused;\n#endif\n" + fixBefore},
		{"include.sma", "#include <amxmodx>\n" + fixBefore},
		{"mode.sma", "#pragma ctrlchar 0x5E\n" + fixBefore},
		{"recovery.sma", fixBefore + "public incomplete() {\n"},
		{"comment.sma", "#pragma semicolon 1\nenum Badge:Size { First };\npublic pick(value) { return _:Badge:/* keep */Badge:value; }\n"},
		{"line-break.sma", "#pragma semicolon 1\nenum Badge:Size { First };\npublic pick(value) { return _:Badge:\r\n\tBadge:value; }\n"},
		{"suppressed.sma", "#pragma semicolon 1\nenum Badge:Size { First };\n// pawnlint-disable-next-line tags.repeated-cast -- compatibility fixture\npublic pick(value) { return _:Badge:Badge:value; }\n"},
		{"unresolved.sma", "#pragma semicolon 1\npublic pick(value) { return _:Missing:Missing:value; }\n"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			edits, err := e.PlanSafeEdits(File{Path: tc.path, Source: []byte(tc.source)})
			if err != nil || len(edits) != 0 {
				t.Fatalf("unexpected edits %+v: %v", edits, err)
			}
		})
	}
}

func TestApplySafeEditsRejectsMalformedPlans(t *testing.T) {
	source := []byte("abcdef")
	for _, edits := range [][]SafeEdit{
		{{-1, 2}}, {{1, 1}}, {{1, 7}}, {{2, 4}, {3, 5}}, {{3, 4}, {0, 1}},
	} {
		if _, err := ApplySafeEdits(source, edits); err == nil {
			t.Fatalf("accepted bad plan %+v", edits)
		}
	}
	if got, err := ApplySafeEdits(source, []SafeEdit{{1, 2}, {2, 3}}); err != nil || string(got) != "adef" {
		t.Fatalf("disjoint adjacent ranges: %q, %v", got, err)
	}
}
