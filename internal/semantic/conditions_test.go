package semantic

import (
	"reflect"
	"testing"
)

func TestActiveConditionsAndDependencyLocations(t *testing.T) {
	root := sourceFile(t, "active-arms.sma")
	config := sourceFile(t, "active-config.inc")
	var requests []string
	m := Analyze(root, Options{EvaluateConditions: true, ResolveInclude: func(req IncludeRequest) (Source, bool) {
		requests = append(requests, req.Path)
		return config, req.Path == config.Name
	}})
	checkModel(t, m)
	if !reflect.DeepEqual(requests, []string{config.Name}) || len(m.Includes) != 2 || m.Includes[1].Status != IncludeInactive {
		t.Fatalf("inactive edge loaded: requests=%+v includes=%+v", requests, m.Includes)
	}
	var activities []Activity
	for _, g := range m.Guards {
		activities = append(activities, g.Activity)
	}
	if want := []Activity{ActivityInactive, ActivityActive, ActivityInactive, ActivityActive, ActivityInactive}; !reflect.DeepEqual(activities, want) {
		t.Fatalf("guard activities=%v, want %v", activities, want)
	}
	var decisions []ConditionDecision
	for _, c := range m.Conditions {
		decisions = append(decisions, c.Decision)
	}
	if want := []ConditionDecision{ConditionFalse, ConditionTrue, ConditionTrue}; !reflect.DeepEqual(decisions, want) {
		t.Fatalf("condition decisions=%v, want %v", decisions, want)
	}
	reads := m.Conditions[1].Reads
	if len(reads) != 4 || reads[0].Name != "MODE" || reads[1].Name != "WANT_MODE" ||
		!reads[2].DefinedTest || reads[2].Name != "FEATURE" || !reads[3].DefinedTest || reads[3].Name != "PATTERN" {
		t.Fatalf("wrong dependencies: %+v", reads)
	}
	for _, r := range reads {
		if raw(m, r.Location) != r.Name || len(r.Candidates) != 1 {
			t.Fatalf("unproven dependency %+v", r)
		}
	}
	if def := m.Macros[reads[1].Candidates[0]-1]; def.Location.File != 2 || raw(m, def.Replacement) != "0b10" {
		t.Fatalf("alias provenance must point to its included definition: %+v", def)
	}
	if name := refs(m, "compiler_selected", ValueName); len(name) != 1 || getSymbol(t, m, name[0]).Guard != 2 {
		t.Fatalf("active definition missing: %+v", name)
	}
}

func TestActiveConditionsConservativeFallback(t *testing.T) {
	src := Source{Name: "fallback.sma", Bytes: []byte(`#pragma semicolon 1
#define EXPR 1 | 0
#if defined(A_FUNCTION)
new a;
#elseif EXPR && 0
#include "deferred.inc"
#else
new b;
#endif
#define LEFT RIGHT
#define RIGHT LEFT
#if LEFT
new c;
#endif
#define Z 1
#undef Z
#if defined Z
new d;
#endif
#if 1
new e;
#elifbad
#elseif 1
#include "already-selected.inc"
#endif
#if 0
#include "never-call.inc"
#else
#include "read-me.inc"
#endif
`)}
	var paths []string
	m := Analyze(src, Options{EvaluateConditions: true, ResolveInclude: func(req IncludeRequest) (Source, bool) {
		paths = append(paths, req.Path)
		return Source{Name: req.Path}, true
	}})
	checkModel(t, m)
	if !reflect.DeepEqual(paths, []string{"read-me.inc"}) {
		t.Fatalf("unexpected include resolution: %v", paths)
	}
	var decisions []ConditionDecision
	for _, c := range m.Conditions {
		decisions = append(decisions, c.Decision)
	}
	if want := []ConditionDecision{ConditionUnknown, ConditionUnknown, ConditionUnknown, ConditionUnknown, ConditionTrue, ConditionSkipped, ConditionFalse}; !reflect.DeepEqual(decisions, want) {
		t.Fatalf("decisions=%v, want %v", decisions, want)
	}
	if m.Includes[0].Status != IncludeDeferred {
		t.Fatalf("unknown include must remain unresolved: %+v", m.Includes[0])
	}
	if m.Includes[1].Status != IncludeInactive {
		t.Fatalf("selected earlier arm must skip rest: %+v", m.Includes[1])
	}
}

func TestActiveConditionsUnknownInputsAndMalformedControl(t *testing.T) {
	src := Source{Name: "bad.sma", Bytes: []byte(`#define COVERED 1
#include <missing>
#if COVERED
new a;
#endif
#if 1
new b;
#else
#elseif 0
new c;
#endif
#endinput
#if 1
new d;
#endif
`)}
	m := Analyze(src, Options{EvaluateConditions: true})
	var got []ConditionDecision
	for _, c := range m.Conditions {
		got = append(got, c.Decision)
	}
	if want := []ConditionDecision{ConditionUnknown, ConditionUnknown, ConditionUnknown, ConditionUnknown}; !reflect.DeepEqual(got, want) {
		t.Fatalf("unsafe flow decisions: %v", got)
	}
}

func TestEndinputUncertaintyDoesNotEscapeInclude(t *testing.T) {
	root := Source{Name: "root.sma", Bytes: []byte(`#include <guarded>
#if UNSHOWN
new a;
#endif
#if 1
new b;
#endif
`)}
	m := Analyze(root, Options{EvaluateConditions: true, ResolveInclude: func(req IncludeRequest) (Source, bool) {
		return Source{Name: req.Path, Bytes: []byte("#endinput\n#define UNSHOWN 1\n")}, true
	}})
	if len(m.Conditions) != 2 || m.Conditions[0].Decision != ConditionUnknown || m.Conditions[1].Decision != ConditionTrue {
		t.Fatalf("local termination affected outside-file literal or invented a definition: %+v", m.Conditions)
	}
}

func FuzzActiveConditionEvidence(f *testing.F) {
	f.Add([]byte("defined(FLAG) && FLAG"))
	f.Add([]byte("A | B < 2 >= 0"))
	f.Add([]byte("1\n#else\n#if 0"))
	f.Add([]byte{0xff})
	f.Fuzz(func(t *testing.T, expr []byte) {
		if len(expr) > 2048 {
			t.Skip()
		}
		input := append([]byte("#define FLAG 1\n#if "), expr...)
		input = append(input, []byte("\nnew sample;\n#endif\n")...)
		m := Analyze(Source{Name: "condition.sma", Bytes: input}, Options{EvaluateConditions: true})
		checkModel(t, m)
		for _, c := range m.Conditions {
			if c.Guard <= 0 || int(c.Guard) > len(m.Guards) {
				t.Fatalf("bad condition guard: %+v", c)
			}
			for _, r := range c.Reads {
				if raw(m, r.Location) != r.Name {
					t.Fatalf("bad condition provenance: %+v", r)
				}
			}
		}
	})
}
