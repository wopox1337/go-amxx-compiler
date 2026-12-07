package pawnlint

import (
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

func checkEmptyArrayRead(c *Context) {
	const header = "cellarray.inc"
	a, bindings := stockHandleEvidence(c)
	if a == nil {
		return
	}
	locals := map[syntax.Span]pawn.SymbolID{}
	for i, sym := range a.Symbols {
		if stockLocalVariable(a, sym) && !sym.Static {
			locals[syntax.Span(sym.Location.Span)] = pawn.SymbolID(i + 1)
		}
	}
	var visit func(*syntax.Node)
	visit = func(n *syntax.Node) {
		if n.Kind == syntax.BlockNode {
			var empty pawn.SymbolID
			for _, stmt := range n.Children {
				if stmt.Kind == syntax.TokenNode {
					continue
				}
				name, args := stockHandleNativeCall(a, bindings, stockHandleStatementCall(c, stmt), header)
				// An integer literal cannot have a side effect while the
				// native arguments are evaluated. Do not model aliases.
				if empty != 0 && name == "ArrayGetCell" && len(args) == 2 &&
					stockLocalHandle(a, bindings, args[0]) == empty && args[1].Kind == syntax.AtomNode {
					index := c.significant(args[1])
					if len(index) == 1 && index[0].Kind == syntax.Integer {
						c.Emit(index[0].Span, "ArrayGetCell cannot read an element from an empty array")
					}
				}
				empty = 0
				if stmt.Kind == syntax.StatementNode && name == "ArrayClear" && len(args) == 1 {
					empty = stockLocalHandle(a, bindings, args[0])
				} else if slot, call := freshArrayDeclaration(c, stmt); call != nil {
					if name, _ := stockHandleNativeCall(a, bindings, call, header); name == "ArrayCreate" {
						empty = locals[slot]
					}
				}
			}
		}
		for _, child := range n.Children {
			visit(child)
		}
	}
	visit(c.Tree.Root)
}

func freshArrayDeclaration(c *Context, stmt *syntax.Node) (syntax.Span, *syntax.Node) {
	if stmt.Kind != syntax.VariableNode || !c.Definite(stmt.Span) {
		return syntax.Span{}, nil
	}
	tokens := c.significant(stmt)
	if len(tokens) == 0 || c.sourceWord(tokens[0]) != "new" {
		return syntax.Span{}, nil
	}
	children := semanticChildren(stmt)
	if len(children) != 1 || children[0].Kind != syntax.DeclaratorNode {
		return syntax.Span{}, nil
	}
	decl := children[0]
	tokens = c.significant(decl)
	// A single scalar Array:handle = call; not a static, an array of
	// handles, a multi-variable declaration or a composite initializer.
	if len(tokens) != 4 || c.sourceWord(tokens[0]) != "Array" || c.sourceWord(tokens[1]) != ":" ||
		tokens[2].Kind != syntax.Identifier || c.sourceWord(tokens[3]) != "=" {
		return syntax.Span{}, nil
	}
	init := semanticChildren(decl)
	if len(init) != 1 || init[0].Kind != syntax.CallNode {
		return syntax.Span{}, nil
	}
	return tokens[2].Span, init[0]
}
