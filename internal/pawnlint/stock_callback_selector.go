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

// Match pinned SDK enum members only. Fakemeta forwards below have fixed
// FP signatures in forward.cpp. Ham routes these selectors through the
// hook_native.cpp table into the corresponding hook_create.cpp factories.
var stockCallbackSelector = map[string]callbackSelector{
	"FM_Spawn":            {"register_forward", "fakemeta_const.inc", 1, 3},
	"FM_Think":            {"register_forward", "fakemeta_const.inc", 1, 3},
	"FM_Use":              {"register_forward", "fakemeta_const.inc", 2, 3},
	"FM_Touch":            {"register_forward", "fakemeta_const.inc", 2, 3},
	"FM_ClientDisconnect": {"register_forward", "fakemeta_const.inc", 1, 3},
	"FM_StartFrame":       {"register_forward", "fakemeta_const.inc", 0, 3},
	"Ham_Spawn":           {"RegisterHam", "ham_const.inc", 1, 5},
	"Ham_Think":           {"RegisterHam", "ham_const.inc", 1, 5},
	"Ham_Touch":           {"RegisterHam", "ham_const.inc", 2, 5},
	"Ham_Killed":          {"RegisterHam", "ham_const.inc", 3, 5},
}

func (c *Context) stockCallbackSelectors() map[syntax.Span]callbackSelector {
	model := c.language.stockSymbols
	selectors := make(map[syntax.Span]callbackSelector)
	for _, ref := range model.References {
		spec, known := stockCallbackSelector[ref.Name]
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
