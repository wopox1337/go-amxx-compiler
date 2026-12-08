package pawnlint

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

const (
	UnusedPrivateStock       RuleID = "scope.unused-private-stock"
	ParameterShadowsFunction RuleID = "scope.parameter-shadows-function"
	UnreachableAfterBranch   RuleID = "flow.unreachable-after-branch"
	LiteralFormat            RuleID = "amxx.literal-format"
	LiteralFormatType        RuleID = "amxx.literal-format-type"
	ArrayAfterDestroy        RuleID = "amxx.array-after-destroy"
	TrieAfterDestroy         RuleID = "amxx.trie-after-destroy"
	DataPackAfterDestroy     RuleID = "amxx.datapack-after-destroy"
	InvalidArrayCellSize     RuleID = "amxx.invalid-array-cell-size"
	DiscardedHandle          RuleID = "amxx.discarded-handle"
	EmptyArrayRead           RuleID = "amxx.empty-array-read"
	LiteralCallbackArity     RuleID = "amxx.literal-callback-arity"
	MissingLiteralCallback   RuleID = "amxx.missing-literal-callback"
	DeprecatedNative         RuleID = "amxx.deprecated-native"
	RepeatedTagCast          RuleID = "tags.repeated-cast"
)

func languageRules() []Rule {
	return []Rule{
		{UnusedPrivateStock, Off, checkUnusedPrivateStock},
		{ParameterShadowsFunction, Off, checkParameterShadow},
		{UnreachableAfterBranch, Off, checkUnreachableAfterBranch},
		{CyclomaticComplexity, Off, checkCyclomaticComplexity},
		{RepeatedTagCast, Off, checkRepeatedTagCast},
		{EnumInitializerEllipsis, Off, checkEnumInitializerEllipsis},
		{DeprecatedNative, Off, checkDeprecatedNative},
		{MissingLiteralCallback, Off, checkMissingLiteralCallback},
		{LiteralCallbackArity, Off, checkLiteralCallbackArity},
		{LiteralFormat, Off, checkLiteralFormat},
		{LiteralFormatType, Off, checkLiteralFormat},
		{ArrayAfterDestroy, Off, checkArrayAfterDestroy},
		{TrieAfterDestroy, Off, checkTrieAfterDestroy},
		{DataPackAfterDestroy, Off, checkDataPackAfterDestroy},
		{EmptyArrayRead, Off, checkEmptyArrayRead},
		{DiscardedHandle, Off, checkDiscardedHandle},
		{InvalidArrayCellSize, Off, checkInvalidArrayCellSize},
	}
}

// Shared per-input facts are built only when one of the opt-in rules needs
// them. Checks cannot mutate the source or run a compiler.
type languageFacts struct {
	symbols        *pawn.Analysis
	stockSymbols   *pawn.Analysis
	stockFlow      bool
	projectFormats *projectFormatFacts
}

func (c *Context) prepareLanguage(opts syntax.ParseOptions, severity map[RuleID]Severity) {
	semantic := severity[UnusedPrivateStock] != Off || severity[ParameterShadowsFunction] != Off ||
		severity[RepeatedTagCast] != Off || severity[EnumInitializerEllipsis] != Off
	if !semantic && (severity[LiteralFormat] != Off || severity[LiteralFormatType] != Off) {
		semantic = bytes.Contains(c.Tree.Lexed.Source, []byte(formatNativeDirective))
	}
	if (!semantic && severity[UnreachableAfterBranch] == Off) || !closedSource(c.Tree) {
		return
	}
	c.language = &languageFacts{}
	if semantic {
		c.language.symbols = pawn.Analyze(pawn.Source{Name: c.Tree.Lexed.Name, Text: string(c.Tree.Lexed.Source)}, pawn.Options{
			InitialEscape: opts.InitialEscape, StrictSemicolons: opts.StrictSemicolons,
		})
	}
}

// An include or macro can rewrite any of the syntax these rules rely on.
// Unknown conditional arms are still skipped by Context.Definite; raw
// occurrences inside them also count as possible uses for the unused rule.
func closedSource(tree *syntax.Tree) bool {
	for _, d := range tree.Lexed.Directives {
		switch d.Name {
		case "if", "elseif", "else", "endif":
		case "pragma":
			line := string(tree.Lexed.Bytes(d.Span))
			_, tail, ok := strings.Cut(line, "pragma")
			mode := strings.Fields(tail)
			if !ok || len(mode) == 0 {
				return false
			}
			switch mode[0] {
			case "semicolon", "rational", "ctrlchar", "tabsize":
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (c *Context) sourceWord(t syntax.Item) string { return string(c.Tree.Lexed.Bytes(t.Span)) }
func (c *Context) significant(n *syntax.Node) []syntax.Item {
	var result []syntax.Item
	for _, ch := range n.Children {
		if ch.Kind != syntax.TokenNode {
			continue
		}
		t := c.Tree.Lexed.Items[ch.Token]
		if !t.Kind.IsTrivia() && t.Kind != syntax.EOF {
			result = append(result, t)
		}
	}
	return result
}
func (c *Context) firstToken(span syntax.Span) (syntax.Item, bool) {
	items := c.Tree.Lexed.Items
	i := sort.Search(len(items), func(i int) bool { return items[i].Start >= span.Start })
	for ; i < len(items) && items[i].Start < span.End; i++ {
		if !items[i].Kind.IsTrivia() && items[i].End <= span.End {
			return items[i], true
		}
	}
	return syntax.Item{}, false
}

// checkUnusedPrivateStock deliberately doesn't duplicate 203/204. Stock
// procedures are exempt from those diagnostics, and only file-private stock
// procedures in a translation unit are candidates here.
func checkUnusedPrivateStock(c *Context) {
	if c.language == nil || !strings.HasSuffix(strings.ToLower(c.Tree.Lexed.Name), ".sma") ||
		len(c.Tree.Diagnostics) > 0 || len(c.Tree.Lexed.Diagnostics) > 0 {
		return
	}
	occurrences := map[string]int{}
	for _, t := range c.Tree.Lexed.Items {
		if t.Kind == syntax.Identifier {
			occurrences[c.sourceWord(t)]++
		}
	}
	byStart := map[int]pawn.Symbol{}
	for _, s := range c.language.symbols.Symbols {
		if s.Kind == pawn.Function && s.Static && s.Guard == 0 && s.Location.File == 1 &&
			s.Name != "main" && !strings.HasPrefix(s.Name, "@") && occurrences[s.Name] == 1 {
			byStart[s.Location.Start] = s
		}
	}
	for _, fn := range c.Tree.Root.Children {
		if fn.Kind != syntax.FunctionNode || !c.Definite(fn.Span) {
			continue
		}
		var stock bool
		for _, t := range c.significant(fn) {
			if c.sourceWord(t) == "stock" {
				stock = true
				continue
			}
			if s, ok := byStart[t.Start]; ok && stock {
				c.Emit(t.Span, fmt.Sprintf("Private stock function %q has no source references", s.Name))
				break
			}
		}
	}
}

// Pawn warning 219 does not cover a parameter that hides a function name.
// Require one known source definition; an unresolved SDK name is not proof.
func checkParameterShadow(c *Context) {
	if c.language == nil {
		return
	}
	m := c.language.symbols
	type target struct {
		symbol pawn.Symbol
		count  int
	}
	functions := map[string]target{}
	for _, s := range m.Symbols {
		if s.Kind == pawn.Function && s.Scope == 1 && s.Guard == 0 && s.Location.File == 1 && c.Definite(syntax.Span(s.Location.Span)) {
			f := functions[s.Name]
			f.symbol = s
			f.count++
			functions[s.Name] = f
		}
	}
	for _, s := range m.Symbols {
		if s.Kind != pawn.Parameter || s.Guard != 0 || s.Scope == 0 || s.Location.File != 1 ||
			!c.Definite(syntax.Span(m.Scopes[s.Scope-1].Location.Span)) {
			continue
		}
		if f := functions[s.Name]; f.count == 1 {
			c.Emit(syntax.Span(s.Location.Span), fmt.Sprintf("Parameter %q hides the file-scope function of the same name", f.symbol.Name))
		}
	}
}

func semanticChildren(n *syntax.Node) []*syntax.Node {
	var children []*syntax.Node
	for _, ch := range n.Children {
		if ch.Kind != syntax.TokenNode && ch.Kind != syntax.ImplicitEndNode {
			children = append(children, ch)
		}
	}
	return children
}

func walkCST(n *syntax.Node, f func(*syntax.Node)) {
	f(n)
	for _, child := range n.Children {
		walkCST(child, f)
	}
}

// Only the mixed return/exit case is recognized. Pawn's 225 already handles
// branches that end in the same kind of return and direct return successors.
func checkUnreachableAfterBranch(c *Context) {
	if c.language == nil {
		return
	}
	for _, fn := range c.Tree.Root.Children {
		if fn.Kind != syntax.FunctionNode || !c.Definite(fn.Span) {
			continue
		}
		indirect := false
		walkCST(fn, func(n *syntax.Node) {
			if n.Kind == syntax.LabelNode || (c.language.stockFlow && n.Kind == syntax.ImplicitEndNode) {
				indirect = true
			}
			if n.Kind == syntax.JumpNode {
				if t, ok := c.firstToken(n.Span); ok && c.sourceWord(t) == "goto" {
					indirect = true
				}
			}
		})
		if indirect {
			continue
		}
		walkCST(fn, func(n *syntax.Node) {
			if n.Kind != syntax.BlockNode {
				return
			}
			children := semanticChildren(n)
			for i, br := range children {
				if br.Kind != syntax.IfNode || i+1 == len(children) {
					continue
				}
				parts := semanticChildren(br)
				if len(parts) != 3 || parts[0].Kind != syntax.GroupNode {
					continue
				}
				a, b := terminalBranch(c, parts[1]), terminalBranch(c, parts[2])
				if !(a == "return" && b == "exit" || a == "exit" && b == "return") {
					continue
				}
				if start, ok := c.firstToken(children[i+1].Span); ok {
					c.Emit(start.Span, "Unreachable statement: one branch returns and the other exits")
				}
			}
		})
	}
}

func terminalBranch(c *Context, n *syntax.Node) string {
	if n.Kind == syntax.BlockNode {
		body := semanticChildren(n)
		if len(body) != 1 {
			return ""
		}
		n = body[len(body)-1]
	}
	if n.Kind != syntax.JumpNode {
		return ""
	}
	if word, ok := c.firstToken(n.Span); ok {
		return c.sourceWord(word)
	}
	return ""
}

// A pair of adjacent casts to the same resolved tag doesn't change the cell
// or tag twice. This is separate from the compiler's tag-mismatch warnings.
func checkRepeatedTagCast(c *Context) {
	if c.language == nil {
		return
	}
	tags := map[int]pawn.TagID{}
	for _, r := range c.language.symbols.References {
		if r.Namespace == pawn.TagName && r.Status == pawn.Resolved && r.Tag != 0 && r.Location.File == 1 &&
			r.Guard == 0 && r.MacroStatus == pawn.Unresolved {
			tags[r.Location.Start] = r.Tag
		}
	}
	walkCST(c.Tree.Root, func(n *syntax.Node) {
		if n.Kind != syntax.UnaryNode || !c.Definite(n.Span) {
			return
		}
		a, k := castPrefix(c, n)
		children := semanticChildren(n)
		if k == 0 || len(children) != 1 || children[0].Kind != syntax.UnaryNode {
			return
		}
		b, j := castPrefix(c, children[0])
		if j == 0 || a.Start == b.Start || tags[a.Start] == 0 || tags[a.Start] != tags[b.Start] {
			return
		}
		c.Emit(syntax.Span{Start: b.Start, End: j}, fmt.Sprintf("Repeated cast to the same %q tag", c.sourceWord(b)))
	})
}

func castPrefix(c *Context, n *syntax.Node) (syntax.Item, int) {
	head := c.significant(n)
	if len(head) != 2 || head[0].Kind != syntax.Identifier || c.sourceWord(head[1]) != ":" || head[0].End != head[1].Start {
		return syntax.Item{}, 0
	}
	return head[0], head[1].End
}
