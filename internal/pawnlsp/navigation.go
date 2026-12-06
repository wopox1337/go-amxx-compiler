package pawnlsp

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/pawn"
)

const maxNavigationBytes = 64 << 10

type documentRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type definition struct {
	URI   string        `json:"uri"`
	Range documentRange `json:"range"`
}

type hover struct {
	Contents struct {
		Kind  string `json:"kind"`
		Value string `json:"value"`
	} `json:"contents"`
	Range documentRange `json:"range"`
}

func (s *server) navigate(m message) *response {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Position struct {
			Line      *int32 `json:"line"`
			Character *int32 `json:"character"`
		} `json:"position"`
	}
	if !object(m.Params, &p) || !validURI(p.TextDocument.URI) ||
		p.Position.Line == nil || p.Position.Character == nil ||
		*p.Position.Line < 0 || *p.Position.Character < 0 {
		return fail(m.ID, -32602, "Expected a document URI and nonnegative line and character")
	}
	uri := p.TextDocument.URI
	d, opened := s.docs[uri]
	if !opened || d.text == "" || len(d.text) > maxNavigationBytes {
		return ok(m.ID, nil)
	}
	offset, valid := byteOffset(d.text, position{int(*p.Position.Line), int(*p.Position.Character)})
	if !valid {
		return fail(m.ID, -32602, "Position is outside the document or splits a UTF-16 surrogate pair")
	}
	sym, site, kind, found := localSymbol(d.text, offset)
	if !found {
		return ok(m.ID, nil)
	}
	if m.Method == "textDocument/definition" {
		r, okRange := sourceRange(d.text, sym.Location.Span)
		if !okRange {
			return ok(m.ID, nil)
		}
		return ok(m.ID, definition{URI: uri, Range: r})
	}
	r, okRange := sourceRange(d.text, site)
	if !okRange {
		return ok(m.ID, nil)
	}
	h := hover{Range: r}
	h.Contents.Kind = "plaintext"
	h.Contents.Value = fmt.Sprintf("Pawn %s: %s", kind, sym.Name)
	return ok(m.ID, h)
}

func sourceRange(source string, span pawn.Span) (documentRange, bool) {
	c := positionCursor{source: source}
	if span.Start >= span.End || !c.advance(span.Start) {
		return documentRange{}, false
	}
	start := c.pos
	if !c.advance(span.End) {
		return documentRange{}, false
	}
	return documentRange{start, c.pos}, true
}

func localSymbol(source string, offset int) (pawn.Symbol, pawn.Span, string, bool) {
	a := pawn.Analyze(pawn.Source{Name: "buffer.sma", Text: source}, pawn.Options{})
	f := a.Files[0]
	if len(f.Diagnostics) != 0 || !closedNavigationSource(f.Directives, source) {
		return pawn.Symbol{}, pawn.Span{}, "", false
	}
	// Require the requested position to belong to a real identifier token.
	// Punctuation, trivia, and directive or recovered pseudo-identifiers do
	// not get a nearest-symbol fallback.
	want := func(t pawn.Token) bool { return t.End > offset }
	i := slices.IndexFunc(f.Tokens, want)
	if i < 0 || f.Tokens[i].Start > offset || f.Tokens[i].Kind != pawn.TokenIdentifier ||
		f.Tokens[i].Flags&(pawn.TokenMalformed|pawn.TokenUncertain) != 0 {
		return pawn.Symbol{}, pawn.Span{}, "", false
	}
	site := f.Tokens[i].Span
	var sym pawn.Symbol
	for _, r := range a.References {
		if r.Location.File != 1 || r.Location.Span != site {
			continue
		}
		if r.Namespace != pawn.ValueName || r.Guard != 0 || r.Status != pawn.Resolved ||
			r.MacroStatus != pawn.Unresolved || len(r.Candidates) != 1 {
			return pawn.Symbol{}, pawn.Span{}, "", false
		}
		candidate, ok := a.Declaration(r.Candidates[0])
		if !ok || sym.Name != "" || candidate.Name != r.Name {
			return pawn.Symbol{}, pawn.Span{}, "", false
		}
		sym = candidate
	}
	if sym.Name == "" {
		for _, d := range a.Symbols {
			if d.Location.File == 1 && d.Location.Span == site {
				if sym.Name != "" {
					return pawn.Symbol{}, pawn.Span{}, "", false
				}
				sym = d
			}
		}
	}
	kind := navigationKind(sym.Kind)
	spelling, ok := a.SourceText(sym.Location)
	if kind == "" || !ok || sym.Location.File != 1 || sym.Namespace != pawn.ValueName ||
		sym.Guard != 0 || spelling != sym.Name || len(sym.Name) > 256 {
		return pawn.Symbol{}, pawn.Span{}, "", false
	}
	return sym, site, kind, true
}

func navigationKind(kind pawn.SymbolKind) string {
	switch kind {
	case pawn.Variable:
		return "variable"
	case pawn.Constant:
		return "constant"
	case pawn.Parameter:
		return "parameter"
	case pawn.Function:
		return "function"
	case pawn.EnumMember:
		return "enum member"
	default:
		return ""
	}
}

// Without an explicit SDK or compiler invocation, only recognize directives
// that cannot inject declarations or replace names. Guarded symbols and uses
// are still excluded even when their spelling has one local candidate.
func closedNavigationSource(directives []pawn.Directive, source string) bool {
	for _, d := range directives {
		switch d.Name {
		case "if", "elseif", "else", "endif":
		case "pragma":
			_, tail, ok := strings.Cut(source[d.Start:d.End], "pragma")
			mode := strings.Fields(tail)
			if !ok || d.Continued || len(mode) == 0 {
				return false
			}
			switch mode[0] {
			case "semicolon", "rational", "ctrlchar", "tabsize":
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
}
