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

func (c *Context) stockCallbackSelectors() map[syntax.Span]callbackSelector {
	model := c.language.stockSymbols
	selectors := make(map[syntax.Span]callbackSelector)
	for _, ref := range model.References {
		var spec callbackSelector
		if arity, ok := stockFakemetaArities[ref.Name]; ok {
			spec = callbackSelector{"register_forward", "fakemeta_const.inc", arity, 3}
		} else if arity, ok := stockHamArities[ref.Name]; ok {
			spec = callbackSelector{"RegisterHam", "ham_const.inc", arity, 5}
		} else {
			continue
		}
		if ref.Location.File != 1 || ref.Guard != 0 ||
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
