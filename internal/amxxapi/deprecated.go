package amxxapi

import (
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Only adjacent literal annotations are associated. In particular, a pragma
// above another declaration or a branch boundary is never carried forward.
func deprecated(f pawn.File, start int) *Deprecation {
	src := f.Source.Text
	lastDirective := sort.Search(len(f.Directives), func(i int) bool { return f.Directives[i].Start >= start }) - 1
	if lastDirective >= 0 {
		d := f.Directives[lastDirective]
		if d.Name == "pragma" && !d.Continued && adjacent(src, d.End, start) {
			line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(src[d.Start:d.End]), "#"))
			if word, rest := popWord(line); word == "pragma" {
				if name, message := popWord(rest); name == "deprecated" {
					return &Deprecation{Source: "pragma", Message: message}
				}
			}
		}
	}
	i := sort.Search(len(f.Tokens), func(i int) bool { return f.Tokens[i].Start >= start }) - 1
	for ; i >= 0; i-- {
		t := f.Tokens[i]
		switch t.Kind {
		case pawn.TokenWhitespace, pawn.TokenLineBreak:
			continue
		case pawn.TokenBlockComment:
			comment := src[t.Start:t.End]
			lineStart := strings.LastIndexByte(src[:t.Start], '\n') + 1
			if strings.TrimSpace(src[lineStart:t.Start]) != "" || !adjacent(src, t.End, start) ||
				!strings.HasPrefix(comment, "/**") || !strings.HasSuffix(comment, "*/") {
				return nil
			}
			comment = strings.TrimSuffix(comment, "*/")
			comment = strings.TrimPrefix(comment, "/**")
			for line := range strings.SplitSeq(comment, "\n") {
				tag, message := popWord(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*")))
				if tag == "@deprecated" {
					return &Deprecation{Source: "doc-comment", Message: message}
				}
			}
		}
		break
	}
	return nil
}

func popWord(s string) (string, string) {
	if i := strings.IndexAny(s, " \t\r\n"); i >= 0 {
		return s[:i], strings.TrimSpace(s[i:])
	}
	return s, ""
}

func adjacent(src string, end, start int) bool {
	if end > start {
		return false
	}
	gap := src[end:start]
	return strings.TrimSpace(gap) == "" && strings.Count(gap, "\n") <= 1
}

// NativeDeprecation returns the source annotation on a native's exact bound
// declaration in a translation-unit analysis. The caller must establish that
// the symbol is visible and the preprocessor inputs are known; this helper does
// not resolve a name or claim its availability by itself.
func NativeDeprecation(a *pawn.Analysis, id pawn.SymbolID) (Deprecation, bool) {
	s, ok := a.Declaration(id)
	if !ok || s.Kind != pawn.Native || s.Location.File <= 0 || int(s.Location.File) > len(a.Files) {
		return Deprecation{}, false
	}
	f := a.Files[s.Location.File-1]
	var visit func(*pawn.Node) *Deprecation
	visit = func(n *pawn.Node) *Deprecation {
		if n == nil || n.Location.Start > s.Location.Start || n.Location.End < s.Location.End {
			return nil
		}
		if n.Kind == pawn.NodeFunction {
			for _, declared := range n.Symbols {
				if declared == id && clean(f, n.Location.Span) {
					return deprecated(f, n.Location.Start)
				}
			}
			return nil
		}
		if n.Kind == pawn.NodeFile || n.Kind == pawn.NodeConditional || n.Kind == pawn.NodeBranch {
			for _, child := range n.Children {
				if d := visit(child); d != nil {
					return d
				}
			}
		}
		return nil
	}
	if d := visit(f.AST); d != nil {
		return *d, true
	}
	return Deprecation{}, false
}
