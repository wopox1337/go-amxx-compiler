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
	count, ok := countFormatOperands(text[1 : len(text)-1])
	actual := len(positional) - slot - 1
	if ok && actual < count {
		c.Emit(ts[0].Span, fmt.Sprintf("%s format describes %d variadic arguments; only %d supplied", name, count, actual))
	}
}

// Recognize only the fixed-arity common subset of pinned AMXX atcprintf.
// Translation (%L, %l) can consume additional arguments from a dictionary.
// Other or escape-sensitive formats are left completely unclassified.
func countFormatOperands(format string) (int, bool) {
	if strings.ContainsAny(format, "^\\\x00\r\n") {
		return 0, false
	}
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	var count int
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
			return 0, false
		}
		if i < len(format) && format[i] == '.' {
			i++
			start = i
			for i < len(format) && isDigit(format[i]) {
				i++
			}
			if i-start > 6 {
				return 0, false
			}
		}
		if i == len(format) || !strings.ContainsRune("bcdiufxXsnN", rune(format[i])) {
			return 0, false
		}
		count++
	}
	return count, true
}
