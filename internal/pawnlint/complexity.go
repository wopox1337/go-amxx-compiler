package pawnlint

import (
	"fmt"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const CyclomaticComplexity RuleID = "flow.cyclomatic-complexity"

type ComplexityVariant string

const (
	ComplexityClassic  ComplexityVariant = "classic"
	ComplexityModified ComplexityVariant = "modified"
)

const defaultComplexityMax = 20

// ComplexityOptions configure the opt-in rule independently from its severity.
// Nil Max uses 20; 0 is an explicit threshold. Empty Variant uses classic.
type ComplexityOptions struct {
	Max     *int              `json:"max,omitempty"`
	Variant ComplexityVariant `json:"variant,omitempty"`
}

type complexitySettings struct {
	max     int
	variant ComplexityVariant
}

func (opts ComplexityOptions) resolve() (complexitySettings, error) {
	out := complexitySettings{max: defaultComplexityMax, variant: ComplexityClassic}
	if opts.Max != nil {
		out.max = *opts.Max
		if out.max < 0 {
			return complexitySettings{}, fmt.Errorf("complexity.max must be a nonnegative integer")
		}
	}
	switch opts.Variant {
	case "":
	case ComplexityClassic, ComplexityModified:
		out.variant = opts.Variant
	default:
		return complexitySettings{}, fmt.Errorf("invalid complexity.variant %q; expected classic or modified", opts.Variant)
	}
	return out, nil
}

func checkCyclomaticComplexity(c *Context) {
	for _, fn := range c.Tree.Root.Children {
		if fn.Kind != syntax.FunctionNode || !c.Definite(fn.Span) {
			continue
		}
		name, spot, body := complexityFunction(c, fn)
		if body == nil {
			continue
		}
		score := 1 + complexityBranches(c, body)
		if score > c.complexity.max {
			c.Emit(spot, fmt.Sprintf("Function %q has cyclomatic complexity %d (maximum %d)", name, score, c.complexity.max))
		}
	}
}

// A routine definition has one body after its parameter list (block or single
// statement); native aliases and declarations without bodies are not routines.
func complexityFunction(c *Context, fn *syntax.Node) (string, syntax.Span, *syntax.Node) {
	var name, op syntax.Item
	var operator, hasParameters bool
	for _, child := range fn.Children {
		switch {
		case child.Kind == syntax.ParametersNode:
			hasParameters = true
		case child.Kind == syntax.TokenNode:
			if hasParameters {
				continue
			}
			token := c.Tree.Lexed.Items[child.Token]
			if token.Kind.IsTrivia() {
				continue
			}
			switch c.sourceWord(token) {
			case "native", "forward":
				return "", syntax.Span{}, nil
			case "operator":
				operator, op = true, token
			}
			name = token
		case hasParameters && child.Kind != syntax.ImplicitEndNode:
			if operator && name.End > op.End {
				span := syntax.Span{Start: op.Start, End: name.End}
				return string(c.Tree.Lexed.Bytes(span)), span, child
			}
			if name.Kind == syntax.Identifier {
				return c.sourceWord(name), name.Span, child
			}
		}
	}
	return "", syntax.Span{}, nil
}

func complexityBranches(c *Context, n *syntax.Node) int {
	var score int
	switch n.Kind {
	case syntax.TokenNode, syntax.ImplicitEndNode:
		return 0
	case syntax.IfNode, syntax.LoopNode, syntax.TernaryNode:
		score = 1
	case syntax.BinaryNode:
		for _, child := range n.Children {
			if child.Kind == syntax.TokenNode {
				switch c.sourceWord(c.Tree.Lexed.Items[child.Token]) {
				case "&&", "||":
					score = 1
				}
			}
		}
	case syntax.SwitchNode:
		// In classic mode a Pawn case arm is one branch, whether it
		// lists one constant, a comma list or a range. Default is not
		// an additional branch. In modified mode count only the switch.
		if c.complexity.variant == ComplexityModified {
			score = 1
		}
	case syntax.CaseNode:
		if c.complexity.variant == ComplexityClassic {
			if first, ok := c.firstToken(n.Span); ok && c.sourceWord(first) == "case" {
				score = 1
			}
		}
		// Case labels are compile-time values. Walk the arm body
		// only, not the preceding label expressions.
		for i := len(n.Children) - 1; i >= 0; i-- {
			child := n.Children[i]
			if child.Kind != syntax.TokenNode && child.Kind != syntax.ImplicitEndNode {
				return score + complexityBranches(c, child)
			}
		}
		return score
	}
	for _, child := range n.Children {
		score += complexityBranches(c, child)
	}
	return score
}
