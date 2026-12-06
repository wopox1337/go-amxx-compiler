// Package syntax represents the original AMX Mod X Pawn source, not its
// preprocessed interpretation. It is independent of the compiler engine.
package syntax

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Span is a zero-based, half-open byte range in Result.Source.
type Span struct{ Start, End int }

// Kind is a raw lexical item category. Items are never normalized or dropped.
type Kind uint8

const (
	EOF Kind = iota
	BOM
	Whitespace
	LineBreak
	LineContinuation
	LineComment
	BlockComment
	DirectiveMarker
	Identifier
	Keyword
	Placeholder
	Integer
	Rational
	String
	Character
	Operator
	Punctuation
	Unknown
)

// Flags record literal spelling and whether consumers can trust item boundaries.
// Uncertain covers all bytes from an unresolved include or conditional control
// change until a definite reset. Formatters should leave such regions unchanged.
type Flags uint8

const (
	Packed Flags = 1 << iota
	Raw
	Uncertain
	Malformed
)

type Item struct {
	Span
	Kind  Kind
	Flags Flags
}

// Directive describes a logical directive, including its terminating physical
// newline if present. It references the same source as Items; it is not an
// additional item. Name is the case-sensitive spelling following '#'.
type Directive struct {
	Span
	Name      string
	Continued bool
}

type DiagnosticCode string

const (
	UnknownByte       DiagnosticCode = "unknown-byte"
	InvalidNumber     DiagnosticCode = "invalid-number"
	UnterminatedQuote DiagnosticCode = "unterminated-quote"
	UnterminatedBlock DiagnosticCode = "unterminated-block-comment"
	UncertainEscape   DiagnosticCode = "uncertain-control-character"
)

type Diagnostic struct {
	Span
	Code DiagnosticCode
}

// Options.InitialEscape sets the compiler invocation's initial control
// character. Zero selects the AMXX default caret. A bare #pragma ctrlchar
// resets to this initial setting.
type Options struct{ InitialEscape byte }

// Result refers to the passed byte buffer; callers should not mutate it.
// Items partition Source followed by zero-width EOF. LineStarts contains
// zero-based physical line offsets, with CRLF counted as one line break.
type Result struct {
	Name        string
	Source      []byte
	Items       []Item
	Directives  []Directive
	Diagnostics []Diagnostic
	LineStarts  []int
}

func (r Result) Bytes(span Span) []byte { return r.Source[span.Start:span.End] }

// IsTrivia reports whether an item is BOM, spacing, a physical newline,
// a line join, or a comment. A multiline literal retains any internal joins.
func (k Kind) IsTrivia() bool { return k >= BOM && k <= BlockComment }

var keywords = map[string]struct{}{
	"assert": {}, "break": {}, "case": {}, "char": {}, "const": {}, "continue": {},
	"default": {}, "defined": {}, "do": {}, "else": {}, "enum": {}, "exit": {},
	"for": {}, "forward": {}, "goto": {}, "if": {}, "native": {}, "new": {},
	"operator": {}, "public": {}, "return": {}, "sizeof": {}, "sleep": {},
	"state": {}, "static": {}, "stock": {}, "switch": {}, "tagof": {}, "while": {},
}

// The multi-character spellings are from the pinned AMXX sc_tokens table,
// grouped by first byte and ordered longest first.
var operators = [128][]string{
	'*': {"*="}, '/': {"/="}, '%': {"%="}, '+': {"++", "+="}, '-': {"--", "-="},
	'<': {"<<=", "<<", "<="}, '>': {">>>=", ">>>", ">>=", ">>", ">="},
	'&': {"&&", "&="}, '^': {"^="}, '|': {"||", "|="}, '=': {"=="}, '!': {"!="},
	'.': {"...", ".."}, ':': {"::"},
}

type lexer struct {
	Result
	initial, escape byte
	uncertain       bool
	depth           int
	leading         bool
	active          *Directive
	activeStart     int
}

// Lex returns a flat token/trivia stream even for incomplete or invalid input.
// It does not evaluate conditions, expand macros, or open includes.
func Lex(name string, source []byte, opts Options) Result {
	initial := opts.InitialEscape
	if initial == 0 {
		initial = '^'
	}
	l := lexer{Result: Result{Name: name, Source: source, LineStarts: []int{0}},
		initial: initial, escape: initial, leading: true}
	for i := 0; i < len(source); {
		if end := newlineEnd(source, i); end != i {
			l.LineStarts = append(l.LineStarts, end)
			i = end
		} else {
			i++
		}
	}
	for i := 0; i < len(source); {
		if l.active != nil && i >= l.active.End {
			l.finishDirective()
		}
		item := l.next(i)
		if l.uncertain {
			item.Flags |= Uncertain
		}
		l.Items = append(l.Items, item)
		i = item.End
	}
	if l.active != nil {
		l.finishDirective()
	}
	l.Items = append(l.Items, Item{Span: Span{len(source), len(source)}, Kind: EOF})
	return l.Result
}

func (l *lexer) next(i int) Item {
	src := l.Source
	c := src[i]
	item := Item{Span: Span{i, i + 1}}
	switch {
	case i == 0 && bytes.HasPrefix(src, []byte{0xef, 0xbb, 0xbf}):
		item.Kind, item.End = BOM, 3
	case newlineEnd(src, i) > i:
		item.Kind, item.End = LineBreak, newlineEnd(src, i)
		l.leading = true
	case horizontal(c):
		item.Kind = Whitespace
		for item.End < len(src) && horizontal(src[item.End]) {
			item.End++
		}
	case continuationEnd(src, i) > i:
		item.Kind, item.End = LineContinuation, continuationEnd(src, i)
	case starts(src, i, "//"):
		item.Kind, item.End = LineComment, i+2
		for item.End < len(src) && newlineEnd(src, item.End) == item.End {
			if end := continuationEnd(src, item.End); end != item.End {
				item.End = end
			} else {
				item.End++
			}
		}
	case starts(src, i, "/*"):
		item.Kind = BlockComment
		if end := bytes.Index(src[i+2:], []byte("*/")); end >= 0 {
			item.End = i + 4 + end
		} else {
			item.End = len(src)
			l.report(&item, UnterminatedBlock)
		}
		if bytes.IndexAny(src[i:item.End], "\r\n") >= 0 {
			l.leading = true
		}
	case c == '#' && l.leading && l.active == nil:
		item.Kind = DirectiveMarker
		d := directiveAt(src, i)
		l.Directives = append(l.Directives, d)
		l.active = &d
		l.activeStart = len(l.Items) + 1
		l.leading = false
	default:
		l.leading = false
		item = l.token(item)
	}
	return item
}

func (l *lexer) token(item Item) Item {
	src, start := l.Source, item.Start
	c := src[start]
	if quote, flags := quotedAt(src, start, l.escape); quote >= 0 {
		item.Kind, item.Flags = String, flags
		if src[quote] == '\'' {
			item.Kind = Character
		}
		item.End = quote + 1
		for item.End < len(src) {
			i := item.End
			if src[i] == 0 || newlineEnd(src, i) > i {
				break
			}
			if src[i] == src[quote] {
				item.End++
				return item
			}
			if end := continuationEnd(src, i); end != i {
				item.End = end
			} else if src[i] == l.escape && i+1 < len(src) && src[i+1] != 0 && newlineEnd(src, i+1) == i+1 {
				// The pinned scanner skips escaped quote boundaries even for
				// raw strings; raw affects decoding, which this lexer does not do.
				item.End += 2
			} else {
				item.End++
			}
		}
		l.report(&item, UnterminatedQuote)
		return item
	}

	if digit(c) {
		item.Kind, item.End = scanNumber(src, start)
		if item.Kind == Unknown {
			l.report(&item, InvalidNumber)
		}
		return item
	}
	if nameStart(c) {
		for item.End < len(src) && namePart(src[item.End]) {
			item.End++
		}
		name := string(src[start:item.End])
		item.Kind = Identifier
		switch {
		case name == "_":
			item.Kind = Placeholder
		case name == "@":
			item.Kind = Operator
		default:
			if _, ok := keywords[name]; ok {
				item.Kind = Keyword
			}
		}
		return item
	}
	if c < 128 {
		for _, op := range operators[c] {
			if starts(src, start, op) {
				item.Kind, item.End = Operator, start+len(op)
				return item
			}
		}
	}
	switch {
	case strings.ContainsRune("+-*/%&|^~!<>=?#", rune(c)):
		item.Kind = Operator
	case strings.ContainsRune("()[]{};,:.", rune(c)):
		item.Kind = Punctuation
	default:
		item.Kind = Unknown
		if c >= utf8.RuneSelf {
			_, size := utf8.DecodeRune(src[start:])
			item.End = start + size
		}
		l.report(&item, UnknownByte)
	}
	return item
}

func (l *lexer) report(item *Item, code DiagnosticCode) {
	item.Flags |= Malformed
	l.Diagnostics = append(l.Diagnostics, Diagnostic{Span: item.Span, Code: code})
}

func (l *lexer) finishDirective() {
	d := l.active
	l.active = nil
	switch d.Name {
	case "if", "ifdef", "ifndef":
		l.depth++
	case "endif":
		if l.depth > 0 {
			l.depth--
		}
	case "include", "tryinclude":
		l.setUncertain(d.Span)
	case "pragma":
		value, found, complete := l.pragmaCtrlchar(d)
		if !found {
			return
		}
		if l.depth != 0 || !complete {
			l.setUncertain(d.Span)
		} else {
			l.escape, l.uncertain = value, false
		}
	}
}

func (l *lexer) setUncertain(span Span) {
	if !l.uncertain {
		l.Diagnostics = append(l.Diagnostics, Diagnostic{Span: span, Code: UncertainEscape})
	}
	l.uncertain = true
}

func directiveAt(src []byte, start int) Directive {
	i := start + 1
	for i < len(src) && horizontal(src[i]) {
		i++
	}
	word := i
	for i < len(src) && namePart(src[i]) {
		i++
	}
	d := Directive{Span: Span{start, len(src)}, Name: string(src[word:i])}
	for line := i; line < len(src); {
		end := line
		for end < len(src) && newlineEnd(src, end) == end {
			end++
		}
		last := end
		for last > line && horizontal(src[last-1]) {
			last--
		}
		if end < len(src) && last > line && src[last-1] == '\\' {
			d.Continued = true
			line = newlineEnd(src, end)
			continue
		}
		d.End = newlineEnd(src, end)
		break
	}
	return d
}

func (l *lexer) pragmaCtrlchar(d *Directive) (byte, bool, bool) {
	// Only a directly spelled ctrlchar with zero arguments or one integer
	// can change the provisional mode. Ignore comments but never evaluate
	// expressions, interpolate a macro, or join split tokens.
	var words [3]Item
	n := 0
	for _, item := range l.Items[l.activeStart:] {
		if item.Start >= d.End {
			break
		}
		switch item.Kind {
		case Whitespace, LineBreak, LineContinuation, BlockComment, LineComment:
			continue
		}
		if n == len(words) {
			n++
			break
		}
		words[n] = item
		n++
	}
	if n < 2 || string(l.Bytes(words[0].Span)) != "pragma" || string(l.Bytes(words[1].Span)) != "ctrlchar" {
		return 0, false, false
	}
	if d.Continued || n > 3 || (n == 3 && words[2].Kind != Integer) {
		return 0, true, false
	}
	if n == 2 {
		return l.initial, true, true
	}
	arg := l.Bytes(words[2].Span)
	base := 10
	if bytes.HasPrefix(arg, []byte("0x")) {
		base, arg = 16, arg[2:]
	} else if bytes.HasPrefix(arg, []byte("0b")) {
		base, arg = 2, arg[2:]
	}
	number, err := strconv.ParseUint(strings.ReplaceAll(string(arg), "_", ""), base, 8)
	return byte(number), true, err == nil && number > 0
}

func quotedAt(src []byte, i int, esc byte) (int, Flags) {
	if src[i] == '"' || src[i] == '\'' {
		return i, 0
	}
	if i+1 < len(src) && src[i+1] == '"' {
		if src[i] == '!' {
			return i + 1, Packed
		}
		if src[i] == esc {
			return i + 1, Raw
		}
	}
	if i+2 < len(src) && src[i+2] == '"' &&
		(src[i] == '!' && src[i+1] == esc || src[i] == esc && src[i+1] == '!') {
		return i + 2, Packed | Raw
	}
	return -1, 0
}

func scanNumber(src []byte, start int) (Kind, int) {
	i, kind := start, Integer
	base := byte(10)
	if starts(src, i, "0b") {
		base, i = 2, i+2
	} else if starts(src, i, "0x") {
		base, i = 16, i+2
	}
	for i < len(src) && (baseDigit(src[i], base) || src[i] == '_') {
		i++
	}
	if base == 10 && i+1 < len(src) && src[i] == '.' && digit(src[i+1]) {
		kind, i = Rational, i+2
		for i < len(src) && (digit(src[i]) || src[i] == '_') {
			i++
		}
		if i < len(src) && src[i] == 'e' {
			i++
			if i < len(src) && src[i] == '-' {
				i++
			}
			exp := i
			for i < len(src) && digit(src[i]) {
				i++
			}
			if i == exp {
				kind = Unknown
			}
		}
	}
	if i < len(src) && namePart(src[i]) {
		kind = Unknown
		for i < len(src) && namePart(src[i]) {
			i++
		}
	}
	return kind, i
}

func starts(src []byte, i int, text string) bool { return bytes.HasPrefix(src[i:], []byte(text)) }
func digit(c byte) bool                          { return c >= '0' && c <= '9' }
func alpha(c byte) bool                          { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func nameStart(c byte) bool                      { return alpha(c) || c == '_' || c == '@' }
func namePart(c byte) bool                       { return nameStart(c) || digit(c) }
func baseDigit(c, base byte) bool {
	return digit(c) && c-'0' < base || base == 16 && (c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F')
}
func horizontal(c byte) bool { return c == ' ' || c == '\t' || c == '\v' || c == '\f' }
func newlineEnd(src []byte, i int) int {
	if i == len(src) {
		return i
	}
	switch src[i] {
	case '\r':
		if i+1 < len(src) && src[i+1] == '\n' {
			return i + 2
		}
		return i + 1
	case '\n':
		return i + 1
	}
	return i
}
func continuationEnd(src []byte, i int) int {
	if src[i] != '\\' {
		return i
	}
	end := i + 1
	for end < len(src) && horizontal(src[end]) {
		end++
	}
	if next := newlineEnd(src, end); next != end {
		return next
	}
	return i
}
