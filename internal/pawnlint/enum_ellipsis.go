package pawnlint

import (
	"fmt"
	"strconv"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

const EnumInitializerEllipsis RuleID = "amxx.enum-initializer-ellipsis"

// checkEnumInitializerEllipsis covers the narrow AMXX #927 case where
// a single non-zero scalar followed by an outer ellipsis is used with
// a plain enum layout. Ordinary numeric extents and per-field braces
// have different semantics; do not infer them from an enum value.
func checkEnumInitializerEllipsis(c *Context) {
	m := c.language
	if m == nil || m.symbols == nil || len(c.Tree.Diagnostics) != 0 || len(c.Tree.Lexed.Diagnostics) != 0 {
		return
	}
	enumRoots := map[pawn.Span]struct{}{}
	for _, enum := range c.Tree.Root.Children {
		if enum.Kind != syntax.EnumNode || !c.Definite(enum.Span) {
			continue
		}
		tokens := c.significant(enum)
		var root syntax.Item
		switch {
		case len(tokens) >= 4 && tokens[1].Kind == syntax.Identifier && c.sourceWord(tokens[2]) == "{":
			root = tokens[1]
		case len(tokens) >= 6 && tokens[3].Kind == syntax.Identifier &&
			c.sourceWord(tokens[1]) == "_" && c.sourceWord(tokens[2]) == ":" && c.sourceWord(tokens[4]) == "{":
			root = tokens[3]
		default:
			continue
		}
		fields := semanticChildren(enum)
		if len(fields) < 2 {
			continue
		}
		allScalars := true
		for _, field := range fields {
			words := c.significant(field)
			if field.Kind != syntax.EnumMemberNode || len(semanticChildren(field)) != 0 ||
				len(words) != 1 || words[0].Kind != syntax.Identifier {
				allScalars = false
				break
			}
		}
		if allScalars {
			enumRoots[pawn.Span(root.Span)] = struct{}{}
		}
	}

	extents := map[syntax.Span]string{}
	for _, ref := range m.symbols.References {
		if ref.Location.File != 1 || ref.Guard != 0 || ref.Namespace != pawn.ValueName ||
			ref.Status != pawn.Resolved || ref.MacroStatus != pawn.Unresolved || len(ref.Candidates) != 1 {
			continue
		}
		decl, ok := m.symbols.Declaration(ref.Candidates[0])
		_, root := enumRoots[decl.Location.Span]
		if ok && root && decl.Kind == pawn.Constant && decl.Location.File == 1 &&
			decl.Guard == 0 && decl.Location.End <= ref.Location.Start {
			extents[syntax.Span(ref.Location.Span)] = ref.Name
		}
	}

	for _, group := range c.Tree.Root.Children {
		if group.Kind != syntax.VariableNode || !c.Definite(group.Span) {
			continue
		}
		for _, decl := range semanticChildren(group) {
			nodes := semanticChildren(decl)
			if decl.Kind != syntax.DeclaratorNode || !c.Definite(decl.Span) || len(nodes) != 2 ||
				nodes[0].Kind != syntax.IndexNode || nodes[1].Kind != syntax.InitializerNode {
				continue
			}
			dim := semanticChildren(nodes[0])
			if len(dim) != 1 || dim[0].Kind != syntax.AtomNode {
				continue
			}
			name := extents[dim[0].Span]
			if name == "" {
				continue
			}
			values := semanticChildren(nodes[1])
			tokens := c.significant(nodes[1])
			if len(values) != 2 || values[1].Kind != syntax.AtomNode || len(tokens) != 3 ||
				c.sourceWord(tokens[0]) != "{" || c.sourceWord(tokens[1]) != "," || c.sourceWord(tokens[2]) != "}" ||
				c.sourceWordFromSpan(values[1].Span) != "..." {
				continue
			}
			seed, err := strconv.ParseInt(c.sourceWordFromSpan(values[0].Span), 10, 32)
			if err != nil || seed == 0 || (values[0].Kind != syntax.AtomNode && values[0].Kind != syntax.UnaryNode) {
				continue
			}
			c.Emit(values[1].Span, fmt.Sprintf("Ellipsis does not repeat the last scalar across the remaining %q enum fields; list the fields explicitly or use a numeric array extent", name))
		}
	}
}

func (c *Context) sourceWordFromSpan(span syntax.Span) string {
	return string(c.Tree.Lexed.Bytes(span))
}
