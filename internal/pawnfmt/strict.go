package pawnfmt

import (
	"bytes"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

// Strict layout is only appropriate for unambiguous source with no
// unmodelled preprocessing or line-sensitive operations. Keep the usual
// whitespace-only profiles available for everything else.
func formatStrict(name string, source []byte, opts Options, proveAMXX bool) (Result, error) {
	noChange := Result{Source: source, Withheld: true}
	if bytes.IndexByte(source, 0) >= 0 {
		return noChange, nil
	}
	parse := func(src []byte) (syntax.Tree, bool) {
		tree := syntax.Parse(name, src, opts.Parse)
		first := len(tree.Lexed.Directives) > 0 && tree.Lexed.Directives[0].Name == "include"
		for i, d := range tree.Lexed.Directives {
			if d.Continued || !(d.Name == "pragma" && knownPragma(tree.Lexed.Bytes(d.Span)) || (first && i == 0 && proveAMXX)) {
				return syntax.Tree{}, false
			}
		}
		if first {
			mirror := verifiedMirror(tree.Lexed)
			if mirror == nil {
				return syntax.Tree{}, false
			}
			tree = syntax.Parse(name, mirror, opts.Parse)
		}
		if len(tree.Diagnostics) != 0 || len(tree.Lexed.Diagnostics) != 0 {
			return syntax.Tree{}, false
		}
		for _, t := range tree.Lexed.Items {
			word := string(tree.Lexed.Bytes(t.Span))
			if t.Kind == syntax.Unknown || t.Kind == syntax.LineContinuation ||
				t.Flags&(syntax.Uncertain|syntax.Malformed) != 0 ||
				word == "assert" || (t.Kind == syntax.Identifier &&
				(strings.HasPrefix(word, "__") || word == "charsmax")) {
				return syntax.Tree{}, false
			}
		}
		return tree, true
	}

	before, ok := parse(source)
	if !ok {
		return noChange, nil
	}
	layout := strictLayout{lex: before.Lexed, semis: map[int]bool{}, before: map[int]string{}, after: map[int]string{}}
	layout.walk(before.Root)
	formatted := layout.apply(source)

	// Reindent after physically moving braces. Use the existing formatter
	// on the selected snapshot, without applying its optional inline-brace
	// pass which would conflict with canonical Allman layout.
	indent := opts
	indent.Strict = false
	indent.Braces = PreserveBraces
	reindented, err := format(name, formatted, indent, proveAMXX)
	if err != nil {
		return Result{}, err
	}
	if reindented.Withheld {
		return noChange, nil
	}
	formatted = reindented.Source
	after, ok := parse(formatted)
	if !ok || !strictEquivalent(before, after, source, formatted) {
		return noChange, nil
	}
	if bytes.Equal(source, formatted) {
		return Result{Source: source}, nil
	}
	return Result{Source: formatted, Edits: []Edit{{
		Span: syntax.Span{Start: 0, End: len(source)}, Text: string(formatted),
	}}}, nil
}

type strictLayout struct {
	lex           syntax.Result
	semis         map[int]bool
	before, after map[int]string
}

const lineGap = "\n"

func (l *strictLayout) walk(n *syntax.Node) {
	if n.Kind == syntax.ImplicitEndNode {
		// Parser records the position immediately after the final consumed
		// token, before any trailing whitespace or comment.
		if len(n.Children) == 0 {
			l.semis[n.Start] = true
		}
		return
	}
	if n.Kind == syntax.DirectiveNode {
		return
	}
	for _, c := range n.Children {
		if c.Kind != syntax.TokenNode {
			l.walk(c)
			continue
		}
		word := string(l.lex.Bytes(c.Span))
		switch n.Kind {
		case syntax.BlockNode, syntax.EnumNode:
			if word == "{" {
				l.before[c.Start] = lineGap
				l.after[c.End] = lineGap
			} else if word == "}" {
				l.before[c.Start] = lineGap
				// Place a following else on its own line; the separator
				// after a block is otherwise already determined by CST.
			}
		case syntax.ParametersNode, syntax.ArgumentsNode:
			if word == "(" {
				l.before[c.Start] = ""
				l.after[c.End] = ""
			} else if word == ")" {
				l.before[c.Start] = ""
			}
		case syntax.GroupNode:
			if word == "(" {
				l.after[c.End] = ""
			} else if word == ")" {
				l.before[c.Start] = ""
			}
		case syntax.BinaryNode, syntax.ComparisonNode, syntax.TernaryNode:
			if l.lex.Items[c.Token].Kind == syntax.Operator || word == ":" || word == "?" {
				l.before[c.Start], l.after[c.End] = " ", " "
			}
		case syntax.DeclaratorNode, syntax.ParameterNode:
			if word == "=" {
				l.before[c.Start], l.after[c.End] = " ", " "
			}
		}
		if word == "," {
			l.before[c.Start], l.after[c.End] = "", " "
		} else if word == ";" {
			l.before[c.Start], l.after[c.End] = "", " "
		} else if word == "else" || (word == "(" && n.Kind == syntax.LoopNode) {
			l.before[c.Start] = " "
		}
	}
	// In the CST a control group's opening paren belongs to the group;
	// it needs a separator unlike ordinary argument and parameter lists.
	if n.Kind == syntax.IfNode || n.Kind == syntax.LoopNode || n.Kind == syntax.SwitchNode {
		for _, c := range n.Children {
			if c.Kind == syntax.GroupNode {
				l.before[c.Start] = " "
			}
		}
	}
}

func (l *strictLayout) apply(source []byte) []byte {
	eol := "\n"
	if i := bytes.IndexAny(source, "\r\n"); i >= 0 && source[i] == '\r' {
		eol = "\r"
		if i+1 < len(source) && source[i+1] == '\n' {
			eol = "\r\n"
		}
	}
	var out []byte
	var prior *syntax.Item
	// Keep complete directives indivisible, including their original bytes:
	// the verified mirror may spell the include differently internally.
	directives := map[int]int{}
	for _, d := range l.lex.Directives {
		directives[d.Start] = d.End
	}
	directiveEnd := -1
	for _, t := range l.lex.Items {
		if t.Start < directiveEnd || t.Kind == syntax.LineBreak || t.Kind == syntax.Whitespace || t.Kind == syntax.EOF {
			continue
		}
		if end, ok := directives[t.Start]; ok {
			directiveEnd = end
			t.End = end
		}
		if prior != nil {
			raw := source[prior.End:t.Start]
			out = l.gap(out, *prior, t, raw, source, eol, directives)
		} else {
			out = append(out, source[:t.Start]...)
		}
		out = append(out, source[t.Start:t.End]...)
		prior = &t
		if l.semis[t.End] {
			out = append(out, ';')
		}
	}
	if prior == nil {
		return bytes.Clone(source)
	}
	out = append(out, source[prior.End:]...)
	return out
}

func (l *strictLayout) gap(out []byte, a, b syntax.Item, raw, source []byte, eol string, directives map[int]int) []byte {
	// Comments and directives are opaque. Preserve which line they are on
	// relative to adjacent tokens and keep all their internal bytes.
	if a.Kind.IsTrivia() || b.Kind.IsTrivia() || directives[a.Start] != 0 || directives[b.Start] != 0 {
		return append(out, raw...)
	}
	left, right := string(source[a.Start:a.End]), string(source[b.Start:b.End])
	before, hasBefore := l.before[b.Start]
	after, hasAfter := l.after[a.End]
	if (before == lineGap || after == lineGap) && left == "{" && right == "}" {
		return out
	}
	if before == lineGap || after == lineGap || (left == "}" && right == "else") {
		return append(out, eol...)
	}
	if bytes.ContainsAny(raw, "\r\n") {
		// Preserve continuation layout and at most one intentional blank
		// line. Existing indentation is recomputed by the CST pass where
		// supported; preserve wrapped expression indentation here.
		tail := raw[bytes.LastIndexAny(raw, "\r\n")+1:]
		lines := bytes.Count(raw, []byte("\n"))
		lines += bytes.Count(raw, []byte("\r")) - bytes.Count(raw, []byte("\r\n"))
		for i := 0; i < min(lines, 2); i++ {
			out = append(out, eol...)
		}
		return append(out, tail...)
	}
	switch {
	case hasBefore:
		return append(out, before...)
	case hasAfter:
		return append(out, after...)
	case len(raw) != 0:
		return append(out, ' ')
	default:
		return out
	}
}

// Compare the entire normalized syntax tree, not just tokens. The sole
// permitted significant-token difference is making a parser-proven implicit
// terminator explicit. Token and comment spellings are compared separately
// from their physical positions.
func strictEquivalent(before, after syntax.Tree, src, formatted []byte) bool {
	skip := func(r syntax.Result, n *syntax.Node) bool {
		if n.Kind != syntax.TokenNode {
			return false
		}
		k := r.Items[n.Token].Kind
		return k == syntax.Whitespace || k == syntax.LineBreak
	}
	var same func(*syntax.Node, *syntax.Node) bool
	same = func(x, y *syntax.Node) bool {
		if x.Kind == syntax.ImplicitEndNode {
			if y.Kind != syntax.TokenNode {
				return false
			}
			t := after.Lexed.Items[y.Token]
			return t.Kind == syntax.Punctuation && t.Flags == 0 &&
				bytes.Equal(formatted[t.Start:t.End], []byte(";"))
		}
		if x.Kind != y.Kind || x.Detail != y.Detail {
			return false
		}
		if x.Kind == syntax.TokenNode {
			a, b := before.Lexed.Items[x.Token], after.Lexed.Items[y.Token]
			return a.Kind == b.Kind && a.Flags == b.Flags &&
				bytes.Equal(src[a.Start:a.End], formatted[b.Start:b.End])
		}
		i, j := 0, 0
		for {
			for i < len(x.Children) && skip(before.Lexed, x.Children[i]) {
				i++
			}
			for j < len(y.Children) && skip(after.Lexed, y.Children[j]) {
				j++
			}
			if i == len(x.Children) || j == len(y.Children) {
				return i == len(x.Children) && j == len(y.Children)
			}
			if !same(x.Children[i], y.Children[j]) {
				return false
			}
			i++
			j++
		}
	}
	return same(before.Root, after.Root)
}
