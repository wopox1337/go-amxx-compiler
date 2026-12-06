package semantic

import (
	"strconv"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const maxConditionTokens = 512
const maxConditionDepth = 32

type conditionExpr struct {
	*builder
	file      FileID
	words     []lexeme
	guard     GuardID
	scope     ScopeID
	record    *Condition
	at, order int
}

// Use the pinned Pawn precedence, not C precedence. In particular bitwise
// operators bind more tightly than relational operators.
func conditionPrecedence(s string) int {
	switch s {
	case "||":
		return 1
	case "&&":
		return 2
	case "==", "!=":
		return 3
	case "<", "<=", ">", ">=":
		return 4
	case "|":
		return 5
	case "^":
		return 6
	case "&":
		return 7
	default:
		return 0
	}
}

func (e *conditionExpr) peek() string {
	if e.at < len(e.words) {
		return e.words[e.at].text
	}
	return ""
}

func (e *conditionExpr) eat(s string) bool {
	if e.peek() != s {
		return false
	}
	e.at++
	return true
}

func (e *conditionExpr) expression(min, depth int) (int32, bool) {
	if depth >= maxConditionDepth {
		return 0, false
	}
	lhs, ok := e.atom(depth + 1)
	if !ok {
		return 0, false
	}
	for {
		op := e.peek()
		level := conditionPrecedence(op)
		if level < min {
			return lhs, true
		}
		e.at++
		rhs, ok := e.expression(level+1, depth+1)
		if !ok {
			return 0, false
		}
		if level == 4 {
			// Pawn compares adjacent pairs, e.g. 0 < 2 >= 1.
			matched := conditionOp(op, lhs, rhs) != 0
			for conditionPrecedence(e.peek()) == 4 {
				op = e.peek()
				e.at++
				next, ok := e.expression(level+1, depth+1)
				if !ok {
					return 0, false
				}
				matched = matched && conditionOp(op, rhs, next) != 0
				rhs = next
			}
			lhs = cellBool(matched)
		} else {
			lhs = conditionOp(op, lhs, rhs)
		}
	}
}

func (e *conditionExpr) atom(depth int) (int32, bool) {
	if depth >= maxConditionDepth || e.at >= len(e.words) {
		return 0, false
	}
	w := e.words[e.at]
	e.at++
	switch w.text {
	case "!", "~", "-":
		v, ok := e.atom(depth + 1)
		if !ok {
			return 0, false
		}
		switch w.text {
		case "!":
			return cellBool(v == 0), true
		case "~":
			return ^v, true
		default:
			if v == -1<<31 {
				return 0, false
			}
			return -v, true
		}
	case "(":
		v, ok := e.expression(1, depth+1)
		return v, ok && e.eat(")")
	case "defined":
		parens := 0
		for e.eat("(") {
			parens++
		}
		if e.at >= len(e.words) || !ident(e.words[e.at]) || parens >= maxConditionDepth {
			return 0, false
		}
		name := e.words[e.at]
		e.at++
		for range parens {
			if !e.eat(")") {
				return 0, false
			}
		}
		ids, status := e.read(e.file, name, true)
		if status == Resolved && len(ids) == 1 {
			return 1, true
		}
		if status != Unresolved {
			return 0, false
		}
		return e.readSymbol(name, true)
	default:
		if w.item.Kind == syntax.Integer {
			return e.numeric(e.file, w)
		}
		if w.item.Kind != syntax.Identifier {
			return 0, false
		}
		return e.macroValue(e.file, w, 0)
	}
}

func (e *conditionExpr) numeric(file FileID, w lexeme) (int32, bool) {
	if !walkNumericPrefixes(w.text, func(start, end int) bool {
		name := w.text[start:end]
		loc := Location{file, syntax.Span{Start: w.item.Start + start, End: w.item.Start + end}}
		ids, status := e.lookupMacroMode(Reference{Name: name, Location: loc, Guard: e.guard}, e.order, true)
		if status == Unresolved {
			return true
		}
		e.record.Reads = append(e.record.Reads, ConditionRead{Name: name, Location: loc, Candidates: ids, Status: status})
		return false
	}) {
		return 0, false
	}
	return cellInteger(w)
}

func cellInteger(w lexeme) (int32, bool) {
	if w.item.Flags&syntax.Malformed != 0 {
		return 0, false
	}
	s := strings.ReplaceAll(w.text, "_", "")
	base := 10
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0b") {
		if s[1] == 'x' {
			base = 16
		} else {
			base = 2
		}
		s = s[2:]
	}
	v, err := strconv.ParseUint(s, base, 31)
	return int32(v), err == nil
}

func cellBool(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

func conditionOp(op string, a, b int32) int32 {
	switch op {
	case "||":
		return cellBool(a != 0 || b != 0)
	case "&&":
		return cellBool(a != 0 && b != 0)
	case "==":
		return cellBool(a == b)
	case "!=":
		return cellBool(a != b)
	case "<":
		return cellBool(a < b)
	case "<=":
		return cellBool(a <= b)
	case ">":
		return cellBool(a > b)
	case ">=":
		return cellBool(a >= b)
	case "|":
		return a | b
	case "^":
		return a ^ b
	case "&":
		return a & b
	default:
		return 0
	}
}

func (e *conditionExpr) read(file FileID, w lexeme, defined bool) ([]MacroID, Status) {
	loc := Location{file, w.item.Span}
	ids, status := e.lookupMacroMode(Reference{Name: w.text, Location: loc, Guard: e.guard}, e.order, defined)
	read := ConditionRead{Name: w.text, Location: loc, DefinedTest: defined, Candidates: ids, Status: status}
	if status == Resolved && len(ids) == 1 {
		read.Evidence = EvidenceMacro
	}
	e.record.Reads = append(e.record.Reads, read)
	return ids, status
}

func (e *conditionExpr) macroValue(file FileID, w lexeme, depth int) (int32, bool) {
	// The pinned scanner can treat a "defined" prefix followed by a
	// non-letter as its special operator even when raw tokenization does not.
	if strings.HasPrefix(w.text, "defined") && len(w.text) > len("defined") {
		c := w.text[len("defined")]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			return 0, false
		}
	}
	if depth >= maxConditionDepth || len(e.record.Reads) >= maxConditionTokens {
		return 0, false
	}
	ids, status := e.read(file, w, false)
	if status == Unresolved {
		switch w.text {
		case "true":
			return 1, true
		case "false":
			return 0, true
		}
		return e.readSymbol(w, false)
	}
	if status != Resolved || len(ids) != 1 {
		return 0, false
	}
	m := e.Macros[ids[0]-1]
	loc := m.Replacement
	if m.Patterned || loc.End-loc.Start > 256 || loc.Start == loc.End {
		return 0, false
	}
	src := e.Files[loc.File-1].Bytes[loc.Start:loc.End]
	lexed := syntax.Lex("", src, syntax.Options{})
	// A replacement is textual. Evaluating a multi-token expression in
	// isolation would implicitly add parentheses that Pawn never inserts.
	// Support one literal or a simple alias only.
	t := lexed.Items[0]
	if len(lexed.Items) != 2 || t.Flags&syntax.Malformed != 0 {
		return 0, false
	}
	t.Start += loc.Start
	t.End += loc.Start
	next := lexeme{text: string(src), item: t}
	if t.Kind == syntax.Integer {
		return e.numeric(loc.File, next)
	}
	if t.Kind == syntax.Identifier && next.text != w.text {
		return e.macroValue(loc.File, next, depth+1)
	}
	return 0, false
}
