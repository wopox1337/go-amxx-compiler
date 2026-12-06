package semantic

import "github.com/wopox1337/go-amxx-compiler/internal/syntax"

// ConditionInputs supplies optional evidence for file-scope conditions.
// None of these facts imply a valid compilation.
type ConditionInputs struct {
	// Constants contains the invocation's numeric compiler symbols, such
	// as compiler.Request.Defines (CLI NAME=value), not text macros.
	Constants map[string]int32
	// Absent is an explicit caller guarantee that the compiler symbol is
	// absent at these query sites, including across compiler passes. It is
	// not inferred from missing raw declarations. Pending macro or source
	// evidence still takes precedence.
	Absent map[string]bool
	// EarlierGlobals enables evidence from the verified plain source
	// declarations new NAME; and const NAME = nonnegativeDecimal;.
	EarlierGlobals bool
}

type ConditionEvidence string

const (
	EvidenceMacro          ConditionEvidence = "macro"
	EvidenceCallerConstant ConditionEvidence = "caller-constant"
	EvidenceCallerAbsent   ConditionEvidence = "caller-absent"
	EvidenceEarlierGlobal  ConditionEvidence = "earlier-global"
)

type globalEvidence struct {
	isConstant bool
	value      int32
}

func (b *builder) observeGlobal(n *Node) {
	if !b.opts.EvaluateConditions || !b.opts.ConditionInputs.EarlierGlobals ||
		b.Scopes[n.Scope-1].Kind != FileScope || b.activity(n.Guard) != ActivityActive ||
		len(n.Children) != 1 || len(n.Children[0].Symbols) != 1 {
		return
	}
	loc := n.Location
	if loc.End-loc.Start > 256 {
		return
	}
	raw := b.Files[loc.File-1].Bytes[loc.Start:loc.End]
	var words []lexeme
	for _, item := range syntax.Lex("", raw, syntax.Options{}).Items {
		if item.Kind == syntax.EOF {
			break
		}
		if item.Kind == syntax.Whitespace {
			continue
		}
		if item.Kind.IsTrivia() || item.Flags&syntax.Malformed != 0 {
			return
		}
		words = append(words, lexeme{string(raw[item.Start:item.End]), item})
	}
	if len(words) != 3 && len(words) != 5 {
		return
	}
	if words[len(words)-1].text != ";" || words[1].item.Kind != syntax.Identifier || !isSimpleConditionName(words[1].text) {
		return
	}
	id := n.Children[0].Symbols[0]
	s := b.Symbols[id-1]
	if s.Name != words[1].text {
		return
	}
	var proof globalEvidence
	switch {
	case len(words) == 3 && words[0].text == "new" && s.Kind == Variable:
	case len(words) == 5 && words[0].text == "const" && s.Kind == Constant && words[2].text == "=" && words[3].item.Kind == syntax.Integer:
		for _, c := range words[3].text {
			if c < '0' || c > '9' {
				return
			}
		}
		v, ok := cellInteger(words[3])
		if !ok {
			return
		}
		proof = globalEvidence{isConstant: true, value: v}
	default:
		return
	}
	for _, word := range words[:2] {
		_, status := b.lookupMacroMode(Reference{Name: word.text, Scope: n.Scope, Guard: n.Guard}, b.order+1, true)
		if status != Unresolved {
			return
		}
	}
	if b.verifiedGlobals == nil {
		b.verifiedGlobals = make(map[SymbolID]globalEvidence)
	}
	b.verifiedGlobals[id] = proof
}

func isSimpleConditionName(s string) bool {
	if len(s) == 0 || digitByte(s[0]) || s == "_" {
		return false
	}
	for i := range s {
		if !wordByte(s[i]) {
			return false
		}
	}
	return true
}

// readSymbol is consulted only after proving the name is not a text macro.
func (e *conditionExpr) readSymbol(w lexeme, defined bool) (int32, bool) {
	if e.scope != 1 || !isSimpleConditionName(w.text) {
		return 0, false
	}
	r := &e.record.Reads[len(e.record.Reads)-1]
	var ids []SymbolID
	for _, id := range e.declarations[bindingKey{e.scope, ValueName, w.text}] {
		s := e.Symbols[id-1]
		if !e.visible(e.guard, s.Guard) || s.Static && s.Location.File != e.file {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		// Earlier raw declaration candidates can refute an absence claim.
		// Avoid guessing which duplicate, conditional or unsupported one
		// the compiler will accept.
		if len(ids) != 1 {
			return 0, false
		}
		id := ids[0]
		s := e.Symbols[id-1]
		known, ok := e.verifiedGlobals[id]
		if !ok || !e.contained(e.guard, s.Guard) {
			return 0, false
		}
		if !defined && !known.isConstant {
			return 0, false
		}
		r.Symbol, r.Evidence, r.Status = id, EvidenceEarlierGlobal, Resolved
		if defined {
			return 1, true
		}
		return known.value, true
	}
	if value, ok := e.opts.ConditionInputs.Constants[w.text]; ok {
		r.Evidence, r.Status = EvidenceCallerConstant, Resolved
		if defined {
			return 1, true
		}
		return value, true
	}
	if defined && e.opts.ConditionInputs.Absent[w.text] && !isBuiltinValue(w.text) {
		r.Evidence, r.Status = EvidenceCallerAbsent, Resolved
		return 0, true
	}
	return 0, false
}
