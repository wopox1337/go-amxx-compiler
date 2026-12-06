package semantic

import (
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"strings"
)

// IncludeResolver is caller-owned: Analyze never reads the filesystem or
// network. Returned names must identify the same source consistently so active
// include recursion can be recognized. A false result means unavailable.
type IncludeResolver func(IncludeRequest) (Source, bool)

type IncludeRequest struct {
	From   string
	Path   string
	Quoted bool
	// LocalSearch is true for quoted or bare operands and false for angle forms.
	LocalSearch bool
	Optional    bool
}

type IncludeStatus string

const (
	IncludeLoaded      IncludeStatus = "loaded"
	IncludeUnavailable IncludeStatus = "unavailable"
	IncludeOpaque      IncludeStatus = "nonliteral"
	IncludeCycle       IncludeStatus = "cycle"
	IncludeLimited     IncludeStatus = "limit"
	IncludeInactive    IncludeStatus = "inactive"
	IncludeDeferred    IncludeStatus = "conditional"
)

type Include struct {
	Request  IncludeRequest
	Location Location
	Operand  Location
	Guard    GuardID
	File     FileID
	Status   IncludeStatus
}

type Macro struct {
	Name        string
	Location    Location
	Pattern     Location
	Replacement Location
	Guard       GuardID
	// Patterned distinguishes raw patterns such as F(%1) from a plain
	// identifier. A patterned use is only a candidate, not an expansion.
	Patterned bool
}

type macroEvent struct {
	id        MacroID // zero means #undef
	order     int
	guard     GuardID
	uncertain bool
}

func (b *builder) directive(n *Node, words []lexeme) {
	if len(words) < 2 {
		return
	}
	switch words[1].text {
	case "include", "tryinclude":
		b.include(n, words[2:], words[1].text == "tryinclude")
	case "if", "elseif":
		for _, x := range words[2:] {
			if x.item.Kind == syntax.Identifier {
				b.addRef(n, x, PreprocessorName)
			}
		}
	case "define":
		if len(words) < 3 || !ident(words[2]) && words[2].item.Kind != syntax.Keyword {
			return
		}
		name := words[2]
		pattern := name.item.Span
		i := 3
		// Adjacent bytes before the first separator form Pawn's raw pattern.
		inPattern := false
		for ; i < len(words) && (inPattern || words[i].item.Start == pattern.End); i++ {
			if words[i].text == "(" {
				inPattern = true
			}
			if words[i].text == ")" {
				inPattern = false
			}
			pattern.End = words[i].item.End
		}
		replace := syntax.Span{Start: pattern.End, End: pattern.End}
		if i < len(words) {
			replace = syntax.Span{Start: words[i].item.Start, End: words[len(words)-1].item.End}
		}
		file := n.Location.File
		b.Macros = append(b.Macros, Macro{Name: name.text, Location: Location{file, name.item.Span},
			Pattern: Location{file, pattern}, Replacement: Location{file, replace}, Guard: n.Guard,
			Patterned: pattern.End != name.item.End})
		b.addMacroEvent(name.text, MacroID(len(b.Macros)), n.Guard)
	case "endinput", "endscript", "error":
		// A possibly reached #endinput cuts off this file only. An
		// observable fatal/unit termination remains opaque after return.
		if b.opts.EvaluateConditions && b.activity(n.Guard) != ActivityInactive {
			if words[1].text == "endinput" {
				b.opaqueFlow = true
			} else {
				b.opaqueUnit = true
			}
		}
	case "undef":
		if len(words) >= 3 && ident(words[2]) {
			b.addMacroEvent(words[2].text, 0, n.Guard)
		}
	case "pragma":
		if len(words) >= 4 && words[2].text == "rational" && ident(words[3]) {
			b.addSymbol(n, words[3], Tag, TagName, nil, false)
		}
	}
}

func (b *builder) addMacroEvent(name string, id MacroID, guard GuardID) {
	b.order++
	b.macroEvents[name] = append(b.macroEvents[name], macroEvent{id: id, order: b.order, guard: guard, uncertain: b.opaqueFlow || b.opaqueUnit})
}

func (b *builder) include(n *Node, words []lexeme, optional bool) {
	from := b.Files[n.Location.File-1]
	rec := Include{Location: n.Location, Guard: n.Guard, Status: IncludeOpaque}
	rec.Request = IncludeRequest{From: from.Name, Optional: optional}
	if len(words) > 0 {
		start, end := words[0].item.Start, words[len(words)-1].item.End
		rec.Operand = Location{n.Location.File, syntax.Span{Start: start, End: end}}
		switch {
		case len(words) == 1 && words[0].item.Kind == syntax.String && words[0].item.Flags&(syntax.Malformed|syntax.Raw|syntax.Packed) == 0 &&
			len(words[0].text) > 2 && words[0].text[0] == '"' && words[0].text[len(words[0].text)-1] == '"':
			path := strings.TrimSpace(words[0].text[1 : len(words[0].text)-1])
			if !strings.ContainsAny(path, "\r\n\x00\"") {
				rec.Request.Path = path
				rec.Request.Quoted = true
				rec.Request.LocalSearch = true
			}
		case len(words) >= 3 && words[0].text == "<" && words[len(words)-1].text == ">" && cleanOperand(from.Bytes, words):
			rec.Request.Path = strings.TrimSpace(string(from.Bytes[words[0].item.End:words[len(words)-1].item.Start]))
		case words[0].text[0] != '<' && !strings.ContainsAny(words[0].text, "\"<>") && cleanOperand(from.Bytes, words):
			rec.Request.Path = string(from.Bytes[start:end])
			rec.Request.LocalSearch = true
		}
	}

	if b.opts.EvaluateConditions {
		switch b.activity(n.Guard) {
		case ActivityInactive:
			rec.Status = IncludeInactive
		case ActivityUnknown:
			rec.Status = IncludeDeferred
		}
	}
	b.Includes = append(b.Includes, rec)
	id := IncludeID(len(b.Includes))
	if rec.Status == IncludeOpaque && rec.Request.Path != "" {
		rec.Status = IncludeUnavailable
	}
	if rec.Status == IncludeUnavailable && b.opts.ResolveInclude != nil {
		if b.includeLookups >= b.opts.MaxIncludes {
			rec.Status = IncludeLimited
		} else {
			b.includeLookups++
			if src, ok := b.opts.ResolveInclude(rec.Request); ok && src.Name != "" {
				switch {
				case b.active[src.Name]:
					rec.Status = IncludeCycle
				case len(src.Bytes) > b.opts.MaxIncludeBytes-b.includeBytes:
					rec.Status = IncludeLimited
				default:
					rec.Status = IncludeLoaded
					b.includeBytes += len(src.Bytes)
					rec.File = b.open(src, id)
				}
			}
		}
	}
	b.Includes[id-1] = rec
	if rec.Status == IncludeLoaded {
		b.walkFile(rec.File, n.Scope, n.Guard)
	} else if rec.Status != IncludeInactive {
		b.order++
		b.unknownIncludes = append(b.unknownIncludes, unknownInclude{b.order, n.Guard})
	}
}

// A logical include line that needs lexical reconstruction is opaque in this
// pass. Only original, unambiguous single-line literal paths reach the resolver.
func cleanOperand(raw []byte, words []lexeme) bool {
	for i, w := range words {
		if w.item.Flags&syntax.Malformed != 0 || strings.ContainsAny(w.text, "\r\n\x00") {
			return false
		}
		if i == 0 {
			continue
		}
		for _, c := range raw[words[i-1].item.End:w.item.Start] {
			if c != ' ' && c != '\t' {
				return false
			}
		}
	}
	return true
}
