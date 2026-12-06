package pawnlsp

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

const quickFixKind = "quickfix"

// The revision distinguishes accepted snapshots within the session, even
// when a client reuses document versions after a close and reopen. It is
// an identity, not authorization; all edits are re-proved from server text.
type fixContext struct {
	Revision uint64 `json:"revision,string"`
	Version  int32  `json:"version"`
}

type inputPosition struct {
	Line      *int32 `json:"line"`
	Character *int32 `json:"character"`
}

type inputRange struct {
	Start inputPosition `json:"start"`
	End   inputPosition `json:"end"`
}

func (p inputPosition) position() (position, bool) {
	if p.Line == nil || p.Character == nil || *p.Line < 0 || *p.Character < 0 {
		return position{}, false
	}
	return position{int(*p.Line), int(*p.Character)}, true
}

func (r inputRange) validRange() (documentRange, bool) {
	start, validStart := r.Start.position()
	end, validEnd := r.End.position()
	return documentRange{start, end}, validStart && validEnd && comparePosition(start, end) <= 0
}

type versionedDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int32  `json:"version"`
}

type versionedDocumentEdit struct {
	TextDocument versionedDocumentIdentifier `json:"textDocument"`
	Edits        []textEdit                  `json:"edits"`
}

type codeAction struct {
	Title       string       `json:"title"`
	Kind        string       `json:"kind"`
	Diagnostics []diagnostic `json:"diagnostics"`
	Edit        struct {
		DocumentChanges []versionedDocumentEdit `json:"documentChanges"`
	} `json:"edit"`
}

func permitsQuickFix(kinds []string) bool {
	return slices.Contains(kinds, quickFixKind) || slices.Contains(kinds, "")
}

func comparePosition(a, b position) int {
	return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Character, b.Character))
}

func intersectsSelection(selection, target documentRange) bool {
	if selection.Start == selection.End {
		return comparePosition(target.Start, selection.Start) <= 0 && comparePosition(selection.Start, target.End) < 0
	}
	return comparePosition(selection.Start, target.End) < 0 && comparePosition(target.Start, selection.End) < 0
}

func (s *server) codeAction(m message) *response {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Range   inputRange `json:"range"`
		Context struct {
			// A client can combine diagnostics from multiple providers.
			// Parse each one independently, skipping unrelated encodings.
			Diagnostics []json.RawMessage `json:"diagnostics"`
			Only        []string          `json:"only"`
		} `json:"context"`
	}
	if !object(m.Params, &p) || !validURI(p.TextDocument.URI) {
		return fail(m.ID, -32602, "Expected a document URI and a code action range")
	}
	rng, rangeOK := p.Range.validRange()
	if !rangeOK {
		return fail(m.ID, -32602, "Invalid code action range")
	}
	empty := []codeAction{}
	uri := p.TextDocument.URI
	d, okDoc := s.docs[uri]
	if !okDoc || len(d.fixDiagnostics) == 0 || len(p.Context.Diagnostics) > maxPublishedDiagnostics ||
		len(p.Context.Only) != 0 && !permitsQuickFix(p.Context.Only) {
		return ok(m.ID, empty)
	}
	start, startOK := byteOffset(d.text, rng.Start)
	end, endOK := byteOffset(d.text, rng.End)
	if !startOK || !endOK || end < start || len(d.text) > maxDiagnosticSourceBytes {
		return ok(m.ID, empty)
	}
	// Normalize clamped past-end columns using the same snapshot used
	// by diagnostics and navigation.
	c := positionCursor{source: d.text}
	if !c.advance(start) {
		return ok(m.ID, empty)
	}
	rng.Start = c.pos
	if !c.advance(end) {
		return ok(m.ID, empty)
	}
	rng.End = c.pos

	var selected *diagnostic
	for _, raw := range p.Context.Diagnostics {
		var provided struct {
			Range  inputRange      `json:"range"`
			Code   pawnlint.RuleID `json:"code"`
			Source string          `json:"source"`
			Data   *struct {
				Revision uint64 `json:"revision,string"`
				Version  *int32 `json:"version"`
			} `json:"data"`
		}
		if !object(raw, &provided) || provided.Source != "pawnlint" || provided.Code != pawnlint.RepeatedTagCast ||
			provided.Data == nil || provided.Data.Version == nil ||
			provided.Data.Revision != d.revision || *provided.Data.Version != d.version {
			continue
		}
		site, valid := provided.Range.validRange()
		published, exists := d.fixDiagnostics[site]
		if !valid || !exists || !intersectsSelection(rng, site) {
			continue
		}
		if selected != nil && selected.Range != site {
			return ok(m.ID, empty) // A single, unambiguous diagnostic per action.
		}
		selected = &published
	}
	if selected == nil {
		return ok(m.ID, empty)
	}
	edits, err := s.lint.PlanSafeEdits(pawnlint.File{Path: diagnosticPath(uri), Source: []byte(d.text)})
	if err != nil {
		return ok(m.ID, empty)
	}
	// Match bytes before conversion to avoid scanning source per candidate.
	fixStart, startOK := byteOffset(d.text, selected.Range.Start)
	fixEnd, endOK := byteOffset(d.text, selected.Range.End)
	if !startOK || !endOK || !slices.Contains(edits, pawnlint.SafeEdit{Start: fixStart, End: fixEnd}) {
		return ok(m.ID, empty)
	}
	verified, valid := sourceRange(d.text, pawn.Span{Start: fixStart, End: fixEnd})
	if !valid || verified != selected.Range {
		return ok(m.ID, empty)
	}

	action := codeAction{Title: "Remove redundant Pawn tag cast", Kind: quickFixKind, Diagnostics: []diagnostic{*selected}}
	edit := textEdit{NewText: ""}
	edit.Range.Start, edit.Range.End = verified.Start, verified.End
	action.Edit.DocumentChanges = []versionedDocumentEdit{{
		TextDocument: versionedDocumentIdentifier{URI: uri, Version: d.version},
		Edits:        []textEdit{edit},
	}}
	return ok(m.ID, []codeAction{action})
}
