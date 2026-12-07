package pawnlint

import (
	"bytes"
	"sort"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

type forwardingProof struct {
	words []string
	slots formatSlots
}

var forwardToBuffer = forwardingProof{
	[]string{"stock", "$name", "(", "$out", "[", "]", ",", "$size", ",",
		"const", "$pattern", "[", "]", ",", "any", ":", "...", ")", "{", "return",
		"vformat", "(", "$out", ",", "$size", ",", "$pattern", ",", "4", ")", ";", "}"},
	formatSlots{firstFormat: 2, firstArgument: 3},
}

var forwardingProofs = [...]forwardingProof{
	forwardToBuffer,
	bufferedLogProof([]string{"sizeof", "(", "$out", ")", "-", "1"}, nil),
	bufferedLogProof([]string{"sizeof", "(", "$out", ")", "-", "1"}, []string{"return"}),
	bufferedLogProof([]string{"charsmax", "(", "$out", ")"}, nil),
	bufferedLogProof([]string{"charsmax", "(", "$out", ")"}, []string{"return"}),
}

func bufferedLogProof(capacity, afterFormat []string) forwardingProof {
	words := []string{"stock", "$name", "(", "const", "$pattern", "[", "]", ",", "any", ":", "...", ")", "{",
		"@storage", "$out", "[", "@cells", "]", ";", "vformat", "(", "$out", ","}
	words = append(words, capacity...)
	words = append(words, ",", "$pattern", ",", "2", ")", ";")
	words = append(words, afterFormat...)
	words = append(words, "@logger", "(", "\"%s\"", ",", "$out", ")", ";", "}")
	return forwardingProof{words, formatSlots{firstFormat: 0, firstArgument: 1}}
}

// Match only straight-through bodies: either a direct output adapter, or
// a local buffer formatted unconditionally before being sent to a stock logger.
// The verified reference must point to the pinned string.inc native, whose
// fourth operand is an index in the caller's one-based argument vector.
func (c *Context) verifiedFormatForwarders(a *pawn.Analysis) map[syntax.Span]formatSlots {
	if !bytes.Contains(c.Tree.Lexed.Source, []byte("vformat")) {
		return nil
	}
	var nativeRefs, logRefs, charsmaxRefs map[syntax.Span]bool
	for _, r := range a.References {
		if r.Location.File != 1 || r.Namespace != pawn.ValueName || r.Guard != 0 {
			continue
		}
		span := syntax.Span(r.Location.Span)
		if r.Name == "charsmax" && len(r.MacroCandidates) == 1 && r.MacroCandidates[0] > 0 {
			m := a.Macros[r.MacroCandidates[0]-1]
			if m.Patterned && m.Guard == 0 && m.Location.File > 1 &&
				a.Files[m.Location.File-1].Source.Name == "string_const.inc" {
				if charsmaxRefs == nil {
					charsmaxRefs = make(map[syntax.Span]bool)
				}
				charsmaxRefs[span] = true
			}
		}
		var expected string
		switch r.Name {
		case "vformat":
			expected = "string.inc"
		case "server_print", "log_amx", "log_message":
			expected = "amxmodx.inc"
		default:
			continue
		}
		if r.Status != pawn.Resolved || len(r.Candidates) != 1 ||
			r.MacroStatus != pawn.Unresolved || len(r.MacroCandidates) != 0 {
			continue
		}
		s, _ := a.Declaration(r.Candidates[0])
		if s.Kind != pawn.Native || s.Guard != 0 || s.Location.File < 2 ||
			a.Files[s.Location.File-1].Source.Name != expected {
			continue
		}
		if r.Name == "vformat" {
			if nativeRefs == nil {
				nativeRefs = make(map[syntax.Span]bool)
			}
			nativeRefs[span] = true
		} else {
			if logRefs == nil {
				logRefs = make(map[syntax.Span]bool)
			}
			logRefs[span] = true
		}
	}
	if len(nativeRefs) == 0 {
		return nil
	}

	found := make(map[syntax.Span]formatSlots)
	items := c.Tree.Lexed.Items
	for _, node := range c.Tree.Root.Children {
		if node.Kind != syntax.FunctionNode || !c.Definite(node.Span) {
			continue
		}
		start := sort.Search(len(items), func(i int) bool { return items[i].Start >= node.Start })
		var tokens [48]syntax.Item
		var implicitEnds [3]int
		ends, ok := forwardingImplicitEnds(node, implicitEnds[:0])
		if !ok {
			continue
		}
		count := 0
		for _, t := range items[start:] {
			if t.Start >= node.End {
				break
			}
			if t.Kind.IsTrivia() {
				continue
			}
			if len(ends) != 0 && ends[0] <= t.Start {
				if count >= len(tokens) {
					count++
					break
				}
				pos := ends[0]
				tokens[count] = syntax.Item{Span: syntax.Span{Start: pos, End: pos}}
				ends = ends[1:]
				count++
			}
			if count >= len(tokens) {
				count++
				break
			}
			tokens[count] = t
			count++
		}
		if len(ends) != 0 || count < 2 || count > len(tokens) || c.sourceWord(tokens[0]) != "stock" {
			continue
		}
		for _, proof := range forwardingProofs {
			if c.matchForwarder(tokens[:count], proof.words, nativeRefs, logRefs, charsmaxRefs) {
				found[tokens[1].Span] = proof.slots
				break
			}
		}
	}
	return found
}

// Normalize only implicit terminators recognized by the raw parser at the
// end of a top-level body statement. Do not equate arbitrary line breaks
// with semicolons or look inside guarded or nested statements.
func forwardingImplicitEnds(node *syntax.Node, ends []int) ([]int, bool) {
	for _, body := range node.Children {
		if body.Kind != syntax.BlockNode {
			continue
		}
		statements := 0
		for _, stmt := range body.Children {
			switch stmt.Kind {
			case syntax.TokenNode:
				continue
			case syntax.VariableNode, syntax.StatementNode, syntax.JumpNode:
				statements++
				if statements > cap(ends) {
					return nil, false
				}
			default:
				return nil, false
			}
			for _, part := range stmt.Children {
				if part.Kind != syntax.ImplicitEndNode {
					continue
				}
				if len(ends) == cap(ends) {
					return nil, false
				}
				ends = append(ends, part.Start)
			}
		}
	}
	return ends, true
}

func (c *Context) matchForwarder(tokens []syntax.Item, words []string, nativeRefs, logRefs, charsmaxRefs map[syntax.Span]bool) bool {
	if len(tokens) != len(words) {
		return false
	}
	captures := map[string]string{}
	for i, word := range words {
		t := tokens[i]
		if t.Start == t.End {
			if word != ";" {
				return false
			}
			continue
		}
		got := c.sourceWord(t)
		switch word {
		case "vformat":
			if got != word || !nativeRefs[t.Span] {
				return false
			}
		case "charsmax":
			if got != word || !charsmaxRefs[t.Span] {
				return false
			}
		case "@logger":
			if !logRefs[t.Span] {
				return false
			}
		case "@storage":
			if got != "new" && got != "static" {
				return false
			}
		case "@cells":
			if t.Kind != syntax.Integer {
				return false
			}
		default:
			if word[0] != '$' {
				if got != word {
					return false
				}
				continue
			}
			if t.Kind != syntax.Identifier {
				return false
			}
			if prev := captures[word]; prev != "" {
				if got != prev {
					return false
				}
				continue
			}
			for _, prev := range captures {
				if got == prev {
					return false
				}
			}
			captures[word] = got
		}
	}
	return true
}
