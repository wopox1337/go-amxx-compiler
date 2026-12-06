package pawnfmt

import (
	"bytes"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

// equivalent checks the lexer and CST independently. This is intentionally more
// conservative than matching a token hash: continuation bytes, comments,
// physical line numbers, flags, and implicit terminator nodes all matter.
func equivalent(before, after syntax.Tree) bool {
	a, b := before.Lexed, after.Lexed
	if len(a.LineStarts) != len(b.LineStarts) || len(a.Directives) != len(b.Directives) ||
		len(a.Diagnostics) != len(b.Diagnostics) || len(before.Diagnostics) != len(after.Diagnostics) {
		return false
	}
	for i, x := range a.Directives {
		y := b.Directives[i]
		if x.Name != y.Name || x.Continued != y.Continued || !bytes.Equal(a.Bytes(x.Span), b.Bytes(y.Span)) {
			return false
		}
	}
	ai, bi, al, bl := 0, 0, 0, 0
	for {
		for ai < len(a.Items) && a.Items[ai].Kind == syntax.Whitespace {
			ai++
		}
		for bi < len(b.Items) && b.Items[bi].Kind == syntax.Whitespace {
			bi++
		}
		if ai == len(a.Items) || bi == len(b.Items) {
			break
		}
		x, y := a.Items[ai], b.Items[bi]
		for al+1 < len(a.LineStarts) && a.LineStarts[al+1] <= x.Start {
			al++
		}
		for bl+1 < len(b.LineStarts) && b.LineStarts[bl+1] <= y.Start {
			bl++
		}
		if al != bl || x.Kind != y.Kind || x.Flags != y.Flags || !bytes.Equal(a.Bytes(x.Span), b.Bytes(y.Span)) {
			return false
		}
		ai++
		bi++
	}
	return ai == len(a.Items) && bi == len(b.Items) && sameShape(a, b, before.Root, after.Root)
}

func sameShape(a, b syntax.Result, x, y *syntax.Node) bool {
	if x.Kind != y.Kind || x.Detail != y.Detail {
		return false
	}
	skippable := func(r syntax.Result, n *syntax.Node) bool {
		return n.Kind == syntax.TokenNode && r.Items[n.Token].Kind == syntax.Whitespace
	}
	i, j := 0, 0
	for {
		for i < len(x.Children) && skippable(a, x.Children[i]) {
			i++
		}
		for j < len(y.Children) && skippable(b, y.Children[j]) {
			j++
		}
		if i == len(x.Children) || j == len(y.Children) {
			return i == len(x.Children) && j == len(y.Children)
		}
		if !sameShape(a, b, x.Children[i], y.Children[j]) {
			return false
		}
		i++
		j++
	}
}
