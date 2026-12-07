package pawnlint

import (
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

type callbackSelector struct {
	native       string
	header       string
	arity        int
	maxArguments int
}

// Ham routes these selectors through the hook_native.cpp table into the
// corresponding hook_create.cpp factories. Fakemeta arities are generated.
var stockCallbackSelector = map[string]callbackSelector{
	"Ham_Spawn":  {"RegisterHam", "ham_const.inc", 1, 5},
	"Ham_Think":  {"RegisterHam", "ham_const.inc", 1, 5},
	"Ham_Touch":  {"RegisterHam", "ham_const.inc", 2, 5},
	"Ham_Killed": {"RegisterHam", "ham_const.inc", 3, 5},
}

func (c *Context) stockCallbackSelectors() map[syntax.Span]callbackSelector {
	model := c.language.stockSymbols
	selectors := make(map[syntax.Span]callbackSelector)
	for _, ref := range model.References {
		spec, known := stockCallbackSelector[ref.Name]
		if arity, ok := stockFakemetaArities[ref.Name]; ok {
			spec, known = callbackSelector{"register_forward", "fakemeta_const.inc", arity, 3}, true
		}
		if !known || ref.Location.File != 1 || ref.Guard != 0 ||
			ref.Namespace != pawn.ValueName || ref.Status != pawn.Resolved || len(ref.Candidates) != 1 ||
			ref.MacroStatus != pawn.Unresolved || len(ref.MacroCandidates) != 0 {
			continue
		}
		s, _ := model.Declaration(ref.Candidates[0])
		if s.Kind == pawn.EnumMember && s.Guard == 0 && s.Location.File > 1 &&
			model.Files[s.Location.File-1].Source.Name == spec.header {
			selectors[syntax.Span(ref.Location.Span)] = spec
		}
	}
	return selectors
}
