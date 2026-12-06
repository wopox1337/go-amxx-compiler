package syntax

func infix(s string) (level int, right bool) {
	switch s {
	case "=", "+=", "-=", "*=", "/=", "%=", "&=", "^=", "|=", "<<=", ">>=", ">>>=":
		return 1, true
	case "?":
		return 2, true
	case "||":
		return 3, false
	case "&&":
		return 4, false
	case "==", "!=":
		return 5, false
	case "<", "<=", ">", ">=":
		return 6, false
	case "|":
		return 7, false
	case "^":
		return 8, false
	case "&":
		return 9, false
	case "<<", ">>", ">>>":
		return 10, false
	case "+", "-":
		return 11, false
	case "*", "/", "%":
		return 12, false
	}
	return 0, false
}

func (p *cstParser) needExpression(soft, stopColon bool) parsed {
	if e := p.expression(1, soft, stopColon); e.Node != nil {
		return e
	}
	return p.missing("expression")
}

func (p *cstParser) expression(min int, soft, stopColon bool) parsed {
	if !p.expressionStart() {
		return parsed{}
	}
	if p.depth >= maxParseDepth {
		return p.overflow()
	}
	p.depth++
	defer func() { p.depth-- }()
	lo := p.sig()
	var left parsed
	switch p.at() {
	case "(":
		left = p.collection("(", ")", GroupNode)
	case "{":
		left = p.collection("{", "}", InitializerNode)
	case "+", "-", "!", "~", "++", "--", "sizeof", "tagof", "defined":
		p.take()
		child := p.expression(13, soft, stopColon)
		if child.Node == nil {
			child = p.missing("operand")
		}
		left = p.part(UnaryNode, lo, child)
	default:
		t := p.item()
		p.take()
		if t.Flags&Malformed != 0 || t.Kind == Unknown {
			left = p.error(lo, "malformed expression token")
		} else if !stopColon && (t.Kind == Identifier || t.Kind == Placeholder) &&
			p.at() == ":" && p.item().Start == t.End {
			p.take()
			child := p.expression(13, soft, stopColon)
			if child.Node == nil {
				child = p.missing("tagged operand")
			}
			left = p.part(UnaryNode, lo, child)
		} else {
			left = p.part(AtomNode, lo)
		}
	}
	if p.Lexed.Items[lo].Kind == String && left.Kind == AtomNode {
		segments := []parsed{left}
		for p.at() == "+" && p.Lexed.Items[p.next[p.sig()+1]].Kind == String {
			p.take()
			begin := p.sig()
			p.take()
			segments = append(segments, p.part(AtomNode, begin))
		}
		if len(segments) > 1 {
			left = p.part(StringConcatNode, lo, segments...)
		}
	}
	// A repeated left-associative chain would otherwise form a linear-
	// depth tree even though parsing it does not recurse.
	for steps := 0; soft || !p.eol(); steps++ {
		op := p.at()
		level, right := infix(op)
		postfix := op == "(" || op == "[" || op == "{" || op == "++" || op == "--" || op == "char"
		if !postfix && (level == 0 || level < min) {
			break
		}
		if steps == maxParseDepth {
			return p.part(ErrorNode, lo, left, p.overflow())
		}
		switch op {
		case "(":
			arg := p.collection("(", ")", ArgumentsNode)
			left = p.part(CallNode, lo, left, arg)
		case "[", "{":
			close := "]"
			if op == "{" {
				close = "}"
			}
			idx := p.collection(op, close, GroupNode)
			left = p.part(IndexNode, lo, left, idx)
		case "++", "--", "char":
			p.take()
			left = p.part(UnaryNode, lo, left)
		case "?":
			p.take()
			middle := p.expression(2, soft, true)
			if middle.Node == nil {
				middle = p.missing("conditional consequent")
			}
			children := []parsed{left, middle}
			p.require(":", &children)
			rhs := p.expression(level, soft, stopColon)
			if rhs.Node == nil {
				rhs = p.missing("conditional alternative")
			}
			left = p.part(TernaryNode, lo, append(children, rhs)...)
		case "<", "<=", ">", ">=":
			operands := []parsed{left}
			for soft || !p.eol() {
				if l, _ := infix(p.at()); l != 6 {
					break
				}
				p.take()
				rhs := p.expression(7, soft, stopColon)
				if rhs.Node == nil {
					rhs = p.missing("comparison operand")
				}
				operands = append(operands, rhs)
			}
			left = p.part(ComparisonNode, lo, operands...)
		default:
			p.take()
			if !right {
				level++
			}
			rhs := p.expression(level, soft, stopColon)
			if rhs.Node == nil {
				rhs = p.missing("right operand")
			}
			left = p.part(BinaryNode, lo, left, rhs)
		}
	}
	return left
}

func (p *cstParser) expressionStart() bool {
	switch p.item().Kind {
	case Identifier, Placeholder, Integer, Rational, String, Character, Unknown:
		return true
	}
	switch p.at() {
	case "(", "{", "+", "-", "!", "~", "++", "--", "sizeof", "tagof", "defined", "...":
		return true
	}
	return false
}

func (p *cstParser) collection(open, close string, k NodeKind) parsed {
	lo := p.sig()
	p.eat(open)
	var children []parsed
	for p.at() != close && p.item().Kind != EOF && p.item().Kind != DirectiveMarker {
		if s := p.at(); s == ";" || s == "}" || s == "]" || s == ")" {
			break
		}
		if p.eol() && p.declarationStart() {
			break
		}
		before := p.i
		if k == ArgumentsNode && p.at() == "." {
			start := p.sig()
			p.take()
			var arg []parsed
			if p.item().Kind == Identifier {
				p.take()
			} else {
				arg = append(arg, p.missing("argument name"))
			}
			p.require("=", &arg)
			arg = append(arg, p.needExpression(true, false))
			children = append(children, p.part(NamedArgumentNode, start, arg...))
		} else {
			children = append(children, p.needExpression(true, false))
		}
		if p.eat(",") {
			continue
		}
		if before == p.i || p.at() == close {
			break
		}
		if !p.expressionStart() {
			if p.item().Kind == EOF || p.item().Kind == DirectiveMarker {
				break
			}
			switch p.at() {
			case "}", ")", "]", ";":
				break
			default:
				start := p.sig()
				p.take()
				children = append(children, p.error(start, "unexpected list token"))
				continue
			}
			break
		}
		children = append(children, p.missing(", or "+close))
	}
	p.require(close, &children)
	return p.part(k, lo, children...)
}
