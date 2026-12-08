package pawnlint

import (
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

func checkArrayAfterDestroy(c *Context) {
	checkStockHandleAfterDestroy(c, "cellarray.inc", "ArrayDestroy", "ArraySize")
}

func checkTrieAfterDestroy(c *Context) {
	checkStockHandleAfterDestroy(c, "celltrie.inc", "TrieDestroy", "TrieGetSize")
}

func checkDataPackAfterDestroy(c *Context) {
	checkStockHandleAfterDestroy(c, "datapack.inc", "DestroyDataPack", "GetPackPosition")
}

// Only diagnose a straight-line pair with two exact stock bindings and the
// same local symbol. These stock destroy natives reset a valid handle passed
// by reference; an already invalid input remains invalid. No alias inference.
func checkStockHandleAfterDestroy(c *Context, header, destroy, read string) {
	a, bindings := stockHandleEvidence(c)
	if a == nil {
		return
	}
	identify := func(stmt *syntax.Node) (name string, local pawn.SymbolID, use syntax.Span) {
		name, args := stockHandleNativeCall(a, bindings, stockHandleStatementCall(c, stmt), header)
		if len(args) != 1 || (name != destroy && name != read) ||
			(name == destroy && stmt.Kind != syntax.StatementNode) {
			return "", 0, syntax.Span{}
		}
		id := stockLocalHandle(a, bindings, args[0])
		return name, id, args[0].Span
	}
	var visit func(*syntax.Node)
	visit = func(n *syntax.Node) {
		if n.Kind == syntax.BlockNode {
			var destroyed pawn.SymbolID
			for _, child := range n.Children {
				if child.Kind == syntax.TokenNode {
					continue
				}
				name, id, span := identify(child)
				if destroyed != 0 && name == read && id == destroyed {
					c.Emit(span, read+" uses a local handle immediately after "+destroy)
				}
				destroyed = 0
				if name == destroy {
					destroyed = id
				}
			}
		}
		for _, child := range n.Children {
			visit(child)
		}
	}
	visit(c.Tree.Root)
}

func stockHandleEvidence(c *Context) (*pawn.Analysis, map[syntax.Span]pawn.SymbolID) {
	if c.language == nil || c.language.stockSymbols == nil {
		return nil, nil
	}
	a := c.language.stockSymbols
	bindings := map[syntax.Span]pawn.SymbolID{}
	for _, ref := range a.References {
		if ref.Location.File == 1 && ref.Namespace == pawn.ValueName && ref.Guard == 0 &&
			ref.Status == pawn.Resolved && len(ref.Candidates) == 1 &&
			ref.MacroStatus == pawn.Unresolved && len(ref.MacroCandidates) == 0 {
			bindings[syntax.Span(ref.Location.Span)] = ref.Candidates[0]
		}
	}
	return a, bindings
}

func stockHandleNativeCall(a *pawn.Analysis, bindings map[syntax.Span]pawn.SymbolID, call *syntax.Node, header string) (string, []*syntax.Node) {
	native, _, args, ok := stockBoundNativeCall(a, bindings, call)
	if !ok || a.Files[native.Location.File-1].Source.Name != header {
		return "", nil
	}
	return native.Name, args
}

func stockBoundNativeCall(a *pawn.Analysis, bindings map[syntax.Span]pawn.SymbolID, call *syntax.Node) (pawn.Symbol, syntax.Span, []*syntax.Node, bool) {
	if call == nil {
		return pawn.Symbol{}, syntax.Span{}, nil, false
	}
	var callee, args *syntax.Node
	for _, child := range call.Children {
		switch child.Kind {
		case syntax.AtomNode:
			callee = child
		case syntax.ArgumentsNode:
			args = child
		}
	}
	if callee == nil || args == nil {
		return pawn.Symbol{}, syntax.Span{}, nil, false
	}
	native, ok := a.Declaration(bindings[callee.Span])
	if !ok || native.Kind != pawn.Native || native.Guard != 0 || native.Location.File <= 1 {
		return pawn.Symbol{}, syntax.Span{}, nil, false
	}
	return native, callee.Span, semanticChildren(args), true
}

func stockLocalHandle(a *pawn.Analysis, bindings map[syntax.Span]pawn.SymbolID, arg *syntax.Node) pawn.SymbolID {
	if arg.Kind != syntax.AtomNode {
		return 0
	}
	id := bindings[arg.Span]
	if sym, ok := a.Declaration(id); ok && stockLocalVariable(a, sym) {
		return id
	}
	return 0
}

func stockLocalVariable(a *pawn.Analysis, sym pawn.Symbol) bool {
	return sym.Kind == pawn.Variable && sym.Guard == 0 && sym.Location.File == 1 &&
		sym.Scope != 0 && a.Scopes[sym.Scope-1].Kind != pawn.FileScope
}

func stockHandleStatementCall(c *Context, stmt *syntax.Node) *syntax.Node {
	if !c.Definite(stmt.Span) {
		return nil
	}
	if stmt.Kind == syntax.JumpNode {
		tokens := c.significant(stmt)
		if len(tokens) == 0 || c.sourceWord(tokens[0]) != "return" {
			return nil
		}
	} else if stmt.Kind != syntax.StatementNode {
		return nil
	}
	var call *syntax.Node
	for _, child := range stmt.Children {
		if child.Kind == syntax.TokenNode || child.Kind == syntax.ImplicitEndNode {
			continue
		}
		if child.Kind != syntax.CallNode || call != nil {
			return nil
		}
		call = child
	}
	return call
}
