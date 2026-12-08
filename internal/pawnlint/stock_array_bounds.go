package pawnlint

import (
	"strconv"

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

// ArrayCreate rejects cellsize <= 0 before allocating (stock AMXX 1.10,
// amxmodx/datastructs.cpp). The reserved count is a different parameter:
// zero is valid and negative values are clamped, so never flag it here.
func checkInvalidArrayCellSize(c *Context) {
	a, bindings := stockHandleEvidence(c)
	if a == nil {
		return
	}
	var visit func(*syntax.Node)
	visit = func(n *syntax.Node) {
		if n.Kind == syntax.CallNode && c.Definite(n.Span) {
			name, args := stockHandleNativeCall(a, bindings, n, "cellarray.inc")
			if name == "ArrayCreate" && invalidArrayCellSize(c, args) {
				c.Emit(args[0].Span, "ArrayCreate needs at least one cell per element")
			}
		}
		for _, child := range n.Children {
			if child.Kind != syntax.TokenNode {
				visit(child)
			}
		}
	}
	visit(c.Tree.Root)
}

func invalidArrayCellSize(c *Context, args []*syntax.Node) bool {
	if len(args) == 0 || len(args) > 2 || len(args) == 2 && args[1].Kind == syntax.NamedArgumentNode {
		return false
	}
	arg := args[0]
	text := ""
	switch arg.Kind {
	case syntax.AtomNode:
	case syntax.UnaryNode:
		sign, inner := c.significant(arg), semanticChildren(arg)
		if len(sign) != 1 || c.sourceWord(sign[0]) != "-" || len(inner) != 1 || inner[0].Kind != syntax.AtomNode {
			return false
		}
		text, arg = "-", inner[0]
	default:
		return false
	}
	tokens := c.significant(arg)
	if len(tokens) != 1 || tokens[0].Kind != syntax.Integer {
		return false
	}
	digits := c.sourceWord(tokens[0])
	for _, d := range digits {
		if d < '0' || d > '9' {
			return false
		}
	}
	n, err := strconv.ParseInt(text+digits, 10, 32)
	return err == nil && n <= 0
}
