package pawnlint

import (
	"bytes"
	"sort"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// A source-proven forwarding wrapper needs neither a linter marker nor
// a naming convention. Do not infer this contract from variadics alone.
// Only validate the straight-through stock adapter:
//
//	stock name(output[], size, const pattern[], any:...) {
//	    return vformat(output, size, pattern, 4);
//	}
//
// AMXX 1.10.0.5490 string.cpp vformat reads index 4 in the caller's
// one-based argument vector. The verified reference has to point to
// that native in string.inc, not another declaration with that name.
func (c *Context) verifiedFormatForwarders(a *pawn.Analysis) map[syntax.Span]formatSlots {
	if !bytes.Contains(c.Tree.Lexed.Source, []byte("vformat")) {
		return nil
	}
	var nativeRefs map[syntax.Span]bool
	for _, r := range a.References {
		if r.Name != "vformat" || r.Location.File != 1 || r.Namespace != pawn.ValueName ||
			r.Guard != 0 || r.Status != pawn.Resolved || len(r.Candidates) != 1 ||
			r.MacroStatus != pawn.Unresolved || len(r.MacroCandidates) != 0 {
			continue
		}
		s, _ := a.Declaration(r.Candidates[0])
		if s.Kind == pawn.Native && s.Guard == 0 && s.Location.File > 1 &&
			a.Files[s.Location.File-1].Source.Name == "string.inc" {
			if nativeRefs == nil {
				nativeRefs = make(map[syntax.Span]bool)
			}
			nativeRefs[syntax.Span(r.Location.Span)] = true
		}
	}
	if len(nativeRefs) == 0 {
		return nil
	}

	// The placeholders identify four distinct identifiers
	// (wrapper, output, size, pattern) and match each forwarded name
	// exactly where it is used. All other tokens are fixed.
	pattern := [...]string{"stock", "$name", "(", "$out", "[", "]", ",", "$size", ",",
		"const", "$pattern", "[", "]", ",", "any", ":", "...", ")", "{", "return",
		"vformat", "(", "$out", ",", "$size", ",", "$pattern", ",", "4", ")", ";", "}"}
	found := make(map[syntax.Span]formatSlots)
	items := c.Tree.Lexed.Items
	for _, node := range c.Tree.Root.Children {
		if node.Kind != syntax.FunctionNode || !c.Definite(node.Span) {
			continue
		}
		start := sort.Search(len(items), func(i int) bool { return items[i].Start >= node.Start })
		var tokens [len(pattern)]syntax.Item
		count := 0
		for _, t := range items[start:] {
			if t.Start >= node.End {
				break
			}
			if t.Kind.IsTrivia() {
				continue
			}
			if count >= len(tokens) {
				count++
				break
			}
			tokens[count] = t
			count++
		}
		if count != len(pattern) {
			continue
		}
		captures := map[string]string{}
		valid := true
		for i, word := range pattern {
			got := c.sourceWord(tokens[i])
			if word[0] != '$' {
				valid = got == word && (word != "vformat" || nativeRefs[tokens[i].Span])
			} else if prev := captures[word]; prev != "" {
				valid = tokens[i].Kind == syntax.Identifier && got == prev
			} else {
				valid = tokens[i].Kind == syntax.Identifier
				for _, prev := range captures {
					valid = valid && got != prev
				}
				captures[word] = got
			}
			if !valid {
				break
			}
		}
		if valid {
			found[tokens[1].Span] = formatSlots{firstFormat: 2, firstArgument: 3}
		}
	}
	return found
}
