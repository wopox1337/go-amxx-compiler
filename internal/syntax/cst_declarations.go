package syntax

func (p *cstParser) functionAhead() bool {
	switch p.at() {
	case "public", "stock", "static", "const", "native", "forward", "operator":
	default:
		if p.item().Kind != Identifier {
			return false
		}
	}
	// Only scan the short declarative prefix. An ordinary call at file
	// scope is interpreted as a Pawn function declaration.
	for j, n := p.sig(), 0; n < 24 && p.Lexed.Items[j].Kind != EOF; n++ {
		t := p.Lexed.Items[j]
		switch p.spelling(j) {
		case "(":
			return n > 0
		case "public", "stock", "static", "const", "native", "forward", "operator",
			":", "&", "[", "]":
		default:
			if t.Kind != Identifier && t.Kind != Placeholder && t.Kind != Operator {
				return false
			}
			switch p.spelling(j) {
			case "=", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=", ">>>=":
				return false
			}
		}
		k := p.next[j+1]
		for i := j + 1; i < k; i++ {
			if p.Lexed.Items[i].Kind == LineBreak {
				return false
			}
		}
		j = k
	}
	return false
}

func (p *cstParser) function() parsed {
	lo := p.sig()
	var children []parsed
	prototype := false
	for p.item().Kind != EOF && p.item().Kind != DirectiveMarker && p.at() != "(" &&
		p.at() != "{" && p.at() != "}" && p.at() != ";" && (p.sig() == lo || !p.eol()) {
		s := p.at()
		prototype = prototype || s == "native" || s == "forward"
		p.take()
	}
	if p.at() == "(" {
		children = append(children, p.parameters())
	} else {
		children = append(children, p.missing("("))
	}
	// Automaton/state labels follow the parameter list: <machine:state>.
	if p.eat("<") {
		for p.item().Kind != EOF && p.item().Kind != DirectiveMarker && p.at() != ">" &&
			p.at() != "{" && p.at() != "}" && p.at() != ";" && !p.eol() {
			p.take()
		}
		p.require(">", &children)
	}
	switch {
	case p.at() == "{" && !prototype:
		children = append(children, p.block())
	case p.eat(";"):
	case prototype && p.eat("="):
		children = append(children, p.needExpression(false, false))
		p.endStatement(&children)
	case prototype:
		p.endStatement(&children)
	case p.item().Kind != EOF && p.item().Kind != DirectiveMarker && p.at() != "}" &&
		!p.functionAhead() && (!p.eol() || !p.declarationStart()):
		p.body(&children)
	default:
		children = append(children, p.missing("function body or ;"))
	}
	return p.part(FunctionNode, lo, children...)
}

func (p *cstParser) parameters() parsed {
	lo := p.sig()
	p.take()
	var children []parsed
	for !p.parameterBoundary() && p.at() != ")" {
		begin := p.sig()
		if p.eat("...") {
			children = append(children, p.part(ParameterNode, begin))
		} else {
			children = append(children, p.declarator(ParameterNode, true))
		}
		if p.eat(",") {
			continue
		}
		if p.sig() == begin || p.at() == ")" || p.parameterBoundary() {
			break
		}
		children = append(children, p.missing(","))
	}
	p.require(")", &children)
	return p.part(ParametersNode, lo, children...)
}

func (p *cstParser) parameterBoundary() bool {
	return p.item().Kind == EOF || p.item().Kind == DirectiveMarker ||
		p.at() == "}" || (p.at() == "{" && !p.tagSetAhead()) || p.at() == ";" ||
		(p.eol() && p.declarationStart())
}

// A brace at a damaged parameter list usually starts the function body.
// Recognize the distinct short `{Float,_}:argument` spelling instead.
func (p *cstParser) tagSetAhead() bool {
	for j, n := p.next[p.sig()+1], 0; n < 24 && p.Lexed.Items[j].Kind != EOF; n++ {
		switch p.spelling(j) {
		case "}":
			return n > 0 && p.spelling(p.next[j+1]) == ":"
		case ",":
		default:
			if p.Lexed.Items[j].Kind != Identifier && p.Lexed.Items[j].Kind != Placeholder {
				return false
			}
		}
		j = p.next[j+1]
	}
	return false
}

func (p *cstParser) declarationStart() bool {
	switch p.at() {
	case "native", "forward", "public", "stock", "static", "new", "const", "enum":
		return true
	}
	return false
}

func (p *cstParser) variables() parsed {
	lo := p.sig()
	var children []parsed
	for p.declarationStart() && p.at() != "enum" {
		p.take()
	}
	for {
		d := p.declarator(DeclaratorNode, false)
		children = append(children, d)
		if !p.eat(",") {
			break
		}
	}
	p.endStatement(&children)
	return p.part(VariableNode, lo, children...)
}

func (p *cstParser) declarator(kind NodeKind, soft bool) parsed {
	lo := p.sig()
	var children []parsed
	referenceFirst := p.eat("&")
	if p.eat("const") && kind == ParameterNode && !referenceFirst {
		// Stock lang.inc uses const &id for a read-only reference.
		p.eat("&")
	}
	if p.at() == "{" && soft {
		// Tagged variadic/formal parameters: {Float,_}:...
		children = append(children, p.collection("{", "}", InitializerNode))
		p.require(":", &children)
	}
	if p.item().Kind == Identifier || p.item().Kind == Placeholder {
		p.take()
		if p.eat(":") {
			if p.item().Kind == Identifier {
				p.take()
			} else if !p.eat("...") {
				children = append(children, p.missing("declarator name"))
			}
		}
	} else if !soft || !p.eat("...") {
		// Return a standalone zero-width child at the cursor. The
		// caller's enclosing declaration supplies the surrounding bytes.
		children = append(children, p.missing("declarator name"))
	}
	for p.at() == "[" && (soft || !p.eol()) {
		children = append(children, p.collection("[", "]", IndexNode))
	}
	if (soft || !p.eol()) && p.eat("=") {
		children = append(children, p.needExpression(soft, false))
	}
	// If there were no raw items, place this wrapper at the same item
	// boundary as its missing child, not after pending trivia.
	if len(children) > 0 && children[0].lo < lo {
		lo = children[0].lo
	}
	if p.i < lo {
		lo = p.i
	}
	return p.part(kind, lo, children...)
}

func (p *cstParser) enumeration() parsed {
	lo := p.sig()
	p.take()
	var children []parsed
	for p.item().Kind == Identifier || p.item().Kind == Placeholder || p.at() == ":" {
		p.take()
	}
	if p.at() == "(" {
		begin := p.sig()
		p.take()
		if level, _ := infix(p.at()); level == 1 {
			p.take()
		}
		step := []parsed{p.needExpression(true, false)}
		p.require(")", &step)
		children = append(children, p.part(GroupNode, begin, step...))
	}
	if !p.eat("{") {
		children = append(children, p.missing("{"))
		return p.part(EnumNode, lo, children...)
	}
	for p.at() != "}" && p.item().Kind != EOF && p.item().Kind != DirectiveMarker {
		before := p.i
		children = append(children, p.declarator(EnumMemberNode, true))
		if p.eat(",") {
			continue
		}
		if before == p.i || p.at() == "}" {
			break
		}
		children = append(children, p.missing(","))
	}
	p.require("}", &children)
	p.eat(";")
	return p.part(EnumNode, lo, children...)
}
