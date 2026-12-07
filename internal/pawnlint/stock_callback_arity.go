package pawnlint

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

func checkLiteralCallbackArity(c *Context) {
	if c.language == nil || c.language.stockSymbols == nil {
		return
	}
	names := make(map[string]int)
	for _, s := range c.language.stockSymbols.Symbols {
		if s.Namespace == pawn.ValueName {
			names[strings.TrimPrefix(s.Name, "@")]++
		}
	}
	formals := make(map[string][]syntax.Span)
	for _, n := range c.Tree.Root.Children {
		if n.Kind != syntax.FunctionNode || !c.Definite(n.Span) {
			continue
		}
		name, spans, ok := c.stockCallbackFormals(n)
		if ok && names[name] == 1 {
			formals[name] = spans
		}
	}
	selectors := c.stockCallbackSelectors()
	type diagnosticKey struct {
		span    syntax.Span
		message string
	}
	reported := make(map[diagnosticKey]bool)
	c.forEachStockLiteralCallback(func(t syntax.Item, name, native string, args []*syntax.Node) {
		supplied, proved := c.stockCallbackArity(native, args, selectors)
		spans := formals[name]
		if !proved || len(spans) <= supplied {
			return
		}
		// Keep existing call-site suppressions valid. Emit also accepts a
		// suppression immediately before the now-highlighted formal.
		if !c.eligible(t.Span) || c.muted[c.position(t.Start).Line][c.rule] {
			return
		}
		span := spans[supplied]
		message := fmt.Sprintf("Callback %q declares %d required parameters, but %s supplies only %d", name, len(spans), native, supplied)
		key := diagnosticKey{span, message}
		if !reported[key] {
			reported[key] = true
			c.Emit(span, message)
		}
	})
}

func (c *Context) stockCallbackArity(native string, args []*syntax.Node, selectors map[syntax.Span]callbackSelector) (int, bool) {
	switch native {
	case "register_clcmd":
		// register_clcmd registers three FP_CELLs and the dispatcher sends
		// the client id, access flags and command id.
		return 3, len(args) <= 6
	case "set_task":
		// The pinned include defaults len to 0; amxmodx.cpp registers 1
		// cell for a zero length, or an array and a cell otherwise.
		// CTask::execute follows the same layouts. Task flags only schedule
		// the callback; the fifth argument chooses its actual call shape.
		if len(args) <= 4 {
			return 1, true
		}
		if len(args) > 7 || args[4].Kind != syntax.AtomNode {
			return 0, false
		}
		tokens := c.significant(args[4])
		if len(tokens) != 1 || tokens[0].Kind != syntax.Integer {
			return 0, false
		}
		raw := c.sourceWord(tokens[0])
		if raw != "0" && strings.HasPrefix(raw, "0") {
			return 0, false
		}
		// No evaluator here: accept only plain decimal cells within range.
		for _, ch := range raw {
			if ch < '0' || ch > '9' {
				return 0, false
			}
		}
		length, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return 0, false
		}
		if length == 0 {
			return 1, true
		}
		return 2, true
	case "register_forward", "RegisterHam":
		spec, ok := selectors[args[0].Span]
		return spec.arity, ok && spec.native == native && len(args) <= spec.maxArguments
	}
	return 0, false
}

// Prove only an ordinary same-file public definition. Defaulted or variadic
// parameters, aliases, state labels and unsupported formals stay out.
func (c *Context) stockCallbackFormals(n *syntax.Node) (string, []syntax.Span, bool) {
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
		return "", nil, false
	}
	tokens := c.significant(n)
	if len(tokens) != 2 || c.sourceWord(tokens[0]) != "public" ||
		tokens[1].Kind != syntax.Identifier || tokens[1].End > params.Start {
		return "", nil, false
	}
	var spans []syntax.Span
	for _, ch := range params.Children {
		switch ch.Kind {
		case syntax.TokenNode:
			continue
		case syntax.ParameterNode:
			for _, t := range c.significant(ch) {
				if word := c.sourceWord(t); word == "=" || word == "..." {
					return "", nil, false
				}
			}
			spans = append(spans, ch.Span)
		default:
			return "", nil, false
		}
	}
	return c.sourceWord(tokens[1]), spans, true
}
