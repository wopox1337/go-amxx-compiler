package semantic

import (
	"bytes"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

type ExpansionStatus string

const (
	ExpansionComplete ExpansionStatus = "complete"
	ExpansionUnknown  ExpansionStatus = "unknown"
)

type ExpansionReason string

const (
	MacroEnvironment ExpansionReason = "uncertain-environment"
	MacroPattern     ExpansionReason = "unsupported-pattern"
	MacroInvocation  ExpansionReason = "unsupported-invocation"
	MacroReplacement ExpansionReason = "unsupported-replacement"
	MacroBoundary    ExpansionReason = "requires-surrounding-tokens"
	MacroLimit       ExpansionReason = "expansion-limit"
	MacroCycle       ExpansionReason = "expansion-cycle"
)

// ExpansionFrameID is one-based and local to an individual MacroExpansion.
type ExpansionFrameID int
type MacroExpansion struct {
	Reference  ReferenceID
	Invocation Location
	Status     ExpansionStatus
	Reason     ExpansionReason
	// Unknown expansions may retain confirmed frames but have no output.
	Frames []ExpansionFrame
	Pieces []ExpansionPiece
}
type ExpansionFrame struct {
	Macro  MacroID
	Parent ExpansionFrameID
	// A nested invocation can contain bytes from different original files.
	Invocation []ExpansionPiece
	Arguments  []MacroArgument
}
type MacroArgument struct {
	Slot uint8
	// Captured bytes, including spaces between the argument delimiters.
	Pieces []ExpansionPiece
}
type ExpansionPiece struct {
	Origin Location
	Frame  ExpansionFrameID
	// Immediate %digit site, when the bytes were copied from an argument.
	Placeholder Location
}

// ExpandedText reconstructs a known replacement from original byte slices.
func (m *Model) ExpandedText(id ExpansionID) ([]byte, bool) {
	if id <= 0 || int(id) > len(m.Expansions) || m.Expansions[id-1].Status != ExpansionComplete {
		return nil, false
	}
	var out []byte
	for _, p := range m.Expansions[id-1].Pieces {
		l := p.Origin
		out = append(out, m.Files[l.File-1].Bytes[l.Start:l.End]...)
	}
	return out, true
}

const (
	maxExpansionSites = 128
	maxExpansionSteps = 32
	maxExpansionBytes = 2048
)

type mappedByte struct {
	ch          byte
	file        FileID
	at          int
	frame       ExpansionFrameID
	placeholder Location
}

func (b *builder) mapped(loc Location) []mappedByte {
	raw := b.Files[loc.File-1].Bytes[loc.Start:loc.End]
	out := make([]mappedByte, len(raw))
	for i, c := range raw {
		out[i] = mappedByte{ch: c, file: loc.File, at: loc.Start + i}
	}
	return out
}

func mappedText(marked []mappedByte) []byte {
	out := make([]byte, len(marked))
	for i, b := range marked {
		out[i] = b.ch
	}
	return out
}

func pieces(marked []mappedByte) []ExpansionPiece {
	var out []ExpansionPiece
	for _, b := range marked {
		if len(out) > 0 {
			p := &out[len(out)-1]
			if p.Origin.File == b.file && p.Origin.End == b.at && p.Frame == b.frame && p.Placeholder == b.placeholder {
				p.Origin.End++
				continue
			}
		}
		out = append(out, ExpansionPiece{Origin: Location{b.file, syntax.Span{Start: b.at, End: b.at + 1}}, Frame: b.frame, Placeholder: b.placeholder})
	}
	return out
}

type expander struct {
	*builder
	MacroExpansion
	reference Reference
	order     int
}

func (b *builder) traceMacro(id ReferenceID, r Reference, order int) MacroExpansion {
	p := expander{builder: b, MacroExpansion: MacroExpansion{Reference: id, Invocation: r.Location, Status: ExpansionUnknown}, reference: r, order: order}
	ids, status := b.lookupMacroMode(r, order, true)
	if status != Resolved || len(ids) != 1 {
		p.Reason = MacroEnvironment
		return p.MacroExpansion
	}
	initial, why := p.rootInput(ids[0])
	if why != "" {
		p.Reason = why
		return p.MacroExpansion
	}
	out, why := p.expand(initial, ids[0])
	if why != "" {
		p.Reason = why
		return p.MacroExpansion
	}
	p.Status, p.Pieces = ExpansionComplete, pieces(out)
	return p.MacroExpansion
}

func (p *expander) rootInput(id MacroID) ([]mappedByte, ExpansionReason) {
	f := p.Files[p.Invocation.File-1]
	lines := f.Syntax.Lexed.LineStarts
	j := sort.SearchInts(lines, p.Invocation.Start+1)
	end := len(f.Bytes)
	if j < len(lines) {
		end = lines[j]
	}
	for end > p.Invocation.End && (f.Bytes[end-1] == '\r' || f.Bytes[end-1] == '\n') {
		end--
	}
	if end-p.Invocation.Start > maxExpansionBytes {
		return nil, MacroLimit
	}
	if m := p.Macros[id-1]; m.Patterned {
		slots, ok := p.patternSlots(m)
		if !ok {
			return nil, MacroPattern
		}
		callEnd, _, why := matchCall(f.Bytes[p.Invocation.Start:end], p.Invocation.End-p.Invocation.Start, slots)
		if why != "" {
			return nil, why
		}
		p.Invocation.End = p.Invocation.Start + callEnd
	}
	return p.mapped(p.Invocation), ""
}

type expansionState struct {
	text string
	at   int
}

func (p *expander) expand(input []mappedByte, next MacroID) ([]mappedByte, ExpansionReason) {
	seen := make(map[expansionState]bool)
	start := 0
	for {
		raw := mappedText(input)
		state := expansionState{string(raw), start}
		if seen[state] {
			return nil, MacroCycle
		}
		seen[state] = true
		t, why := expansionTokens(raw)
		if why != "" {
			return nil, why
		}
		var found *syntax.Item
		for i := range t {
			x := &t[i]
			if x.Start < start {
				continue
			}
			if x.Kind == syntax.Keyword {
				return nil, MacroReplacement
			}
			if x.Kind == syntax.Integer || x.Kind == syntax.Rational {
				if !walkNumericPrefixes(string(raw[x.Start:x.End]), func(start, end int) bool {
					r := p.reference
					r.Name = string(raw[x.Start+start : x.Start+end])
					_, status := p.lookupMacroMode(r, p.order, true)
					return status == Unresolved
				}) {
					return nil, MacroBoundary
				}
				continue
			}
			if x.Kind != syntax.Identifier && x.Kind != syntax.Placeholder {
				continue
			}
			if forbiddenPrefix(string(raw[x.Start:x.End])) {
				return nil, MacroReplacement
			}
			if next == 0 {
				r := p.reference
				r.Name = string(raw[x.Start:x.End])
				ids, status := p.lookupMacroMode(r, p.order, true)
				if status == Unresolved {
					continue
				}
				if status != Resolved || len(ids) != 1 {
					return nil, MacroEnvironment
				}
				next = ids[0]
			}
			found = x
			break
		}
		if found == nil {
			if next != 0 {
				return nil, MacroInvocation
			}
			return input, ""
		}
		if len(p.Frames) >= maxExpansionSteps {
			return nil, MacroLimit
		}
		end, replacement, why := p.substitute(input, raw, *found, next)
		if why != "" {
			return nil, why
		}
		if found.Start+len(replacement)+len(input)-end > maxExpansionBytes {
			return nil, MacroLimit
		}
		left, right := byte(0), byte(0)
		if found.Start > 0 {
			left = input[found.Start-1].ch
		} else if p.Invocation.Start > 0 {
			left = p.Files[p.Invocation.File-1].Bytes[p.Invocation.Start-1]
		}
		if end < len(input) {
			right = input[end].ch
		} else if src := p.Files[p.Invocation.File-1].Bytes; p.Invocation.End < len(src) {
			right = src[p.Invocation.End]
		}
		if len(replacement) == 0 {
			if unsafeJoin(left, right) {
				return nil, MacroBoundary
			}
		} else if unsafeJoin(left, replacement[0].ch) || unsafeJoin(replacement[len(replacement)-1].ch, right) {
			return nil, MacroBoundary
		}
		out := make([]mappedByte, 0, found.Start+len(replacement)+len(input)-end)
		out = append(out, input[:found.Start]...)
		out = append(out, replacement...)
		out = append(out, input[end:]...)
		input, start, next = out, found.Start, 0
	}
}

func (p *expander) substitute(input []mappedByte, raw []byte, head syntax.Item, id MacroID) (int, []mappedByte, ExpansionReason) {
	m := p.Macros[id-1]
	end := head.End
	var bindings []binding
	if m.Patterned {
		slots, ok := p.patternSlots(m)
		if !ok {
			return 0, nil, MacroPattern
		}
		var why ExpansionReason
		end, bindings, why = matchCall(raw, end, slots)
		if why != "" {
			return 0, nil, why
		}
	}
	if loc := m.Replacement; loc.End-loc.Start > maxExpansionBytes {
		return 0, nil, MacroLimit
	}
	replacement := p.mapped(m.Replacement)
	if _, why := expansionTokens(mappedText(replacement)); why != "" {
		return 0, nil, why
	}
	frame := ExpansionFrame{Macro: id, Parent: input[head.Start].frame, Invocation: pieces(input[head.Start:end])}
	frameID := ExpansionFrameID(len(p.Frames) + 1)
	args := [10][]mappedByte{}
	for _, a := range bindings {
		args[a.slot] = input[a.start:a.end]
		frame.Arguments = append(frame.Arguments, MacroArgument{Slot: a.slot, Pieces: pieces(args[a.slot])})
	}
	p.Frames = append(p.Frames, frame)
	var out []mappedByte
	for i := 0; i < len(replacement); i++ {
		x := replacement[i]
		if x.ch == '%' && i+1 < len(replacement) && digitByte(replacement[i+1].ch) {
			y := replacement[i+1]
			arg := args[y.ch-'0']
			// A %digit without a supported binding is ambiguous.
			if len(bindings) == 0 || arg == nil {
				return 0, nil, MacroReplacement
			}
			placeholder := Location{x.file, syntax.Span{Start: x.at, End: y.at + 1}}
			if len(out)+len(arg) > maxExpansionBytes {
				return 0, nil, MacroLimit
			}
			for _, r := range arg {
				r.frame = frameID
				r.placeholder = placeholder
				out = append(out, r)
			}
			i++
		} else {
			x.frame = frameID
			out = append(out, x)
		}
	}
	return end, out, ""
}

func (b *builder) patternSlots(m Macro) ([]uint8, bool) {
	raw := b.Files[m.Pattern.File-1].Bytes[m.Pattern.Start:m.Pattern.End]
	if len(raw) > 128 || !bytes.HasPrefix(raw, []byte(m.Name)) {
		return nil, false
	}
	suffix := raw[len(m.Name):]
	if len(suffix) < 2 || suffix[0] != '(' || suffix[len(suffix)-1] != ')' {
		return nil, false
	}
	suffix = suffix[1 : len(suffix)-1]
	var slots []uint8
	var seen uint16
	for len(suffix) > 0 {
		if len(suffix) < 2 || suffix[0] != '%' || !digitByte(suffix[1]) {
			return nil, false
		}
		slot := suffix[1] - '0'
		if seen&(1<<slot) != 0 {
			return nil, false
		}
		seen |= 1 << slot
		slots = append(slots, slot)
		suffix = suffix[2:]
		if len(suffix) == 0 {
			break
		}
		if suffix[0] != ',' || len(suffix) < 2 {
			return nil, false
		}
		suffix = suffix[1:]
	}
	return slots, true
}

type binding struct {
	slot       uint8
	start, end int
}

func matchCall(raw []byte, head int, slots []uint8) (int, []binding, ExpansionReason) {
	open := head
	for open < len(raw) && (raw[open] == ' ' || raw[open] == '\t') {
		open++
	}
	if open == len(raw) || raw[open] != '(' {
		return 0, nil, MacroBoundary
	}
	tokens := syntax.Lex("", raw[open:], syntax.Options{}).Items
	var args []binding
	var closers []byte
	begin := open + 1
	for _, t := range tokens[1:] {
		start, end := open+t.Start, open+t.End
		if t.Kind == syntax.EOF {
			break
		}
		if t.Kind == syntax.LineBreak || t.Kind == syntax.LineContinuation || t.Kind == syntax.LineComment ||
			t.Kind == syntax.BlockComment || t.Kind == syntax.String || t.Kind == syntax.Character ||
			t.Kind == syntax.Unknown || t.Flags&syntax.Malformed != 0 {
			return 0, nil, MacroInvocation
		}
		if end-start != 1 {
			continue
		}
		switch c := raw[start]; c {
		case '(', '[', '{':
			if len(closers) >= 16 {
				return 0, nil, MacroLimit
			}
			next := byte(')')
			if c == '[' {
				next = ']'
			}
			if c == '{' {
				next = '}'
			}
			closers = append(closers, next)
		case ')', ']', '}':
			if len(closers) > 0 {
				if closers[len(closers)-1] != c {
					return 0, nil, MacroInvocation
				}
				closers = closers[:len(closers)-1]
				continue
			}
			if c != ')' {
				return 0, nil, MacroInvocation
			}
			if len(slots) == 0 && len(bytes.TrimSpace(raw[begin:start])) == 0 {
				return end, nil, ""
			}
			if len(args) != len(slots)-1 || len(bytes.TrimSpace(raw[begin:start])) == 0 {
				return 0, nil, MacroInvocation
			}
			args = append(args, binding{slots[len(args)], begin, start})
			return end, args, ""
		case ',':
			if len(closers) > 0 {
				continue
			}
			if len(args) >= len(slots)-1 || len(bytes.TrimSpace(raw[begin:start])) == 0 {
				return 0, nil, MacroInvocation
			}
			args = append(args, binding{slots[len(args)], begin, start})
			begin = end
		}
	}
	return 0, nil, MacroInvocation
}

func digitByte(c byte) bool { return c >= '0' && c <= '9' }
func alphaByte(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func wordByte(c byte) bool  { return alphaByte(c) || digitByte(c) || c == '_' }

func forbiddenPrefix(s string) bool {
	// In the pinned preprocessor, defined is special even outside #if.
	return strings.HasPrefix(s, "defined") && (len(s) == len("defined") || !alphaByte(s[len("defined")]))
}

func expansionTokens(raw []byte) ([]syntax.Item, ExpansionReason) {
	for _, c := range raw {
		if !wordByte(c) && !strings.ContainsRune(" \t+-*/%&|^~!<>=?:.(),[]{}", rune(c)) {
			return nil, MacroReplacement
		}
	}
	items := syntax.Lex("", raw, syntax.Options{}).Items
	for _, x := range items {
		if x.Kind == syntax.Unknown || x.Kind == syntax.LineComment || x.Kind == syntax.BlockComment || x.Flags&syntax.Malformed != 0 {
			return nil, MacroReplacement
		}
	}
	return items, ""
}

func unsafeJoin(left, right byte) bool {
	if wordByte(left) && wordByte(right) {
		return true
	}
	if left == '.' && digitByte(right) || digitByte(left) && right == '.' {
		return true
	}
	const operators = "+-*/%&|^~!<>=?.:"
	return left != 0 && right != 0 &&
		strings.ContainsRune(operators, rune(left)) && strings.ContainsRune(operators, rune(right))
}

// Pawn's macro scanner also considers alphabetic prefixes in a numeric
// token (e.g. xF in 0xF). The supported subset does not change those tokens.
func walkNumericPrefixes(raw string, visit func(start, end int) bool) bool {
	for at := 0; at < len(raw); {
		if !alphaByte(raw[at]) && raw[at] != '_' {
			at++
			continue
		}
		end := at + 1
		for end < len(raw) && wordByte(raw[end]) {
			end++
		}
		if !visit(at, end) {
			return false
		}
		at = end
	}
	return true
}
