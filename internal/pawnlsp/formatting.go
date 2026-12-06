package pawnlsp

import (
	"unicode/utf8"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnfmt"
)

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type textEdit struct {
	Range struct {
		Start position `json:"start"`
		End   position `json:"end"`
	} `json:"range"`
	NewText string `json:"newText"`
}

func (s *server) format(m message) *response {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Options struct {
			TabSize      int   `json:"tabSize"`
			InsertSpaces *bool `json:"insertSpaces"`
		} `json:"options"`
	}
	if !object(m.Params, &p) || !validURI(p.TextDocument.URI) ||
		p.Options.InsertSpaces == nil || p.Options.TabSize < 1 || p.Options.TabSize > 16 {
		return fail(m.ID, -32602, "Expected a document URI, tabSize from 1 to 16, and insertSpaces")
	}
	d, opened := s.docs[p.TextDocument.URI]
	if !opened || d.text == "" {
		return ok(m.ID, []textEdit{})
	}
	opts := pawnfmt.Options{Indent: pawnfmt.Tabs, Width: p.Options.TabSize}
	if *p.Options.InsertSpaces {
		opts.Indent = pawnfmt.Spaces
	}
	formatted, err := pawnfmt.Format(p.TextDocument.URI, []byte(d.text), opts)
	if err != nil {
		return fail(m.ID, -32603, "Pawn formatting failed")
	}
	if len(formatted.Edits) > 8192 || len(formatted.Source) > maxMessageBytes {
		return fail(m.ID, -32603, "Pawn format result exceeds the editor limit")
	}
	edits := make([]textEdit, 0, len(formatted.Edits))
	c := positionCursor{source: d.text}
	for _, item := range formatted.Edits {
		var edit textEdit
		if !c.advance(item.Start) {
			return fail(m.ID, -32603, "Invalid Pawn format edit start")
		}
		edit.Range.Start = c.pos
		if !c.advance(item.End) {
			return fail(m.ID, -32603, "Invalid Pawn format edit end")
		}
		edit.Range.End = c.pos
		edit.NewText = item.Text
		edits = append(edits, edit)
	}
	return ok(m.ID, edits)
}

type positionCursor struct {
	source string
	offset int
	pos    position
}

// advance scans ordered UTF-8 byte positions once and converts them into the
// UTF-16 code unit positions required by LSP. It never counts CRLF twice.
func (c *positionCursor) advance(target int) bool {
	if target < c.offset || target > len(c.source) {
		return false
	}
	for c.offset < target {
		r, n := utf8.DecodeRuneInString(c.source[c.offset:])
		if r == '\r' && c.offset+1 < len(c.source) && c.source[c.offset+1] == '\n' {
			n++
		}
		if c.offset+n > target {
			return false
		}
		if r == '\r' || r == '\n' {
			c.pos.Line++
			c.pos.Character = 0
		} else {
			c.pos.Character++
			if r > 0xffff {
				c.pos.Character++
			}
		}
		c.offset += n
	}
	return true
}
