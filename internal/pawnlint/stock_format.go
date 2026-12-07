package pawnlint

import (
	"fmt"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Zero-based position in the source call. These are the direct Pawn-vararg
// APIs from the pinned AMXX SDK: vformat and vdformat read another argument
// vector. The hidden array return argument for fmt isn't a source variadic.
var stockFormatSlot = map[string]int{"format": 2, "formatex": 2, "fmt": 0}

func checkLiteralFormat(c *Context) {
	if c.language == nil || c.language.stockSymbols == nil {
		return
	}
	a := c.language.stockSymbols
	calls := map[syntax.Span]pawn.Reference{}
	for _, r := range a.References {
		if _, known := stockFormatSlot[r.Name]; !known || r.Location.File != 1 ||
			r.Namespace != pawn.ValueName || r.Guard != 0 || r.Status != pawn.Resolved || len(r.Candidates) != 1 ||
			r.MacroStatus != pawn.Unresolved || len(r.MacroCandidates) != 0 {
			continue
		}
		s, _ := a.Declaration(r.Candidates[0])
		if s.Kind == pawn.Native && s.Guard == 0 && s.Location.File > 1 &&
			a.Files[s.Location.File-1].Source.Name == "string.inc" {
			calls[syntax.Span(r.Location.Span)] = r
		}
	}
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
					c.checkFormatArguments(ref.Name, args)
				}
			}
		}
		for _, ch := range n.Children {
			visit(ch)
		}
	}
	visit(c.Tree.Root)
}

func (c *Context) checkFormatArguments(name string, args *syntax.Node) {
	var positional []*syntax.Node
	for _, ch := range args.Children {
		switch ch.Kind {
		case syntax.TokenNode:
			continue
		case syntax.NamedArgumentNode, syntax.ErrorNode, syntax.MissingNode:
			return
		}
		// '_' requests a default argument; its effective value/position is
		// not modeled by the direct source argument count.
		if ch.Kind == syntax.AtomNode {
			ts := c.significant(ch)
			if len(ts) == 1 && ts[0].Kind == syntax.Placeholder {
				return
			}
		}
		positional = append(positional, ch)
	}
	slot := stockFormatSlot[name]
	if len(positional) <= slot {
		return // A missing required parameter is the compiler's diagnostic.
	}
	format := positional[slot]
	if format.Kind != syntax.AtomNode {
		return
	}
	ts := c.significant(format)
	if len(ts) != 1 || ts[0].Kind != syntax.String || ts[0].Flags&(syntax.Packed|syntax.Raw|syntax.Malformed) != 0 {
		return
	}
	text := c.sourceWord(ts[0])
	if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
		return
	}
	specs, ok := parseFormatOperands(text[1 : len(text)-1])
	if !ok {
		return
	}
	operands := positional[slot+1:]
	if c.rule == LiteralFormatType {
		c.checkFormatOperandTypes(specs, operands)
	} else if len(operands) < len(specs) {
		c.Emit(ts[0].Span, fmt.Sprintf("%s format describes %d variadic arguments; only %d supplied", name, len(specs), len(operands)))
	}
}

// Source literals give narrow shape/tag evidence. Do not infer the effective
// type of a variable, expression, cast or a packed/raw string.
func (c *Context) checkFormatOperandTypes(specs []byte, operands []*syntax.Node) {
	for i := 0; i < min(len(specs), len(operands)); i++ {
		operand := operands[i]
		if operand.Kind != syntax.AtomNode {
			continue
		}
		tokens := c.significant(operand)
		if len(tokens) != 1 || tokens[0].Flags&(syntax.Packed|syntax.Raw|syntax.Malformed) != 0 {
			continue
		}
		token, spec := tokens[0], specs[i]
		var expected, actual string
		switch token.Kind {
		case syntax.String:
			if spec != 's' {
				expected, actual = "a scalar value", "a string literal"
			}
		case syntax.Integer, syntax.Character:
			if spec == 's' {
				expected, actual = "a string", "a scalar literal"
			}
		case syntax.Rational:
			if spec == 's' {
				expected, actual = "a string", "a rational literal"
			} else if spec != 'f' {
				expected, actual = "an integer cell", "a rational literal"
			}
		}
		if expected != "" {
			c.Emit(token.Span, fmt.Sprintf("Format operand %d for %%%c expects %s, not %s", i+1, spec, expected, actual))
		}
	}
}

// Recognize only the fixed-arity common subset of pinned AMXX atcprintf.
// Translation (%L, %l) can consume additional arguments from a dictionary.
// Other or escape-sensitive formats are left completely unclassified.
func countFormatOperands(format string) (int, bool) {
	specs, ok := parseFormatOperands(format)
	return len(specs), ok
}

func parseFormatOperands(format string) ([]byte, bool) {
	if strings.ContainsAny(format, "^\\\x00\r\n") {
		return nil, false
	}
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	var specs []byte
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i < len(format) && format[i] == '%' {
			continue
		}
		if i < len(format) && format[i] == '-' {
			i++
		}
		// Bound width and precision digit counts to avoid modeling
		// implementation-specific arithmetic overflow.
		start := i
		for i < len(format) && isDigit(format[i]) {
			i++
		}
		if i-start > 6 {
			return nil, false
		}
		if i < len(format) && format[i] == '.' {
			i++
			start = i
			for i < len(format) && isDigit(format[i]) {
				i++
			}
			if i-start > 6 {
				return nil, false
			}
		}
		if i == len(format) || !strings.ContainsRune("bcdiufxXsnN", rune(format[i])) {
			return nil, false
		}
		specs = append(specs, format[i])
	}
	return specs, true
}
