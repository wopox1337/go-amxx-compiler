package semantic

import "github.com/wopox1337/go-amxx-compiler/internal/syntax"

// Activity describes source selection under the conservative opt-in model.
type Activity uint8

const (
	ActivityUnknown Activity = iota
	ActivityActive
	ActivityInactive
)

type ConditionDecision string

const (
	ConditionUnknown ConditionDecision = "unknown"
	ConditionTrue    ConditionDecision = "true"
	ConditionFalse   ConditionDecision = "false"
	ConditionSkipped ConditionDecision = "skipped"
)

type Condition struct {
	Location Location
	Guard    GuardID
	Decision ConditionDecision
	// Reads are ordered token lookups. A read through a macro alias has
	// its call site in the containing macro's replacement source.
	Reads []ConditionRead
}

type ConditionRead struct {
	Name        string
	Location    Location
	DefinedTest bool
	Candidates  []MacroID
	// Symbol is the earlier source declaration, if used as evidence.
	Symbol   SymbolID
	Evidence ConditionEvidence
	Status   Status
}

func (b *builder) staticActivity(guard GuardID) Activity {
	if !b.opts.EvaluateConditions {
		return ActivityUnknown
	}
	if guard == 0 {
		return ActivityActive
	}
	return b.Guards[guard-1].Activity
}

func (b *builder) activity(guard GuardID) Activity {
	a := b.staticActivity(guard)
	if (b.opaqueFlow || b.opaqueUnit) && a != ActivityInactive {
		return ActivityUnknown
	}
	return a
}

func meet(a, c Activity) Activity {
	if a == ActivityInactive || c == ActivityInactive {
		return ActivityInactive
	}
	if a == ActivityActive && c == ActivityActive {
		return ActivityActive
	}
	return ActivityUnknown
}

func negate(a Activity) Activity {
	switch a {
	case ActivityActive:
		return ActivityInactive
	case ActivityInactive:
		return ActivityActive
	default:
		return ActivityUnknown
	}
}

func (b *builder) walkConditional(n *Node, raw *syntax.Node) {
	file := n.Location.File
	parent := n.Guard
	remaining := b.activity(parent)
	valid := b.conditionalShape(file, raw)
	for _, c := range raw.Children {
		guard := parent
		if c.Kind == syntax.BranchNode {
			b.Guards = append(b.Guards, Guard{Parent: parent, Conditional: n.Location, Arm: Location{file, c.Span}})
			guard = GuardID(len(b.Guards))
			if b.opts.EvaluateConditions {
				header := branchHeader(c)
				var result Activity
				switch {
				case remaining == ActivityInactive:
					result = ActivityInactive
				case !valid || b.opaqueFlow || b.opaqueUnit:
					result = ActivityUnknown
				case header.Detail == "else":
					result = ActivityActive
				default:
					result = b.evaluateCondition(file, header, guard, n.Scope)
				}
				if header != nil && header.Detail != "else" && (remaining == ActivityInactive || !valid || b.opaqueFlow || b.opaqueUnit) {
					decision := ConditionUnknown
					if remaining == ActivityInactive {
						decision = ConditionSkipped
					}
					b.Conditions = append(b.Conditions, Condition{Location: Location{file, header.Span}, Guard: guard, Decision: decision})
				}
				b.Guards[guard-1].Activity = meet(remaining, result)
				remaining = meet(remaining, negate(result))
			}
		}
		if cn := b.walk(file, c, n.Scope, guard); cn != nil {
			n.Children = append(n.Children, cn)
		}
	}
}

func branchHeader(branch *syntax.Node) *syntax.Node {
	for _, c := range branch.Children {
		if c.Kind == syntax.DirectiveNode {
			return c
		}
		if c.Kind != syntax.TokenNode {
			break
		}
	}
	return nil
}

func (b *builder) conditionalShape(file FileID, raw *syntax.Node) bool {
	arms := 0
	var seenElse, seenEnd bool
	for _, c := range raw.Children {
		if c.Kind == syntax.BranchNode {
			d := branchHeader(c)
			if seenElse || seenEnd || d == nil || (d.Detail == "else" && len(b.direct(file, d)) != 2) {
				return false
			}
			switch d.Detail {
			case "if":
				if arms != 0 {
					return false
				}
			case "elseif":
				if arms == 0 {
					return false
				}
			case "else":
				if arms == 0 {
					return false
				}
				seenElse = true
			default:
				return false
			}
			arms++
		} else if c.Kind == syntax.DirectiveNode {
			if c.Detail != "endif" || seenEnd || len(b.direct(file, c)) != 2 {
				return false
			}
			seenEnd = true
		}
	}
	return arms > 0 && seenEnd
}

func (b *builder) evaluateCondition(file FileID, d *syntax.Node, guard GuardID, scope ScopeID) Activity {
	record := Condition{Location: Location{file, d.Span}, Guard: guard, Decision: ConditionUnknown}
	words := b.direct(file, d)
	if len(words) >= 3 && len(words) <= maxConditionTokens+2 {
		e := conditionExpr{builder: b, file: file, words: words[2:], guard: guard, scope: scope, record: &record, order: b.order + 1}
		v, ok := e.expression(1, 0)
		if ok && e.at == len(e.words) {
			if v == 0 {
				record.Decision = ConditionFalse
			} else {
				record.Decision = ConditionTrue
			}
		}
	}
	b.Conditions = append(b.Conditions, record)
	switch record.Decision {
	case ConditionTrue:
		return ActivityActive
	case ConditionFalse:
		return ActivityInactive
	default:
		return ActivityUnknown
	}
}
