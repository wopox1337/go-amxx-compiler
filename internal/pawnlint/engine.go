// Package pawnlint analyzes raw Pawn files without executing the compiler or
// assuming that a preprocessor branch is active.
package pawnlint

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

type RuleID string

const (
	TODOComment           RuleID = "style.todo-comment"
	SuppressionDiagnostic RuleID = "pawnlint.suppression"
)

type Rule struct {
	ID      RuleID
	Default Severity
	Check   func(*Context)
}

type Position struct {
	Offset int `json:"offset"` // 0-based byte offset
	Line   int `json:"line"`   // 1-based physical line
	Column int `json:"column"` // 1-based byte column
}

type Finding struct {
	Path     string   `json:"path"`
	Rule     RuleID   `json:"rule"`
	Severity Severity `json:"severity"`
	Start    Position `json:"start"`
	End      Position `json:"end"` // exclusive
	Message  string   `json:"message"`
}

type File struct {
	Path          string // cleaned, slash-delimited project-relative path
	Source        []byte
	Options       syntax.ParseOptions
	StockIncludes *StockIncludes
}

// Engine is reusable after construction; supplied callbacks must be safe to
// call concurrently if their Engine is shared between goroutines.
type Engine struct {
	rules      []Rule
	ruleIDs    map[RuleID]bool
	settings   map[RuleID]Severity
	overrides  []resolvedOverride
	complexity complexitySettings
}

type resolvedOverride struct {
	parts []string
	rules map[RuleID]Severity
}

func validRuleID(id RuleID) bool {
	parts := strings.Split(string(id), ".")
	if len(parts) != 2 {
		return false
	}
	for _, p := range parts {
		if p == "" || p[0] < 'a' || p[0] > 'z' || p[len(p)-1] == '-' || strings.Contains(p, "--") {
			return false
		}
		for _, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// New registers the built-in rules and any extra rules.
func New(config Config, extra ...Rule) (*Engine, error) {
	options, err := config.Complexity.resolve()
	if err != nil {
		return nil, err
	}
	e := &Engine{ruleIDs: map[RuleID]bool{}, complexity: options}
	e.rules = append(append([]Rule{{ID: TODOComment, Default: Off, Check: checkTODO}}, languageRules()...), extra...)
	for _, r := range e.rules {
		if !validRuleID(r.ID) || strings.HasPrefix(string(r.ID), "pawnlint.") ||
			!r.Default.valid() || r.Check == nil {
			return nil, fmt.Errorf("invalid rule %q", r.ID)
		}
		if e.ruleIDs[r.ID] {
			return nil, fmt.Errorf("duplicate rule %q", r.ID)
		}
		e.ruleIDs[r.ID] = true
	}
	slices.SortFunc(e.rules, func(a, b Rule) int { return cmp.Compare(a.ID, b.ID) })
	validate := func(m map[RuleID]Severity) (map[RuleID]Severity, error) {
		out := make(map[RuleID]Severity, len(m))
		for _, id := range sortedIDs(m) {
			if !e.ruleIDs[id] {
				return nil, fmt.Errorf("unknown rule %q", id)
			}
			if !m[id].valid() {
				return nil, fmt.Errorf("invalid severity %q for %q", m[id], id)
			}
			out[id] = m[id]
		}
		return out, nil
	}
	e.settings, err = validate(config.Rules)
	if err != nil {
		return nil, err
	}
	for i, o := range config.Overrides {
		parts, err := checkedPath(o.Files, true)
		if err != nil {
			return nil, fmt.Errorf("override %d: %w", i+1, err)
		}
		if len(o.Rules) == 0 {
			return nil, fmt.Errorf("override %d: no rule settings", i+1)
		}
		rules, err := validate(o.Rules)
		if err != nil {
			return nil, fmt.Errorf("override %d: %w", i+1, err)
		}
		e.overrides = append(e.overrides, resolvedOverride{parts, rules})
	}
	return e, nil
}

// ErrFindingLimit is returned when an analysis exceeds its report budget.
var ErrFindingLimit = errors.New("Pawn lint finding limit exceeded")

func (e *Engine) Analyze(files ...File) ([]Finding, error) {
	return e.analyze(nil, files...)
}

// AnalyzeWithLimit analyzes one complete snapshot but stops collecting after
// limit reportable findings (including invalid suppressions, before
// deduplication). An overflow returns ErrFindingLimit and no partial report.
func (e *Engine) AnalyzeWithLimit(limit int, files ...File) ([]Finding, error) {
	if limit < 0 {
		return nil, fmt.Errorf("finding limit must be nonnegative")
	}
	return e.analyze(&limit, files...)
}

func (e *Engine) analyze(remaining *int, files ...File) ([]Finding, error) {
	type input struct {
		File
		parts []string
	}
	inputs := make([]input, len(files))
	paths := map[string]bool{}
	projectHeaders := map[string][]byte{}
	hasProjectFormat := false

	for i, f := range files {
		parts, err := checkedPath(f.Path, false)
		if err != nil {
			return nil, err
		}
		if paths[f.Path] {
			return nil, fmt.Errorf("duplicate input path %q", f.Path)
		}
		paths[f.Path] = true
		if strings.EqualFold(path.Ext(f.Path), ".inc") {
			// Retain even files too large to analyze: they can still
			// shadow a supported include on another search path.
			projectHeaders[f.Path] = f.Source
			hasProjectFormat = hasProjectFormat || len(f.Source) <= 64<<10 &&
				bytes.Contains(f.Source, []byte(formatNativeDirective))
		}
		inputs[i] = input{f, parts}
	}
	slices.SortFunc(inputs, func(a, b input) int { return cmp.Compare(a.Path, b.Path) })
	var projectAliases map[string][]string
	out := []Finding{}
	for _, f := range inputs {
		severity := map[RuleID]Severity{}
		for _, r := range e.rules {
			severity[r.ID] = r.Default
		}
		copySettings := func(settings map[RuleID]Severity) {
			for id, level := range settings {
				severity[id] = level
			}
		}
		copySettings(e.settings)
		for _, override := range e.overrides {
			if matches(override.parts, f.parts) {
				copySettings(override.rules)
			}
		}
		tree := syntax.Parse(f.Path, f.Source, f.Options)
		c := newContext(&tree)
		c.prepareLanguage(f.Options, severity)
		c.remainingFindings = remaining
		c.readSuppressions(e.ruleIDs, &out)
		if c.err != nil {
			return nil, c.err
		}
		var stock *Context
		wantStockSymbols := (severity[DeprecatedNative] != Off || severity[MissingLiteralCallback] != Off || severity[LiteralCallbackArity] != Off || severity[LiteralFormat] != Off || severity[LiteralFormatType] != Off || severity[ArrayAfterDestroy] != Off ||
			severity[TrieAfterDestroy] != Off || severity[DataPackAfterDestroy] != Off || severity[EmptyArrayRead] != Off || severity[DiscardedHandle] != Off || severity[InvalidArrayCellSize] != Off) && stockBindingsEligible(&tree, f.StockIncludes)
		wantStockFlow := (c.language == nil && severity[UnreachableAfterBranch] != Off) || severity[CyclomaticComplexity] != Off && stockBindingsEligible(&tree, f.StockIncludes)
		if wantStockSymbols || wantStockFlow {
			if verified, model := stockLintFacts(&tree, f.Options, f.StockIncludes, wantStockSymbols); verified {
				proved := newContextWithResolvedModes(&tree, true)
				proved.language = &languageFacts{stockFlow: true, stockSymbols: model}
				proved.readSuppressions(e.ruleIDs, nil)
				stock = &proved
			}
		}
		var projectFormat *Context
		if stock == nil && (hasProjectFormat || len(projectHeaders) > 0 && wantStockSymbols) &&
			(severity[LiteralFormat] != Off || severity[LiteralFormatType] != Off) {
			if projectAliases == nil {
				projectAliases = projectIncludeAliases(projectHeaders)
			}
			var binding *projectFormatFacts
			if hasProjectFormat {
				binding = projectFormatBindings(&tree, f.Options, projectHeaders, projectAliases)
			}
			if binding == nil && wantStockSymbols {
				binding = mixedProjectFormatBindings(&tree, f.Options, f.StockIncludes, projectHeaders, projectAliases)
			}
			if binding != nil {
				proved := newContextWithResolvedModes(&tree, true)
				proved.language = &languageFacts{projectFormats: binding}
				proved.readSuppressions(e.ruleIDs, nil)
				projectFormat = &proved
			}
		}
		for _, r := range e.rules {
			if severity[r.ID] == Off {
				continue
			}
			ctx := c
			if stock != nil && (r.ID == UnreachableAfterBranch || r.ID == CyclomaticComplexity || r.ID == DeprecatedNative || r.ID == MissingLiteralCallback || r.ID == LiteralCallbackArity || r.ID == LiteralFormat || r.ID == LiteralFormatType || r.ID == ArrayAfterDestroy ||
				r.ID == TrieAfterDestroy || r.ID == DataPackAfterDestroy || r.ID == EmptyArrayRead || r.ID == DiscardedHandle || r.ID == InvalidArrayCellSize) {
				ctx = *stock
			} else if projectFormat != nil && (r.ID == LiteralFormat || r.ID == LiteralFormatType) {
				ctx = *projectFormat
			}
			ctx.rule, ctx.severity = r.ID, severity[r.ID]
			ctx.complexity = e.complexity
			ctx.remainingFindings = remaining
			r.Check(&ctx)
			if ctx.err != nil {
				return nil, ctx.err
			}
			out = append(out, ctx.findings...)
		}
	}
	slices.SortFunc(out, compareFindings)
	return slices.Compact(out), nil
}

func compareFindings(a, b Finding) int {
	return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Start.Offset, b.Start.Offset),
		cmp.Compare(a.End.Offset, b.End.Offset), cmp.Compare(a.Rule, b.Rule),
		cmp.Compare(a.Severity, b.Severity), cmp.Compare(a.Message, b.Message))
}

// Context and the Tree it references are read-only apart from Emit, and apply
// only during the call to Rule.Check. This is raw syntax, not semantic proof.
type Context struct {
	Tree              *syntax.Tree
	language          *languageFacts
	excluded          []syntax.Span
	muted             map[int]map[RuleID]bool
	fileMute          map[RuleID]bool
	rule              RuleID
	severity          Severity
	complexity        complexitySettings
	findings          []Finding
	remainingFindings *int
	err               error
}

func newContext(tree *syntax.Tree) Context {
	return newContextWithResolvedModes(tree, false)
}

func newContextWithResolvedModes(tree *syntax.Tree, resolvedModes bool) Context {
	var excluded []syntax.Span
	for _, child := range tree.Root.Children {
		if recovered(child) {
			excluded = append(excluded, child.Span)
			continue
		}
		var walk func(*syntax.Node)
		walk = func(n *syntax.Node) {
			if n.Kind == syntax.ConditionalNode || n.Kind == syntax.DirectiveNode {
				excluded = append(excluded, n.Span)
				if n.Kind == syntax.DirectiveNode && n.Detail == "endinput" {
					excluded = append(excluded, syntax.Span{Start: n.End, End: len(tree.Lexed.Source)})
				}
				return
			}
			for _, child := range n.Children {
				walk(child)
			}
		}
		walk(child)
	}
	for _, item := range tree.Lexed.Items {
		if item.Flags&syntax.Malformed != 0 || !resolvedModes && item.Flags&syntax.Uncertain != 0 || item.Kind == syntax.Unknown {
			excluded = append(excluded, item.Span)
		}
	}
	slices.SortFunc(excluded, func(a, b syntax.Span) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.End, b.End))
	})
	merged := excluded[:0]
	for _, span := range excluded {
		if len(merged) > 0 && span.Start <= merged[len(merged)-1].End {
			last := &merged[len(merged)-1]
			last.End = max(last.End, span.End)
		} else {
			merged = append(merged, span)
		}
	}
	return Context{Tree: tree, excluded: merged, muted: map[int]map[RuleID]bool{}}
}

func recovered(node *syntax.Node) bool {
	switch node.Kind {
	case syntax.ErrorNode, syntax.MissingNode:
		return true
	case syntax.ConditionalNode, syntax.DirectiveNode:
		// They are separately excluded; errors in inactive branches shouldn't
		// invalidate other blocks in the containing procedure.
		return false
	}
	for _, child := range node.Children {
		if recovered(child) {
			return true
		}
	}
	return false
}

// Definite reports whether a nonempty raw-source span avoids recovered or
// uncertain source. It does not evaluate macro expansion or prove semantics.
func (c *Context) Definite(span syntax.Span) bool {
	if span.Start < 0 || span.End <= span.Start || span.End > len(c.Tree.Lexed.Source) {
		return false
	}
	return c.eligible(span)
}

func (c *Context) eligible(span syntax.Span) bool {
	i := sort.Search(len(c.excluded), func(i int) bool { return c.excluded[i].End > span.Start })
	return i == len(c.excluded) || c.excluded[i].Start >= span.End
}

func (c *Context) position(offset int) Position {
	lines := c.Tree.Lexed.LineStarts
	i := sort.Search(len(lines), func(i int) bool { return lines[i] > offset }) - 1
	return Position{Offset: offset, Line: i + 1, Column: offset - lines[i] + 1}
}

func (c *Context) finding(id RuleID, severity Severity, span syntax.Span, message string) Finding {
	return Finding{c.Tree.Lexed.Name, id, severity, c.position(span.Start), c.position(span.End), message}
}

func (c *Context) reserveFinding() bool {
	if c.remainingFindings == nil {
		return true
	}
	if *c.remainingFindings == 0 {
		c.err = ErrFindingLimit
		return false
	}
	*c.remainingFindings--
	return true
}

// Emit reports a nonempty raw-source span from the current rule. The engine
// discards findings in uncertain/recovered areas independently of the rule.
func (c *Context) Emit(span syntax.Span, message string) {
	if c.err != nil {
		return
	}
	if span.Start < 0 || span.End <= span.Start || span.End > len(c.Tree.Lexed.Source) || strings.TrimSpace(message) == "" {
		c.err = fmt.Errorf("%s: rule %s emitted invalid finding at %d..%d",
			c.Tree.Lexed.Name, c.rule, span.Start, span.End)
		return
	}
	if !c.eligible(span) || c.suppressed(span) || !c.reserveFinding() {
		return
	}
	c.findings = append(c.findings, c.finding(c.rule, c.severity, span, message))
}

func checkTODO(c *Context) {
	for _, t := range c.Tree.Lexed.Items {
		if t.Kind != syntax.LineComment {
			continue
		}
		body := string(c.Tree.Lexed.Bytes(t.Span)[2:])
		text := strings.TrimLeft(body, " \t")
		if strings.HasPrefix(text, "TODO:") {
			at := t.Start + 2 + len(body) - len(text)
			c.Emit(syntax.Span{Start: at, End: at + len("TODO:")}, "TODO comment")
		}
	}
}
