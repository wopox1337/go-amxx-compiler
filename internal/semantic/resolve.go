package semantic

import "sort"

func (b *builder) resolve() {
	tags := make(map[string]TagID)
	for i := range b.References {
		r := &b.References[i]
		r.Candidates, r.Status = b.lookup(*r, b.refOrder[i])
		if r.Namespace == TagName {
			id := tags[r.Name]
			if id == 0 {
				b.Tags = append(b.Tags, TagIdentity{Name: r.Name, Builtin: isBuiltinTag(r.Name)})
				id = TagID(len(b.Tags))
				tags[r.Name] = id
			}
			r.Tag = id
		}
		if r.Namespace == ValueName || r.Namespace == TagName || r.Namespace == PreprocessorName {
			r.MacroCandidates, r.MacroStatus = b.lookupMacro(*r, b.refOrder[i])
		}
		if b.opts.TraceMacroExpansions && r.Namespace == ValueName && len(r.MacroCandidates) > 0 &&
			len(b.Expansions) < maxExpansionSites && b.staticActivity(r.Guard) != ActivityInactive {
			b.Expansions = append(b.Expansions, b.traceMacro(ReferenceID(i+1), *r, b.refOrder[i]))
			r.Expansion = ExpansionID(len(b.Expansions))
		}
	}
}

// contained returns whether a fact under 'fact' applies whenever 'site' runs,
// without evaluating any preprocessor condition.
func (b *builder) contained(site, fact GuardID) bool {
	if fact == 0 || (b.staticActivity(site) != ActivityInactive && b.staticActivity(fact) == ActivityActive) {
		return true
	}
	for site != 0 {
		if site == fact {
			return true
		}
		site = b.Guards[site-1].Parent
	}
	return false
}

func (b *builder) compatible(a, c GuardID) bool {
	for a != 0 {
		x := b.Guards[a-1]
		for y := c; y != 0; y = b.Guards[y-1].Parent {
			if a == y {
				break
			}
			if x.Conditional == b.Guards[y-1].Conditional {
				return false
			}
		}
		a = x.Parent
	}
	return true
}

func (b *builder) visible(site, fact GuardID) bool {
	if b.staticActivity(site) != ActivityInactive && b.staticActivity(fact) == ActivityInactive {
		return false
	}
	return b.compatible(site, fact)
}

func isBuiltinTag(name string) bool { return name == "_" || name == "any" || name == "bool" }

func isBuiltinValue(name string) bool {
	switch name {
	case "false", "true", "cellbits", "cellmax", "cellmin", "charbits", "charmax", "charmin", "ucharmax", "__Pawn", "__LINE__", "debug":
		return true
	}
	return false
}

func (b *builder) lookup(r Reference, order int) ([]SymbolID, Status) {
	if r.Namespace == PreprocessorName {
		return nil, Unknown
	}
	var candidates []SymbolID
	var conditional bool
	scope := r.Scope
	if r.Namespace == LabelName {
		scope = b.functionScope(scope)
	}
	if r.Namespace == TagName {
		scope = 1
	}
	for scope != 0 {
		level := b.declarations[bindingKey{scope, r.Namespace, r.Name}]
		var selected []SymbolID
		var definite bool
		for _, id := range level {
			s := b.Symbols[id-1]
			if !b.visible(r.Guard, s.Guard) {
				continue
			}
			// Static globals belong to their declaring file; local static
			// variables have ordinary lexical visibility.
			if s.Static && b.Scopes[s.Scope-1].Kind == FileScope && s.Location.File != r.Location.File {
				continue
			}
			if r.Namespace == ValueName && b.Scopes[s.Scope-1].Kind != FileScope && b.symbolOrder[id-1] > order {
				continue
			}
			selected = append(selected, id)
			definite = definite || b.contained(r.Guard, s.Guard)
		}
		selected = b.preferDefinitions(selected)
		candidates = append(candidates, selected...)
		if definite {
			break
		}
		if len(selected) > 0 {
			conditional = true
		}
		scope = b.Scopes[scope-1].Parent
	}
	if len(candidates) == 0 {
		if r.Namespace == TagName && isBuiltinTag(r.Name) || r.Namespace == ValueName && isBuiltinValue(r.Name) {
			return nil, Builtin
		}
		for _, inc := range b.unknownIncludes {
			if b.visible(r.Guard, inc.guard) && r.Namespace != LabelName {
				return nil, Unknown
			}
		}
		if r.Namespace == TagName {
			return nil, Implicit
		}
		return nil, Unresolved
	}
	for _, id := range candidates {
		if !b.contained(r.Guard, b.Symbols[id-1].Guard) {
			conditional = true
		}
	}
	if conditional {
		return candidates, Conditional
	}
	if len(candidates) > 1 {
		return candidates, Ambiguous
	}
	return candidates, Resolved
}

func (b *builder) preferDefinitions(ids []SymbolID) []SymbolID {
	for _, id := range ids {
		s := b.Symbols[id-1]
		if s.Kind != Function {
			continue
		}
		// A forward and definition in the same guard denote the same
		// candidate for navigation. Keep different branches independent.
		out := ids[:0]
		for _, candidate := range ids {
			c := b.Symbols[candidate-1]
			if c.Kind == Forward && c.Guard == s.Guard {
				continue
			}
			out = append(out, candidate)
		}
		return out
	}
	return ids
}

func (b *builder) lookupMacro(r Reference, order int) ([]MacroID, Status) {
	return b.lookupMacroMode(r, order, false)
}

func (b *builder) lookupMacroMode(r Reference, order int, definitionOnly bool) ([]MacroID, Status) {
	events := b.macroEvents[r.Name]
	end := sort.Search(len(events), func(i int) bool { return events[i].order >= order })
	var ids []MacroID
	var conditional bool
	// Check only unseen includes later than the last definitive event.
	var lastDefinitive int
	for i := end - 1; i >= 0; i-- {
		e := events[i]
		if !b.visible(r.Guard, e.guard) {
			continue
		}
		if e.id != 0 {
			m := b.Macros[e.id-1]
			ids = append(ids, e.id)
			conditional = conditional || (m.Patterned && !definitionOnly)
		}
		if !e.uncertain && b.contained(r.Guard, e.guard) {
			lastDefinitive = e.order
			break
		}
		conditional = true
	}
	for _, inc := range b.unknownIncludes {
		if inc.order >= order {
			break
		}
		if inc.order > lastDefinitive && b.visible(r.Guard, inc.guard) {
			return ids, Unknown
		}
	}
	if conditional {
		return ids, Conditional
	}
	if len(ids) > 0 {
		return ids, Resolved
	}
	return nil, Unresolved
}
