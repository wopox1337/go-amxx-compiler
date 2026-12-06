package semantic

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func TestConditionSymbolEvidenceAndListingParity(t *testing.T) {
	src := sourceFile(t, "defined-symbols.sma")
	m := Analyze(src, Options{EvaluateConditions: true, ConditionInputs: ConditionInputs{
		EarlierGlobals: true, Constants: map[string]int32{"CLI_SETTING": 2}, Absent: map[string]bool{"ABSENT_API": true},
	}})
	checkModel(t, m)
	if len(m.Conditions) != 1 || m.Conditions[0].Decision != ConditionTrue || len(m.Guards) != 2 ||
		m.Guards[0].Activity != ActivityActive || m.Guards[1].Activity != ActivityInactive {
		t.Fatalf("unexpected symbol-backed selection: %+v", m.Conditions)
	}
	var got []ConditionEvidence
	for _, r := range m.Conditions[0].Reads {
		got = append(got, r.Evidence)
		if raw(m, r.Location) != r.Name || r.Status != Resolved {
			t.Fatalf("invalid evidence location or status: %+v", r)
		}
		if r.Evidence == EvidenceEarlierGlobal {
			if r.Symbol == 0 || raw(m, m.Symbols[r.Symbol-1].Location) != r.Name {
				t.Fatalf("missing source declaration provenance: %+v", r)
			}
		}
	}
	if want := []ConditionEvidence{EvidenceEarlierGlobal, EvidenceEarlierGlobal, EvidenceEarlierGlobal,
		EvidenceCallerConstant, EvidenceCallerConstant, EvidenceCallerAbsent}; !reflect.DeepEqual(got, want) {
		t.Fatalf("condition evidence=%v, expected %v", got, want)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, src.Name)
	if err := os.WriteFile(path, src.Bytes, 0600); err != nil {
		t.Fatal(err)
	}
	want := []byte("public main() { return ReadyFlag; }")
	rejected := []byte("return -1;")
	result, err := compiler.Compile(t.Context(), compiler.Request{SourcePath: path, Output: compiler.Listing,
		Defines: map[string]int32{"CLI_SETTING": 2}})
	if err != nil || result.Artifact == nil || !bytes.Contains(result.Artifact.Bytes, want) || bytes.Contains(result.Artifact.Bytes, rejected) {
		t.Fatalf("Go compiler listing disagrees with proven selection: %v %+v", err, result)
	}
	if ref := os.Getenv("AMXX_REFERENCE"); ref != "" {
		ref, err = filepath.Abs(ref)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), ref, src.Name, "-l", "-oout", "CLI_SETTING=2")
		cmd.Dir = dir
		log, runErr := cmd.CombinedOutput()
		// The legacy wrapper sometimes complains about the missing AMX in
		// listing mode. The expected artifact here is out.lst.
		data, readErr := os.ReadFile(filepath.Join(dir, "out.lst"))
		if readErr != nil || !bytes.Contains(data, want) || bytes.Contains(data, rejected) {
			t.Fatalf("reference listing disagrees: %v %v %s\n%s", runErr, readErr, log, data)
		}
	}
}

func TestConditionSymbolEvidenceUnknownCases(t *testing.T) {
	src := Source{Name: "unknown.sma", Bytes: []byte(`#pragma semicolon 1
#if defined(Later)
new a;
#endif
public Later() { return 1; }
new Complex = 1;
#if defined(Complex)
new b;
#endif
public f() {
    new Local;
    #if defined(Local)
    return 1;
    #endif
}
#define const new
const Intercepted = 1;
#if defined(Intercepted)
new c;
#endif
#define xF x1
#if 0xF == 15
new d;
#endif
#include "missing.inc"
#if defined(ABSENT_API)
new e;
#endif
`)}
	m := Analyze(src, Options{EvaluateConditions: true, ConditionInputs: ConditionInputs{
		EarlierGlobals: true, Absent: map[string]bool{"Complex": true, "ABSENT_API": true},
	}})
	if len(m.Conditions) != 6 {
		t.Fatalf("unexpected conditions: %+v", m.Conditions)
	}
	for _, c := range m.Conditions {
		if c.Decision != ConditionUnknown {
			t.Fatalf("unproven condition: %+v", c)
		}
	}
	if reads := m.Conditions[4].Reads; len(reads) != 1 || raw(m, reads[0].Location) != "xF" {
		t.Fatalf("missing alphabetic numeric-prefix provenance: %+v", reads)
	}
}

func TestConditionSymbolEvidenceIsOptInAndMacrosWin(t *testing.T) {
	src := Source{Name: "priority.sma", Bytes: []byte(`#pragma semicolon 1
new Present;
#if defined(Present)
new a;
#endif
#define LIMIT 7
#if LIMIT == 7
new b;
#endif
`)}
	m := Analyze(src, Options{EvaluateConditions: true, ConditionInputs: ConditionInputs{
		Constants: map[string]int32{"LIMIT": 2},
	}})
	if len(m.Conditions) != 2 || m.Conditions[0].Decision != ConditionUnknown ||
		m.Conditions[1].Decision != ConditionTrue || m.Conditions[1].Reads[0].Evidence != EvidenceMacro {
		t.Fatalf("wrong precedence or opt-in behavior: %+v", m.Conditions)
	}
}
