package syntax

func (p *cstParser) block() parsed {
	lo := p.sig()
	p.take()
	children := p.list(false, false)
	p.require("}", &children)
	return p.part(BlockNode, lo, children...)
}

func (p *cstParser) endStatement(children *[]parsed) {
	if p.eat(";") {
		return
	}
	if !p.strict || p.uncertain {
		if p.eol() || p.item().Kind == EOF || p.at() == "}" || p.item().Kind == DirectiveMarker {
			*children = append(*children, p.part(ImplicitEndNode, p.i))
			return
		}
	}
	*children = append(*children, p.missing(";"))
}

func (p *cstParser) condition(children *[]parsed) {
	if p.at() == "(" {
		*children = append(*children, p.collection("(", ")", GroupNode))
	} else {
		*children = append(*children, p.missing("("))
	}
}

func (p *cstParser) body(children *[]parsed) {
	if p.item().Kind == EOF || p.at() == "}" || p.item().Kind == DirectiveMarker ||
		p.at() == "else" || p.at() == "case" || p.at() == "default" {
		*children = append(*children, p.missing("statement"))
		return
	}
	*children = append(*children, p.unit(false))
}

func (p *cstParser) statement() parsed {
	lo := p.sig()
	var children []parsed
	switch p.at() {
	case "{":
		return p.block()
	case ";":
		p.take()
		return p.part(StatementNode, lo)
	case "if":
		p.take()
		p.condition(&children)
		p.body(&children)
		if p.eat("else") {
			p.body(&children)
		}
		return p.part(IfNode, lo, children...)
	case "while", "switch":
		k := LoopNode
		if p.at() == "switch" {
			k = SwitchNode
		}
		p.take()
		p.condition(&children)
		p.body(&children)
		return p.part(k, lo, children...)
	case "do":
		p.take()
		p.body(&children)
		if p.eat("while") {
			p.condition(&children)
			p.endStatement(&children)
		} else {
			children = append(children, p.missing("while"))
		}
		return p.part(LoopNode, lo, children...)
	case "for":
		p.take()
		if p.eat("(") {
			if p.at() == "new" || p.at() == "static" {
				children = append(children, p.variables())
			} else {
				p.expressionList(";", &children)
				p.require(";", &children)
			}
			p.expressionList(";", &children)
			p.require(";", &children)
			p.expressionList(")", &children)
			p.require(")", &children)
		} else {
			children = append(children, p.missing("("))
		}
		p.body(&children)
		return p.part(LoopNode, lo, children...)
	case "case", "default":
		hasValue := p.at() == "case"
		p.take()
		if hasValue {
			for {
				children = append(children, p.needExpression(true, true))
				if p.eat("..") {
					children = append(children, p.needExpression(true, true))
				}
				if !p.eat(",") {
					break
				}
			}
		}
		p.require(":", &children)
		p.body(&children)
		return p.part(CaseNode, lo, children...)
	case "return", "break", "continue", "goto", "exit", "sleep", "assert", "state":
		word := p.at()
		p.take()
		if word != "break" && word != "continue" && !p.eol() && p.expressionStart() {
			children = append(children, p.needExpression(false, false))
		}
		p.endStatement(&children)
		return p.part(JumpNode, lo, children...)
	}
	if p.item().Kind == Identifier {
		next := p.next[lo+1]
		if p.spelling(next) == ":" && p.Lexed.Items[lo].End == p.Lexed.Items[next].Start {
			p.take()
			p.take()
			return p.part(LabelNode, lo)
		}
	}
	if e := p.expression(1, false, false); e.Node != nil {
		children = append(children, e)
		for p.eat(",") {
			children = append(children, p.needExpression(false, false))
		}
		p.endStatement(&children)
		return p.part(StatementNode, lo, children...)
	}
	p.take()
	return p.error(lo, "unexpected statement token")
}

func (p *cstParser) expressionList(until string, children *[]parsed) {
	for p.at() != until && p.expressionStart() {
		*children = append(*children, p.needExpression(true, false))
		if !p.eat(",") {
			break
		}
	}
}
