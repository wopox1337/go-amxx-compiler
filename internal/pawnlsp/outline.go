package pawnlsp

import (
	"slices"

	"github.com/wopox1337/go-amxx-compiler/pawn"
)

const (
	maxDocumentSymbols = 256

	symbolEnum       = 10
	symbolFunction   = 12
	symbolVariable   = 13
	symbolConstant   = 14
	symbolEnumMember = 22
)

type documentSymbol struct {
	Name           string           `json:"name"`
	Detail         string           `json:"detail,omitempty"`
	Kind           int              `json:"kind"`
	Range          documentRange    `json:"range"`
	SelectionRange documentRange    `json:"selectionRange"`
	Children       []documentSymbol `json:"children,omitempty"`
}

type symbolInformation struct {
	Name          string     `json:"name"`
	Kind          int        `json:"kind"`
	Location      definition `json:"location"`
	ContainerName string     `json:"containerName,omitempty"`
}

type outlineEntry struct {
	name, detail    string
	kind            int
	whole, nameSpan pawn.Span
	parent          int // index of a named enum, or -1
}

func (s *server) documentSymbols(m message) *response {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
	}
	if !object(m.Params, &p) || !validURI(p.TextDocument.URI) {
		return fail(m.ID, -32602, "Expected a document URI")
	}
	uri := p.TextDocument.URI
	doc := s.docs[uri]
	source := doc.text
	var entries []outlineEntry
	if source != "" && len(source) <= maxNavigationBytes {
		entries = outlineEntries(source)
	}
	outline := make([]documentSymbol, 0, len(entries))
	flat := make([]symbolInformation, 0, len(entries))
	positions := outlinePositions(source, entries)
	parents := make(map[int]int)
	for i, entry := range entries {
		selection, okName := outlineRange(positions, entry.nameSpan)
		whole, okWhole := outlineRange(positions, entry.whole)
		if !okName || !okWhole {
			continue
		}
		kind := s.outlineKind(entry.kind)
		if s.hierarchicalSymbols {
			sym := documentSymbol{Name: entry.name, Detail: entry.detail, Kind: kind, Range: whole, SelectionRange: selection}
			if parent, ok := parents[entry.parent]; ok {
				outline[parent].Children = append(outline[parent].Children, sym)
				continue
			}
			parents[i] = len(outline)
			outline = append(outline, sym)
		} else {
			info := symbolInformation{Name: entry.name, Kind: kind, Location: definition{URI: uri, Range: selection}}
			if entry.parent >= 0 {
				info.ContainerName = entries[entry.parent].name
			}
			flat = append(flat, info)
		}
	}
	if s.hierarchicalSymbols {
		return ok(m.ID, outline)
	}
	return ok(m.ID, flat)
}

func (s *server) outlineKind(kind int) int {
	// Without a value set, LSP clients understand the original 1..18
	// kinds only. Prefer Constant for enum members on those clients.
	if !s.customSymbolKinds {
		if kind == symbolEnumMember {
			return symbolConstant
		}
		return kind
	}
	for _, candidate := range []int{kind, symbolConstant, symbolVariable, symbolFunction} {
		if s.knownSymbolKinds[candidate] {
			return candidate
		}
	}
	// The protocol requires clients to handle any unrecognized kind.
	return kind
}

func outlineEntries(source string) []outlineEntry {
	a := pawn.Analyze(pawn.Source{Name: "buffer.sma", Text: source}, pawn.Options{})
	f := a.Files[0]
	if f.AST == nil || len(f.Diagnostics) != 0 || !closedNavigationSource(f.Directives, source) {
		return nil
	}
	var out []outlineEntry
	appendSymbol := func(id pawn.SymbolID, want pawn.SymbolKind, kind int, detail string, whole pawn.Location, parent int) int {
		if len(out) >= maxDocumentSymbols || whole.File != 1 {
			return -1
		}
		s, ok := a.Declaration(id)
		if !ok || s.Kind != want || s.Location.File != 1 || s.Guard != 0 ||
			s.Scope <= 0 || int(s.Scope) > len(a.Scopes) || a.Scopes[s.Scope-1].Kind != pawn.FileScope ||
			s.Name == "" || len(s.Name) > 256 || s.Location.Start < whole.Start || s.Location.End > whole.End {
			return -1
		}
		spelling, ok := a.SourceText(s.Location)
		if !ok || spelling != s.Name || !outlineIdentifier(f.Tokens, s.Location.Span) {
			return -1
		}
		out = append(out, outlineEntry{
			name: s.Name, detail: detail, kind: kind, whole: whole.Span, nameSpan: s.Location.Span, parent: parent,
		})
		return len(out) - 1
	}
	for _, n := range f.AST.Children {
		if len(out) >= maxDocumentSymbols {
			break
		}
		if n.Guard != 0 || n.Location.File != 1 {
			continue
		}
		switch n.Kind {
		case pawn.NodeFunction:
			for _, id := range n.Symbols {
				for _, spec := range []struct {
					kind   pawn.SymbolKind
					detail string
				}{{pawn.Function, ""}, {pawn.Forward, "forward"}, {pawn.Native, "native"}} {
					if appendSymbol(id, spec.kind, symbolFunction, spec.detail, n.Location, -1) >= 0 {
						break
					}
				}
			}
		case pawn.NodeVariable:
			for _, child := range n.Children {
				span := child.Location
				if len(n.Children) == 1 {
					span = n.Location
				}
				for _, id := range child.Symbols {
					if appendSymbol(id, pawn.Variable, symbolVariable, "", span, -1) < 0 {
						appendSymbol(id, pawn.Constant, symbolConstant, "", span, -1)
					}
				}
			}
		case pawn.NodeEnum:
			group := -1
			for _, id := range n.Symbols {
				group = appendSymbol(id, pawn.Tag, symbolEnum, "", n.Location, -1)
				if group >= 0 {
					break
				}
			}
			for _, id := range n.Symbols {
				s, ok := a.Declaration(id)
				if ok && (group < 0 || s.Location.Span != out[group].nameSpan) {
					appendSymbol(id, pawn.Constant, symbolConstant, "enum size", n.Location, -1)
				}
			}
			for _, child := range n.Children {
				for _, id := range child.Symbols {
					appendSymbol(id, pawn.EnumMember, symbolEnumMember, "", child.Location, group)
				}
			}
		}
	}
	return out
}

func outlineIdentifier(tokens []pawn.Token, span pawn.Span) bool {
	i, _ := slices.BinarySearchFunc(tokens, span.Start, func(t pawn.Token, start int) int {
		return t.Start - start
	})
	return i < len(tokens) && tokens[i].Span == span && tokens[i].Kind == pawn.TokenIdentifier &&
		tokens[i].Flags&(pawn.TokenMalformed|pawn.TokenUncertain) == 0
}

func outlinePositions(source string, entries []outlineEntry) map[int]position {
	offsets := make([]int, 0, len(entries)*4)
	for _, e := range entries {
		offsets = append(offsets, e.whole.Start, e.whole.End, e.nameSpan.Start, e.nameSpan.End)
	}
	slices.Sort(offsets)
	positions := make(map[int]position, len(offsets))
	c := positionCursor{source: source}
	for _, offset := range slices.Compact(offsets) {
		if c.advance(offset) {
			positions[offset] = c.pos
		}
	}
	return positions
}

func outlineRange(positions map[int]position, span pawn.Span) (documentRange, bool) {
	start, startOK := positions[span.Start]
	end, endOK := positions[span.End]
	return documentRange{start, end}, startOK && endOK && span.Start < span.End
}
