package pawnlint

import (
	"fmt"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Positions in the pinned stock headers. This describes the native's string
// name argument, not the signature of the registered function.
var stockCallbackNative = map[string]struct {
	header string
	index  int
}{
	"register_clcmd":   {"amxmodx.inc", 1},
	"set_task":         {"amxmodx.inc", 1},
	"RegisterHam":      {"hamsandwich.inc", 2},
	"register_forward": {"fakemeta.inc", 1},
}

func checkMissingLiteralCallback(c *Context) {
	if c.language == nil || c.language.stockSymbols == nil {
		return
	}
	a := c.language.stockSymbols
	// Deliberately skip any plausible same-name source declaration. This
	// first rule diagnoses absence, not missing public, overload/export
	// spelling or a selector-dependent callback signature.
	names := map[string]bool{}
	for _, s := range a.Symbols {
		names[s.Name] = true
		names[strings.TrimPrefix(s.Name, "@")] = true
	}
	// The stock headers are exact proved bytes, but a recovered declaration
	// could still be omitted by the syntax/semantic model. Allow any matching
	// spelling in those bytes to veto an absence diagnostic.
	seenInSDK := map[string]bool{}
	inSDK := func(name string) bool {
		if found, ok := seenInSDK[name]; ok {
			return found
		}
		for _, file := range a.Files[1:] {
			if strings.Contains(file.Source.Text, name) {
				seenInSDK[name] = true
				return true
			}
		}
		seenInSDK[name] = false
		return false
	}
	c.forEachStockLiteralCallback(func(t syntax.Item, name, native string, _ []*syntax.Node) {
		if !names[name] && !inSDK(name) {
			c.Emit(t.Span, fmt.Sprintf("Callback %q passed to %s has no source declaration", name, native))
		}
	})
}

func (c *Context) stockCallbackCalls() map[syntax.Span]pawn.Reference {
	if c.language == nil || c.language.stockSymbols == nil {
		return nil
	}
	a := c.language.stockSymbols
	calls := map[syntax.Span]pawn.Reference{}
	for _, r := range a.References {
		spec, known := stockCallbackNative[r.Name]
		if !known || r.Location.File != 1 || r.Namespace != pawn.ValueName || r.Guard != 0 ||
			r.Status != pawn.Resolved || len(r.Candidates) != 1 ||
			r.MacroStatus != pawn.Unresolved || len(r.MacroCandidates) != 0 {
			continue
		}
		s, _ := a.Declaration(r.Candidates[0])
		if s.Kind == pawn.Native && s.Guard == 0 && s.Location.File > 1 &&
			a.Files[s.Location.File-1].Source.Name == spec.header {
			calls[syntax.Span(r.Location.Span)] = r
		}
	}
	return calls
}

func (c *Context) forEachStockLiteralCallback(report func(syntax.Item, string, string, []*syntax.Node)) {
	calls := c.stockCallbackCalls()
	if len(calls) == 0 {
		return
	}
	var visit func(*syntax.Node)
	visit = func(n *syntax.Node) {
		if n.Kind == syntax.CallNode && c.Definite(n.Span) {
			var callee, args *syntax.Node
			for _, ch := range n.Children {
				switch ch.Kind {
				case syntax.AtomNode:
					callee = ch
				case syntax.ArgumentsNode:
					args = ch
				}
			}
			if callee != nil && args != nil {
				if ref, ok := calls[callee.Span]; ok {
					positional := stockCallbackArguments(args)
					index := stockCallbackNative[ref.Name].index
					if index < len(positional) {
						if t, name, ok := c.literalCallback(positional[index]); ok {
							report(t, name, ref.Name, positional)
						}
					}
				}
			}
		}
		for _, ch := range n.Children {
			visit(ch)
		}
	}
	visit(c.Tree.Root)
}

func stockCallbackArguments(args *syntax.Node) []*syntax.Node {
	var positional []*syntax.Node
	for _, ch := range args.Children {
		switch ch.Kind {
		case syntax.TokenNode:
			continue
		case syntax.NamedArgumentNode, syntax.ErrorNode, syntax.MissingNode:
			return nil
		default:
			positional = append(positional, ch)
		}
	}
	return positional
}

func (c *Context) literalCallback(arg *syntax.Node) (syntax.Item, string, bool) {
	if arg.Kind != syntax.AtomNode {
		return syntax.Item{}, "", false
	}
	tokens := c.significant(arg)
	if len(tokens) != 1 || tokens[0].Kind != syntax.String {
		return syntax.Item{}, "", false
	}
	t := tokens[0]
	text := c.sourceWord(t)
	if len(text) < 3 || len(text) > 33 || text[0] != '"' || text[len(text)-1] != '"' {
		return syntax.Item{}, "", false
	}
	name := text[1 : len(text)-1]
	for i := 0; i < len(name); i++ {
		b := name[i]
		if !(b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || i > 0 && b >= '0' && b <= '9') {
			return syntax.Item{}, "", false
		}
	}
	return t, name, true
}
