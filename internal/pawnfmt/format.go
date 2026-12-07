// Package pawnfmt formats verified whitespace in raw AMX Mod X Pawn source.
// It does not expand macros, load includes, or recover malformed syntax.
package pawnfmt

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

type IndentStyle string

const (
	Spaces IndentStyle = "spaces"
	Tabs   IndentStyle = "tabs"
)

type BraceStyle string

const (
	// PreserveBraces leaves existing horizontal gaps and brace line positions.
	PreserveBraces BraceStyle = "preserve"
	// SpaceBraces uses one space before eligible inline statement-block and
	// enum opening braces. Newlines and all other braces stay put.
	SpaceBraces BraceStyle = "space"
)

type Options struct {
	// Indent defaults to four spaces. Tabs uses one tab per CST indent level.
	Indent IndentStyle
	Width  int
	Braces BraceStyle
	Parse  syntax.ParseOptions
	// TightSemicolons removes safe horizontal gaps before existing semicolons.
	TightSemicolons bool
	// Strict opts into verified layout changes and explicit statement terminators.
	Strict bool
}

// Edit replaces a verified range of original source. Non-strict profiles
// only replace horizontal whitespace. An empty span
// represents insertion. Edits are sorted, nonoverlapping original byte ranges.
type Edit struct {
	syntax.Span
	Text string
}

// Result returns the formatted bytes, verified edits and whether the reparsing
// guard rejected the proposed edits. Source is unchanged if no edits succeed.
type Result struct {
	Source   []byte
	Edits    []Edit
	Withheld bool
}

// Format edits known CST indentation and, optionally, safe brace and semicolon gaps.
// Only the explicitly selected strict preset can change physical lines or add terminators.
func Format(name string, source []byte, opts Options) (Result, error) {
	return format(name, source, opts, false)
}

func format(name string, source []byte, opts Options, proveAMXX bool) (Result, error) {
	if opts.Indent == "" {
		opts.Indent = Spaces
	}
	if opts.Width == 0 {
		opts.Width = 4
	}
	if opts.Braces == "" {
		opts.Braces = PreserveBraces
	}
	switch {
	case opts.Indent != Spaces && opts.Indent != Tabs:
		return Result{}, fmt.Errorf("unknown indent style %q", opts.Indent)
	case opts.Width < 1 || opts.Width > 16:
		return Result{}, fmt.Errorf("indent width must be from 1 to 16")
	case opts.Braces != PreserveBraces && opts.Braces != SpaceBraces:
		return Result{}, fmt.Errorf("unknown brace style %q", opts.Braces)
	}
	if opts.Strict {
		return formatStrict(name, source, opts, proveAMXX)
	}
	original := syntax.Parse(name, source, opts.Parse)
	tree := original
	resolved := false
	if proveAMXX {
		if mirror := verifiedMirror(original.Lexed); mirror != nil {
			tree = syntax.Parse(name, mirror, opts.Parse)
			resolved = true
		}
	}
	unit := "\t"
	if opts.Indent == Spaces {
		unit = strings.Repeat(" ", opts.Width)
	}
	p := planner{lex: tree.Lexed, opts: opts, unit: unit, levels: []string{""},
		unsafe: make([]int, len(tree.Lexed.LineStarts)+1),
		lines:  make([]syntax.Span, len(tree.Lexed.LineStarts))}
	for i, start := range p.lex.LineStarts {
		if i == 0 && bytes.HasPrefix(source, []byte{0xef, 0xbb, 0xbf}) {
			start += 3
		}
		end := start
		for end < len(source) && (source[end] == ' ' || source[end] == '\t') {
			end++
		}
		p.lines[i] = syntax.Span{Start: start, End: end}
	}
	for _, d := range original.Lexed.Directives {
		p.blockLines(d.Span)
		if d.Name == "define" || d.Name == "include" || d.Name == "tryinclude" {
			p.macros = true
		}
	}
	for _, t := range p.lex.Items {
		// charsmax is the only function-like macro in the pinned include
		// closure. Never touch its physical lines in resolved mode. Source
		// pattern macros disqualify the opt-in before reaching this point.
		if resolved && t.Kind == syntax.Identifier && string(p.lex.Bytes(t.Span)) == "charsmax" {
			p.blockLines(t.Span)
		}
		if t.Kind == syntax.Unknown || t.Flags&(syntax.Uncertain|syntax.Malformed) != 0 {
			p.blockLines(t.Span)
		}
		if t.Kind == syntax.LineContinuation {
			p.blockLines(t.Span)
			// A continuation consumes the newline and joins the next line.
			p.blockLines(syntax.Span{Start: t.End, End: t.End})
		}
		// In addition to leaving multiline literals/comments untouched, keep
		// text on their ending physical line byte-for-byte unchanged.
		if t.End > t.Start && p.line(t.Start) != p.line(t.End-1) &&
			(t.Kind == syntax.String || t.Kind == syntax.Character || t.Kind == syntax.BlockComment || t.Kind == syntax.LineComment) {
			p.blockLines(t.Span)
		}
	}
	p.markSyntaxBoundaries(tree.Root)
	for i := 1; i < len(p.unsafe); i++ {
		p.unsafe[i] += p.unsafe[i-1]
	}
	p.visit(tree.Root, 0)
	if opts.TightSemicolons && (!p.macros || resolved) {
		p.tightenSemicolons()
	}
	if len(p.edits) == 0 {
		return Result{Source: source}, nil
	}
	sort.Slice(p.edits, func(i, j int) bool { return p.edits[i].Start < p.edits[j].Start })
	var formatted []byte
	at := 0
	for _, e := range p.edits {
		if e.Start < at {
			return Result{Source: source, Withheld: true}, nil
		}
		formatted = append(formatted, source[at:e.Start]...)
		formatted = append(formatted, e.Text...)
		at = e.End
	}
	formatted = append(formatted, source[at:]...)
	after := syntax.Parse(name, formatted, opts.Parse)
	if !equivalent(original, after) {
		return Result{Source: source, Withheld: true}, nil
	}
	if resolved {
		mirror := verifiedMirror(after.Lexed)
		if mirror == nil || !equivalent(tree, syntax.Parse(name, mirror, opts.Parse)) {
			return Result{Source: source, Withheld: true}, nil
		}
	}
	return Result{Source: formatted, Edits: p.edits}, nil
}

type planner struct {
	lex    syntax.Result
	opts   Options
	unsafe []int
	lines  []syntax.Span
	unit   string
	levels []string
	macros bool
	edits  []Edit
}

func (p *planner) line(offset int) int {
	return sort.Search(len(p.lex.LineStarts), func(i int) bool { return p.lex.LineStarts[i] > offset }) - 1
}

func (p *planner) blockLines(span syntax.Span) {
	first := p.line(span.Start)
	last := p.line(max(span.Start, span.End-1))
	p.unsafe[first]++
	p.unsafe[last+1]--
}

func (p *planner) markSyntaxBoundaries(n *syntax.Node) {
	switch n.Kind {
	case syntax.ConditionalNode, syntax.ErrorNode, syntax.MissingNode:
		p.blockLines(n.Span)
		return
	}
	for _, c := range n.Children {
		if c.Kind == syntax.MissingNode || c.Kind == syntax.ErrorNode {
			// Do not reindent a damaged construct's own lines.
			if n.Kind != syntax.FileNode && n.Kind != syntax.BlockNode {
				p.blockLines(n.Span)
				return
			}
			if n.Kind == syntax.BlockNode && c.Kind == syntax.MissingNode {
				// A missing block delimiter makes its entire indent ambiguous.
				p.blockLines(n.Span)
				return
			}
		}
		p.markSyntaxBoundaries(c)
	}
}

func (p *planner) visit(n *syntax.Node, depth int) {
	switch n.Kind {
	case syntax.DirectiveNode, syntax.ConditionalNode, syntax.ErrorNode, syntax.MissingNode, syntax.ImplicitEndNode:
		return
	case syntax.TokenNode:
		t := p.lex.Items[n.Token]
		if !t.Kind.IsTrivia() && t.Kind != syntax.EOF || t.Kind == syntax.LineComment || t.Kind == syntax.BlockComment {
			p.indent(t.Start, depth)
		}
		return
	case syntax.ParametersNode, syntax.ArgumentsNode, syntax.GroupNode, syntax.IndexNode, syntax.InitializerNode,
		syntax.ParameterNode, syntax.DeclaratorNode, syntax.EnumMemberNode,
		syntax.AtomNode, syntax.UnaryNode, syntax.BinaryNode, syntax.ComparisonNode, syntax.CallNode,
		syntax.TernaryNode, syntax.StringConcatNode, syntax.NamedArgumentNode:
		// Format the first line at the enclosing indentation, but leave
		// manually wrapped/aligned expressions and formals alone.
		p.indent(n.Start, depth)
		return
	}
	inBraces := false
	for i, c := range n.Children {
		d := depth
		switch n.Kind {
		case syntax.BlockNode, syntax.EnumNode:
			if p.isToken(c, "}") {
				inBraces = false
			}
			if inBraces {
				d++
			}
		case syntax.IfNode, syntax.LoopNode, syntax.SwitchNode, syntax.CaseNode, syntax.FunctionNode:
			if p.isBody(n, i) {
				d++
			}
		}
		p.visit(c, d)
		if (n.Kind == syntax.BlockNode || n.Kind == syntax.EnumNode) && p.isToken(c, "{") {
			p.inlineBrace(c.Token)
			inBraces = true
		}
	}
}

func (p *planner) isBody(n *syntax.Node, index int) bool {
	c := n.Children[index]
	switch c.Kind {
	case syntax.IfNode:
		if n.Kind == syntax.IfNode {
			// A conventional inline "else if" is parsed as an IfNode
			// nested in the else arm, but its branch body should align
			// with the original if's body. A separate-line if remains a
			// normally indented nested statement.
			for i := index - 1; i >= 0; i-- {
				previous := n.Children[i]
				if previous.Kind != syntax.TokenNode || !p.lex.Items[previous.Token].Kind.IsTrivia() {
					return !p.isToken(previous, "else") || p.line(previous.Start) != p.line(c.Start)
				}
			}
		}
		return true
	case syntax.LoopNode, syntax.SwitchNode, syntax.StatementNode, syntax.JumpNode, syntax.LabelNode:
		return true
	case syntax.VariableNode:
		if n.Kind != syntax.LoopNode {
			return true
		}
		// A for-header variable is immediately inside the opening paren;
		// the body, even if it is another declaration, is outside it.
		for _, previous := range n.Children[:index] {
			if p.isToken(previous, ")") {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func (p *planner) isToken(n *syntax.Node, spelling string) bool {
	return n.Kind == syntax.TokenNode && string(p.lex.Bytes(p.lex.Items[n.Token].Span)) == spelling
}

func (p *planner) indent(offset, depth int) {
	line := p.line(offset)
	if p.unsafe[line] != 0 {
		return
	}
	span := p.lines[line]
	if span.End != offset {
		return
	}
	for len(p.levels) <= depth {
		p.levels = append(p.levels, p.levels[len(p.levels)-1]+p.unit)
	}
	p.edit(span.Start, span.End, p.levels[depth])
}

func (p *planner) tightenSemicolons() {
	for i := 2; i < len(p.lex.Items); i++ {
		tok, gap, left := p.lex.Items[i], p.lex.Items[i-1], p.lex.Items[i-2]
		if tok.Kind != syntax.Punctuation || string(p.lex.Bytes(tok.Span)) != ";" ||
			gap.Kind != syntax.Whitespace || left.Kind.IsTrivia() {
			continue
		}
		line := p.line(tok.Start)
		if p.unsafe[line] != 0 || p.line(left.End-1) != line ||
			left.End != gap.Start || gap.End != tok.Start || !horizontalOnly(p.lex.Bytes(gap.Span)) {
			continue
		}
		p.edit(gap.Start, gap.End, "")
	}
}

func (p *planner) inlineBrace(index int) {
	if p.opts.Braces != SpaceBraces || p.macros || index == 0 {
		return
	}
	open := p.lex.Items[index]
	line := p.line(open.Start)
	if p.unsafe[line] != 0 {
		return
	}
	i := index - 1
	if p.lex.Items[i].Kind == syntax.Whitespace {
		i--
	}
	if i < 0 {
		return
	}
	previous := p.lex.Items[i]
	// Do not rewrite a comment boundary or the first brace on a line.
	if previous.Kind.IsTrivia() || p.line(previous.End-1) != line ||
		!horizontalOnly(p.lex.Source[previous.End:open.Start]) {
		return
	}
	p.edit(previous.End, open.Start, " ")
}

func horizontalOnly(raw []byte) bool {
	for _, b := range raw {
		if b != ' ' && b != '\t' {
			return false
		}
	}
	return true
}

func (p *planner) edit(start, end int, replace string) {
	if string(p.lex.Source[start:end]) != replace {
		p.edits = append(p.edits, Edit{Span: syntax.Span{Start: start, End: end}, Text: replace})
	}
}
