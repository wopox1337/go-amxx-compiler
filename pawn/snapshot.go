package pawn

import (
	"maps"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/semantic"
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

// Analyze builds a detached snapshot. Malformed source becomes editor
// diagnostics and recovered nodes rather than a Go error.
func Analyze(src Source, opts Options) *Analysis {
	o := semantic.Options{
		Syntax:             syntax.ParseOptions{Options: syntax.Options{InitialEscape: opts.InitialEscape}, StrictSemicolons: opts.StrictSemicolons},
		EvaluateConditions: opts.EvaluateConditions, TraceMacroExpansions: opts.TraceMacroExpansions,
		ConditionInputs: semantic.ConditionInputs{Constants: maps.Clone(opts.ConditionInputs.Constants),
			Absent: maps.Clone(opts.ConditionInputs.Absent), EarlierGlobals: opts.ConditionInputs.EarlierGlobals},
		MaxIncludes: opts.MaxIncludes, MaxIncludeBytes: opts.MaxIncludeBytes,
	}
	if opts.ResolveInclude != nil {
		o.ResolveInclude = func(r semantic.IncludeRequest) (semantic.Source, bool) {
			f, ok := opts.ResolveInclude(IncludeRequest(r))
			return semantic.Source{Name: f.Name, Bytes: []byte(f.Text)}, ok
		}
	}
	m := semantic.Analyze(semantic.Source{Name: src.Name, Bytes: []byte(src.Text)}, o)
	return &Analysis{
		Files: project(m.Files, snapshotFile),
		Scopes: project(m.Scopes, func(s semantic.Scope) Scope {
			return Scope{Kind: ScopeKind(s.Kind), Location: location(s.Location), Parent: ScopeID(s.Parent)}
		}),
		Guards: project(m.Guards, func(g semantic.Guard) Guard {
			return Guard{Parent: GuardID(g.Parent), Conditional: location(g.Conditional), Arm: location(g.Arm), Activity: activity(g.Activity)}
		}),
		Symbols: project(m.Symbols, func(s semantic.Symbol) Symbol {
			return Symbol{Name: s.Name, Kind: SymbolKind(s.Kind), Namespace: Namespace(s.Namespace), Location: location(s.Location),
				Scope: ScopeID(s.Scope), Guard: GuardID(s.Guard), Tags: ids[ReferenceID](s.Tags), Static: s.Static}
		}),
		References: project(m.References, func(r semantic.Reference) Reference {
			return Reference{Name: r.Name, Namespace: Namespace(r.Namespace), Location: location(r.Location), Scope: ScopeID(r.Scope), Guard: GuardID(r.Guard),
				Status: Status(r.Status), Tag: TagID(r.Tag), Candidates: ids[SymbolID](r.Candidates), MacroCandidates: ids[MacroID](r.MacroCandidates),
				MacroStatus: Status(r.MacroStatus), Expansion: ExpansionID(r.Expansion)}
		}),
		Includes: project(m.Includes, func(i semantic.Include) Include {
			return Include{Request: IncludeRequest(i.Request), Location: location(i.Location), Operand: location(i.Operand), Guard: GuardID(i.Guard),
				File: FileID(i.File), Status: IncludeStatus(i.Status)}
		}),
		Macros: project(m.Macros, func(s semantic.Macro) Macro {
			return Macro{Name: s.Name, Location: location(s.Location), Pattern: location(s.Pattern), Replacement: location(s.Replacement),
				Guard: GuardID(s.Guard), Patterned: s.Patterned}
		}),
		Tags:       project(m.Tags, func(t semantic.TagIdentity) TagIdentity { return TagIdentity(t) }),
		Conditions: project(m.Conditions, snapshotCondition),
		Expansions: project(m.Expansions, snapshotExpansion),
	}
}

// SourceText retrieves a source span, returning false for invalid locations.
func (a *Analysis) SourceText(loc Location) (string, bool) {
	if a == nil || loc.File <= 0 || int(loc.File) > len(a.Files) {
		return "", false
	}
	text := a.Files[loc.File-1].Source.Text
	if loc.Start < 0 || loc.End < loc.Start || loc.End > len(text) {
		return "", false
	}
	return text[loc.Start:loc.End], true
}

// Declaration safely follows a symbol ID.
func (a *Analysis) Declaration(id SymbolID) (Symbol, bool) {
	if a == nil || id <= 0 || int(id) > len(a.Symbols) {
		return Symbol{}, false
	}
	return a.Symbols[id-1], true
}

// ExpandedText returns final replacement bytes only for a complete trace.
func (a *Analysis) ExpandedText(id ExpansionID) (string, bool) {
	if a == nil || id <= 0 || int(id) > len(a.Expansions) {
		return "", false
	}
	e := a.Expansions[id-1]
	if e.Status != ExpansionComplete {
		return "", false
	}
	var text strings.Builder
	for _, p := range e.Pieces {
		fragment, ok := a.SourceText(p.Origin)
		if !ok {
			return "", false
		}
		text.WriteString(fragment)
	}
	return text.String(), true
}

func location(l semantic.Location) Location {
	return Location{File: FileID(l.File), Span: Span(l.Span)}
}
func project[A, B any](values []A, f func(A) B) []B {
	if len(values) == 0 {
		return nil
	}
	out := make([]B, len(values))
	for i, v := range values {
		out[i] = f(v)
	}
	return out
}
func ids[T ~int, U ~int](values []U) []T {
	return project(values, func(id U) T { return T(id) })
}
func activity(a semantic.Activity) Activity {
	switch a {
	case semantic.ActivityActive:
		return ActivityActive
	case semantic.ActivityInactive:
		return ActivityInactive
	default:
		return ActivityUnknown
	}
}
func snapshotFile(f semantic.File) File {
	r := f.Syntax.Lexed
	out := File{
		Source: Source{Name: f.Name, Text: string(f.Bytes)}, IncludedBy: IncludeID(f.IncludedBy),
		LineStarts: slices.Clone(r.LineStarts),
		Tokens: project(r.Items, func(t syntax.Item) Token {
			return Token{Span: Span(t.Span), Kind: tokenKind(t.Kind), Flags: tokenFlags(t.Flags)}
		}),
		Directives: project(r.Directives, func(d syntax.Directive) Directive {
			return Directive{Span: Span(d.Span), Name: d.Name, Continued: d.Continued}
		}),
		Syntax: snapshotSyntax(f.Syntax.Root), AST: snapshotAST(f.AST),
	}
	for _, d := range r.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, Diagnostic{Span: Span(d.Span), Kind: LexicalDiagnostic, Code: string(d.Code)})
	}
	for _, d := range f.Syntax.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, Diagnostic{Span: Span(d.Span), Kind: SyntaxDiagnostic, Message: d.Message})
	}
	return out
}

var tokenKinds = [...]TokenKind{
	syntax.EOF: TokenEOF, syntax.BOM: TokenBOM, syntax.Whitespace: TokenWhitespace, syntax.LineBreak: TokenLineBreak,
	syntax.LineContinuation: TokenLineContinuation, syntax.LineComment: TokenLineComment, syntax.BlockComment: TokenBlockComment,
	syntax.DirectiveMarker: TokenDirectiveMarker, syntax.Identifier: TokenIdentifier, syntax.Keyword: TokenKeyword,
	syntax.Placeholder: TokenPlaceholder, syntax.Integer: TokenInteger, syntax.Rational: TokenRational, syntax.String: TokenString,
	syntax.Character: TokenCharacter, syntax.Operator: TokenOperator, syntax.Punctuation: TokenPunctuation, syntax.Unknown: TokenUnknown,
}

func tokenKind(k syntax.Kind) TokenKind {
	if int(k) < len(tokenKinds) && tokenKinds[k] != "" {
		return tokenKinds[k]
	}
	return TokenUnknown
}
func tokenFlags(f syntax.Flags) TokenFlags {
	var out TokenFlags
	if f&syntax.Raw != 0 {
		out |= TokenRaw
	}
	if f&syntax.Packed != 0 {
		out |= TokenPacked
	}
	if f&syntax.Uncertain != 0 {
		out |= TokenUncertain
	}
	if f&syntax.Malformed != 0 {
		out |= TokenMalformed
	}
	return out
}
func snapshotSyntax(n *syntax.Node) *SyntaxNode {
	if n == nil {
		return nil
	}
	return &SyntaxNode{Span: Span(n.Span), Kind: NodeKind(n.Kind), Token: n.Token, Detail: n.Detail, Children: project(n.Children, snapshotSyntax)}
}
func snapshotAST(n *semantic.Node) *Node {
	if n == nil {
		return nil
	}
	return &Node{Kind: NodeKind(n.Kind), Location: location(n.Location), Scope: ScopeID(n.Scope), Guard: GuardID(n.Guard),
		Symbols: ids[SymbolID](n.Symbols), References: ids[ReferenceID](n.References), Children: project(n.Children, snapshotAST)}
}
func snapshotCondition(c semantic.Condition) Condition {
	return Condition{Location: location(c.Location), Guard: GuardID(c.Guard), Decision: ConditionDecision(c.Decision),
		Reads: project(c.Reads, func(r semantic.ConditionRead) ConditionRead {
			return ConditionRead{Name: r.Name, Location: location(r.Location), DefinedTest: r.DefinedTest, Candidates: ids[MacroID](r.Candidates),
				Symbol: SymbolID(r.Symbol), Evidence: ConditionEvidence(r.Evidence), Status: Status(r.Status)}
		}),
	}
}
func snapshotExpansion(e semantic.MacroExpansion) MacroExpansion {
	return MacroExpansion{Reference: ReferenceID(e.Reference), Invocation: location(e.Invocation), Status: ExpansionStatus(e.Status), Reason: ExpansionReason(e.Reason),
		Pieces: project(e.Pieces, snapshotPiece),
		Frames: project(e.Frames, func(f semantic.ExpansionFrame) ExpansionFrame {
			return ExpansionFrame{Macro: MacroID(f.Macro), Parent: ExpansionFrameID(f.Parent), Invocation: project(f.Invocation, snapshotPiece),
				Arguments: project(f.Arguments, func(a semantic.MacroArgument) MacroArgument {
					return MacroArgument{Slot: a.Slot, Pieces: project(a.Pieces, snapshotPiece)}
				}),
			}
		}),
	}
}
func snapshotPiece(p semantic.ExpansionPiece) ExpansionPiece {
	return ExpansionPiece{Origin: location(p.Origin), Frame: ExpansionFrameID(p.Frame), Placeholder: location(p.Placeholder)}
}
