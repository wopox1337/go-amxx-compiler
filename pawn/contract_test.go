package pawn_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/pawn"
)

func ExampleAnalyze() {
	index := pawn.Analyze(pawn.Source{Name: "plugin.sma", Text: "#include \"helper.inc\"\npublic run() { return twice(FLAG); }"},
		pawn.Options{TraceMacroExpansions: true, ResolveInclude: func(req pawn.IncludeRequest) (pawn.Source, bool) {
			return pawn.Source{Name: "sdk/helper.inc", Text: "#define FLAG 5\nstock twice(value) { return value + value; }"},
				req.Path == "helper.inc"
		}})
	for _, r := range index.References {
		switch {
		case r.Name == "twice" && r.Status == pawn.Resolved:
			s, _ := index.Declaration(r.Candidates[0])
			name, _ := index.SourceText(s.Location)
			fmt.Println(index.Files[s.Location.File-1].Source.Name, name)
		case r.Name == "FLAG":
			text, ok := index.ExpandedText(r.Expansion)
			fmt.Println(text, ok)
		}
	}
	// Output:
	// sdk/helper.inc twice
	// 5 true
}

func TestLosslessPublicSyntax(t *testing.T) {
	src := pawn.Source{Name: "broken.sma", Text: "\xef\xbb\xbf// comment\r\nnew x = \xff"}
	m := pawn.Analyze(src, pawn.Options{})
	f := m.Files[0]
	if f.Source != src || f.Syntax.Kind != pawn.NodeFile || f.AST.Kind != pawn.NodeFile ||
		f.Tokens[0].Kind != pawn.TokenBOM || f.Tokens[len(f.Tokens)-1].Kind != pawn.TokenEOF ||
		!reflect.DeepEqual(f.LineStarts, []int{0, 15}) {
		t.Fatalf("unexpected source snapshot: %+v", f)
	}
	var recovered strings.Builder
	var next int
	var walk func(*pawn.SyntaxNode)
	walk = func(n *pawn.SyntaxNode) {
		if n.Kind == pawn.NodeToken {
			if n.Token != next || f.Tokens[next].Span != n.Span {
				t.Fatalf("bad token leaf %+v", n)
			}
			text, ok := m.SourceText(pawn.Location{File: 1, Span: n.Span})
			if !ok {
				t.Fatalf("invalid token range %+v", n)
			}
			next++
			recovered.WriteString(text)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(f.Syntax)
	if next != len(f.Tokens) || recovered.String() != src.Text || len(f.Diagnostics) == 0 {
		t.Fatalf("snapshot did not preserve source: %q, %d tokens, %+v", recovered.String(), next, f.Diagnostics)
	}
	if _, ok := m.SourceText(pawn.Location{File: 1, Span: pawn.Span{Start: -1}}); ok {
		t.Fatal("accepted negative start")
	}
}

func navigationSource() (pawn.Source, pawn.Options) {
	src := pawn.Source{Name: "plugin.sma", Text: `#pragma semicolon 1
#if 0
#include "must-not-resolve.inc"
#else
#include <api>
#endif
#if defined(LIMIT) && LIMIT == CLI_VALUE && !defined(ABSENT_API)
public run() {
    new Slot:slot = FirstSlot;
    return repeat(slot);
}
#endif
`}
	opts := pawn.Options{EvaluateConditions: true, TraceMacroExpansions: true,
		ConditionInputs: pawn.ConditionInputs{Constants: map[string]int32{"CLI_VALUE": 2}, Absent: map[string]bool{"ABSENT_API": true}},
		ResolveInclude: func(req pawn.IncludeRequest) (pawn.Source, bool) {
			return pawn.Source{Name: "sdk/api.inc", Text: "#define LIMIT 2\n#define repeat(%0) ((%0)+(%0))\nenum Slot:SlotCount { FirstSlot };\n"},
				req.Path == "api" && req.From == "plugin.sma" && !req.LocalSearch
		}}
	return src, opts
}

func TestPublicSemanticNavigation(t *testing.T) {
	src, opts := navigationSource()
	m := pawn.Analyze(src, opts)
	if len(m.Includes) != 2 || len(m.Files) != 2 || m.Includes[0].Status != pawn.IncludeInactive ||
		m.Includes[1].Status != pawn.IncludeLoaded || m.Files[1].IncludedBy != 2 {
		t.Fatalf("lost include provenance: %+v", m.Includes)
	}
	if len(m.Conditions) != 2 || m.Conditions[1].Decision != pawn.ConditionTrue || len(m.Guards) != 3 || m.Guards[2].Activity != pawn.ActivityActive {
		t.Fatalf("bad branch selection: %+v", m.Conditions)
	}
	reads := m.Conditions[1].Reads
	if len(reads) != 4 || reads[0].Evidence != pawn.EvidenceMacro || reads[2].Evidence != pawn.EvidenceCallerConstant ||
		reads[3].Evidence != pawn.EvidenceCallerAbsent {
		t.Fatalf("bad condition evidence: %+v", reads)
	}
	var tag, local, macro bool
	for _, r := range m.References {
		switch r.Name {
		case "Slot":
			tag = r.Namespace == pawn.TagName && r.Status == pawn.Resolved && r.Tag != 0 && m.Tags[r.Tag-1].Name == "Slot"
		case "slot":
			s, ok := m.Declaration(r.Candidates[0])
			local = ok && m.Scopes[s.Scope-1].Kind == pawn.FunctionScope
		case "repeat":
			text, ok := m.ExpandedText(r.Expansion)
			if !ok || text != "((slot)+(slot))" {
				t.Fatalf("wrong replacement %q", text)
			}
			e := m.Expansions[r.Expansion-1]
			if len(e.Frames) != 1 || m.Macros[e.Frames[0].Macro-1].Pattern.File != 2 {
				t.Fatalf("lost expansion origin %+v", e)
			}
			for _, p := range e.Pieces {
				if p.Placeholder.File != 0 {
					spelling, _ := m.SourceText(p.Placeholder)
					macro = macro || spelling == "%0" && p.Origin.File == 1 && p.Placeholder.File == 2
				}
			}
		}
	}
	if !tag || !local || !macro {
		t.Fatalf("missing facts: tag %t local %t macro %t", tag, local, macro)
	}
}
func TestDetachedSnapshots(t *testing.T) {
	src, opts := navigationSource()
	first := pawn.Analyze(src, opts)
	second := pawn.Analyze(src, opts)
	first.Files[0].Tokens[0].Kind = "changed"
	first.Files[0].Syntax.Children[0].Kind = "changed"
	first.Files[0].AST.Children[0].Kind = "changed"
	first.Conditions[1].Reads[0].Candidates[0] = 0
	first.Expansions[0].Frames[0].Arguments[0].Pieces[0].Origin.File = 0
	if third := pawn.Analyze(src, opts); !reflect.DeepEqual(second, third) {
		t.Fatal("mutability escaped the snapshot")
	}
}
func TestUnknownDoesNotExecuteIO(t *testing.T) {
	src := pawn.Source{Name: "demo.sma", Text: "#define STR(%0) #%0\npublic q() { return STR(hello); }\n#include \"missing.inc\"\npublic f() { return unknown_symbol(); }"}
	m := pawn.Analyze(src, pawn.Options{TraceMacroExpansions: true})
	if len(m.Files) != 1 || m.Includes[0].Status != pawn.IncludeUnavailable {
		t.Fatalf("include unexpectedly loaded: %+v", m.Includes)
	}
	if len(m.Expansions) != 1 || m.Expansions[0].Status != pawn.ExpansionUnknown || len(m.Expansions[0].Pieces) != 0 {
		t.Fatalf("unsupported macro produced claimed output: %+v", m.Expansions)
	}
	for _, r := range m.References {
		if r.Name == "unknown_symbol" && r.Status != pawn.Unknown {
			t.Fatalf("unresolved context presented as known: %+v", r)
		}
	}
}
