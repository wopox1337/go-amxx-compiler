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
	if c.language == nil || c.language.stockSymbols == nil {
		return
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
	identify := func(stmt *syntax.Node) (name string, local pawn.SymbolID, use syntax.Span) {
		call := stockHandleStatementCall(c, stmt)
		if call == nil {
			return "", 0, syntax.Span{}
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
			return "", 0, syntax.Span{}
		}
		native, ok := a.Declaration(bindings[callee.Span])
		if !ok || (native.Name != destroy && native.Name != read) ||
			native.Kind != pawn.Native || native.Guard != 0 || native.Location.File <= 1 ||
			a.Files[native.Location.File-1].Source.Name != header ||
			(native.Name == destroy && stmt.Kind != syntax.StatementNode) {
			return "", 0, syntax.Span{}
		}
		var arg *syntax.Node
		for _, child := range args.Children {
			if child.Kind == syntax.TokenNode {
				continue
			}
			if child.Kind != syntax.AtomNode || arg != nil {
				return "", 0, syntax.Span{}
			}
			arg = child
		}
		if arg == nil {
			return "", 0, syntax.Span{}
		}
		id := bindings[arg.Span]
		sym, ok := a.Declaration(id)
		if !ok || sym.Kind != pawn.Variable || sym.Guard != 0 || sym.Location.File != 1 ||
			sym.Scope == 0 || a.Scopes[sym.Scope-1].Kind == pawn.FileScope {
			return "", 0, syntax.Span{}
		}
		return native.Name, id, arg.Span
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
