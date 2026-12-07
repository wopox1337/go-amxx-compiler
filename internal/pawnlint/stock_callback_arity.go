package pawnlint

import (
	"fmt"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

func checkLiteralCallbackArity(c *Context) {
	if c.language == nil || c.language.stockSymbols == nil {
		return
	}
	// The pinned amxmodx.cpp register_clcmd registers three FP_CELLs
	// unconditionally, and meta_api.cpp passes client id, access flags,
	// and command id. Shorter signatures can ignore trailing cells.
	const commandArgs = 3
	names := make(map[string]int)
	for _, s := range c.language.stockSymbols.Symbols {
		if s.Namespace == pawn.ValueName {
			names[strings.TrimPrefix(s.Name, "@")]++
		}
	}
	formals := make(map[string]int)
	for _, n := range c.Tree.Root.Children {
		if n.Kind != syntax.FunctionNode || !c.Definite(n.Span) {
			continue
		}
		name, required, ok := c.commandCallbackFormals(n)
		if ok && names[name] == 1 {
			formals[name] = required
		}
	}
	c.forEachStockLiteralCallback(func(t syntax.Item, name, native string) {
		if required := formals[name]; native == "register_clcmd" && required > commandArgs {
			c.Emit(t.Span, fmt.Sprintf("Callback %q declares %d required parameters, but %s supplies only %d", name, required, native, commandArgs))
		}
	})
}

// Prove only an ordinary same-file public definition. Defaulted or variadic
// parameters, aliases, state labels and unsupported formals stay out.
func (c *Context) commandCallbackFormals(n *syntax.Node) (string, int, bool) {
	var params, body *syntax.Node
	for _, ch := range n.Children {
		switch ch.Kind {
		case syntax.ParametersNode:
			params = ch
		case syntax.BlockNode:
			body = ch
		}
	}
	if params == nil || body == nil {
		return "", 0, false
	}
	tokens := c.significant(n)
	if len(tokens) != 2 || c.sourceWord(tokens[0]) != "public" ||
		tokens[1].Kind != syntax.Identifier || tokens[1].End > params.Start {
		return "", 0, false
	}
	required := 0
	for _, ch := range params.Children {
		switch ch.Kind {
		case syntax.TokenNode:
			continue
		case syntax.ParameterNode:
			for _, t := range c.significant(ch) {
				if word := c.sourceWord(t); word == "=" || word == "..." {
					return "", 0, false
				}
			}
			required++
		default:
			return "", 0, false
		}
	}
	return c.sourceWord(tokens[1]), required, true
}
