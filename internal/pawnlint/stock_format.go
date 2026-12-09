package pawnlint

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Direct Pawn-vararg APIs in the pinned AMXX SDK and their zero-based
// format positions. Verify the declaration's header as well as its name.
// vformat/vdformat read a forwarded argument vector; fmt's hidden array
// return argument isn't a source variadic argument.
type stockFormatCall struct {
	header string
	slot   int
}

var stockFormatCalls = map[string]stockFormatCall{
	"format": {"string.inc", 2}, "formatex": {"string.inc", 2}, "fmt": {"string.inc", 0},
	// See format_amxstring calls in amxmodx/amxmodx.cpp at the pinned SDK revision.
	"server_print": {"amxmodx.inc", 0}, "console_print": {"amxmodx.inc", 1},
	"client_print": {"amxmodx.inc", 2}, "client_print_color": {"amxmodx.inc", 2},
	"log_amx": {"amxmodx.inc", 0}, "log_message": {"amxmodx.inc", 0},
	// AlliedModders edfa842: amxmodx.cpp (HUD, console, logs and
	// precache_event), natives.cpp (log_error), and file.cpp (file I/O).
	"show_hudmessage": {"amxmodx.inc", 1}, "show_dhudmessage": {"amxmodx.inc", 1},
	"ShowSyncHudMsg": {"amxmodx.inc", 2}, "engclient_print": {"amxmodx.inc", 2},
	"console_cmd": {"amxmodx.inc", 1}, "client_cmd": {"amxmodx.inc", 1}, "server_cmd": {"amxmodx.inc", 0},
	"elog_message": {"amxmodx.inc", 0}, "log_to_file": {"amxmodx.inc", 1}, "log_error": {"amxmodx.inc", 1},
	"abort": {"amxmodx.inc", 1}, "precache_event": {"amxmodx.inc", 1},
	"fprintf": {"file.inc", 1}, "filesize": {"file.inc", 0},
	// AlliedModders edfa842 amxmodx.cpp:set_fail_state: only calls the
	// formatter if the actual AMX argument count is greater than one.
	"set_fail_state": {"amxmodx.inc", 0},
}

type formatBinding struct {
	name              string
	slots             formatSlots
	rawSingleArgument bool
	stockRuntime      bool
}

func checkLiteralFormat(c *Context) {
	if c.language == nil {
		return
	}
	a := c.language.stockSymbols
	stock := a != nil
	project := c.language.projectFormats
	if project != nil {
		a = project.model
		stock = project.verifiedStock
	} else if !stock {
		a = c.language.symbols
	}
	if a == nil {
		return
	}
	contracts := c.localFormatContracts()
	var forwarders map[syntax.Span]formatSlots
	if stock {
		forwarders = c.verifiedFormatForwarders(a)
	}
	calls := map[syntax.Span]formatBinding{}
	for _, r := range a.References {
		if r.Location.File != 1 || r.Namespace != pawn.ValueName || r.Guard != 0 ||
			r.Status != pawn.Resolved || len(r.Candidates) != 1 ||
			r.MacroStatus != pawn.Unresolved || len(r.MacroCandidates) != 0 {
			continue
		}
		s, _ := a.Declaration(r.Candidates[0])
		if s.Guard != 0 {
			continue
		}
		if s.Kind == pawn.Function && s.Location.File == 1 {
			if slots, ok := forwarders[syntax.Span(s.Location.Span)]; ok {
				calls[syntax.Span(r.Location.Span)] = formatBinding{name: r.Name, slots: slots, stockRuntime: true}
			}
			continue
		}
		if s.Kind != pawn.Native {
			continue
		}
		var slots formatSlots
		var rawSingleArgument, stockRuntime bool
		if s.Location.File == 1 {
			var ok bool
			slots, ok = contracts[syntax.Span(s.Location.Span)]
			if !ok {
				continue
			}
		} else if project != nil && project.contracts[s.Location.File] != nil {
			var ok bool
			slots, ok = project.contracts[s.Location.File][syntax.Span(s.Location.Span)]
			if !ok {
				continue
			}
		} else {
			spec, known := stockFormatCalls[r.Name]
			if !stock || !known || s.Location.File < 2 || a.Files[s.Location.File-1].Source.Name != spec.header {
				continue
			}
			slots = formatSlots{firstFormat: spec.slot, firstArgument: spec.slot + 1}
			rawSingleArgument = r.Name == "set_fail_state"
			stockRuntime = true
		}
		calls[syntax.Span(r.Location.Span)] = formatBinding{name: r.Name, slots: slots, rawSingleArgument: rawSingleArgument, stockRuntime: stockRuntime}
	}
	if len(calls) == 0 {
		return
	}
	var shapes map[syntax.Span]formatCellShape
	if c.rule == LiteralFormatType {
		shapes = c.formatVariableShapes(a)
	}
	var visit func(*syntax.Node)
	visit = func(n *syntax.Node) {
		if n.Kind == syntax.CallNode && c.Definite(n.Span) {
			var callee, args *syntax.Node
			for _, ch := range n.Children {
				switch ch.Kind {
				case syntax.AtomNode:
					callee = ch
				case syntax.ArgumentsNode:
					args = ch
				}
			}
			if callee != nil && args != nil {
				if ref, ok := calls[callee.Span]; ok {
					c.checkFormatArguments(ref, args, shapes, stock)
				}
			}
		}
		for _, ch := range n.Children {
			visit(ch)
		}
	}
	visit(c.Tree.Root)
}

func (c *Context) checkFormatArguments(binding formatBinding, args *syntax.Node, shapes map[syntax.Span]formatCellShape, verifiedStock bool) {
	slots := binding.slots
	var positional []*syntax.Node
	for _, ch := range args.Children {
		switch ch.Kind {
		case syntax.TokenNode:
			continue
		case syntax.NamedArgumentNode, syntax.ErrorNode, syntax.MissingNode:
			return
		}
		// '_' requests a default argument; its effective value/position is
		// not modeled by the direct source argument count.
		if ch.Kind == syntax.AtomNode {
			ts := c.significant(ch)
			if len(ts) == 1 && ts[0].Kind == syntax.Placeholder {
				return
			}
		}
		positional = append(positional, ch)
	}
	if binding.rawSingleArgument && len(positional) == 1 {
		return
	}
	slot := slots.firstFormat
	if len(positional) <= slot {
		return // A missing required parameter is the compiler's diagnostic.
	}
	format, span, ok := c.fixedFormatString(positional[slot], verifiedStock)
	if !ok {
		return
	}
	specs, translationSlots, ok := parseFormatOperands(format, verifiedStock, binding.stockRuntime)
	if !ok {
		return
	}
	operands := positional[min(slots.firstArgument, len(positional)):]
	if c.rule == LiteralFormatType {
		// A dictionary entry may consume operands before the next directive.
		if translationSlots == 0 {
			c.checkFormatOperandTypes(specs, operands, shapes, verifiedStock, binding.stockRuntime)
		}
	} else if translationSlots > 0 {
		if minimum := len(specs) + translationSlots; len(operands) < minimum {
			noun := "arguments"
			if minimum == 1 {
				noun = "argument"
			}
			c.Emit(span, fmt.Sprintf("%s format requires at least %d variadic %s; only %d supplied", binding.name, minimum, noun, len(operands)))
		}
	} else if len(operands) < len(specs) {
		c.Emit(span, fmt.Sprintf("%s format describes %d variadic arguments; only %d supplied", binding.name, len(specs), len(operands)))
	}
}

// The pinned AMXX scanner (libpc300/sc2.c) joins plain literal segments
// before decoding them. Preserve the source range, and parse the combined
// string so a specifier or %% can cross a segment boundary. Limit this proof
// to one physical line; preprocessing between lines is not modeled here.
func (c *Context) fixedFormatString(n *syntax.Node, verifiedStock bool) (string, syntax.Span, bool) {
	if verifiedStock {
		n = singleFormatExpression(n)
	}
	if n == nil {
		return "", syntax.Span{}, false
	}
	if n.Kind == syntax.AtomNode {
		tokens := c.significant(n)
		if len(tokens) == 1 {
			s, ok := c.plainFormatSegment(tokens[0])
			if !ok && verifiedStock && s != "" {
				s, ok = normalizeStockFormatControls(s)
			}
			return s, tokens[0].Span, ok
		}
		return "", syntax.Span{}, false
	}
	if !verifiedStock || n.Kind != syntax.StringConcatNode ||
		n.End-n.Start > 4095 || strings.ContainsAny(string(c.Tree.Lexed.Bytes(n.Span)), "\r\n") {
		return "", syntax.Span{}, false
	}
	segments, operators := semanticChildren(n), c.significant(n)
	if len(segments) < 2 || len(operators) != len(segments)-1 {
		return "", syntax.Span{}, false
	}
	for _, op := range operators {
		if c.sourceWord(op) != "+" {
			return "", syntax.Span{}, false
		}
	}
	var out strings.Builder
	for _, segment := range segments {
		tokens := c.significant(segment)
		if segment.Kind != syntax.AtomNode || len(tokens) != 1 {
			return "", syntax.Span{}, false
		}
		s, ok := c.plainFormatSegment(tokens[0])
		if !ok || strings.IndexFunc(s, func(r rune) bool { return r < ' ' }) >= 0 {
			return "", syntax.Span{}, false
		}
		out.WriteString(s)
	}
	return out.String(), n.Span, true
}

func (c *Context) plainFormatSegment(t syntax.Item) (string, bool) {
	if t.Kind != syntax.String || t.Flags&(syntax.Packed|syntax.Raw|syntax.Malformed) != 0 {
		return "", false
	}
	s := c.sourceWord(t)
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", false
	}
	s = s[1 : len(s)-1]
	// Never let an unmodeled escape disappear at a concatenation boundary.
	return s, !strings.ContainsAny(s, "^\\\x00\r\n")
}

// The pinned AMXX scanner's litchar decodes ^n, ^r and ^t, and reads
// decimal escapes greedily with an optional terminating semicolon. Model only
// single-digit ^1 through ^4 (chat colors); leave ^0, multi-digit or hex codes,
// other escapes, backslashes, and joins of escaped segments unmodeled.
// These non-NUL control characters cannot start or complete a directive in
// atcprintf. Substitute a space, not nothing, for operand counting only.
func normalizeStockFormatControls(s string) (string, bool) {
	if strings.ContainsAny(s, "\\\x00\r\n") {
		return "", false
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '^' {
			out.WriteByte(s[i])
			continue
		}
		i++
		if i == len(s) {
			return "", false
		}
		switch s[i] {
		case 'n', 'r', 't':
		case '1', '2', '3', '4':
			if i+1 < len(s) {
				next := s[i+1]
				if next >= '0' && next <= '9' {
					return "", false
				}
				if next == ';' {
					i++
				}
			}
		default:
			return "", false
		}
		out.WriteByte(' ')
	}
	return out.String(), true
}

// Source literals and unambiguous declarations supply narrow shape evidence;
// do not infer the type of arbitrary expressions, casts or packed/raw strings.
// Parentheses around one expression preserve its value and binding. Do not
// pick a child from a list, or look through a cast, index or operator.
func singleFormatExpression(n *syntax.Node) *syntax.Node {
	for n.Kind == syntax.GroupNode {
		children := semanticChildren(n)
		if len(children) != 1 {
			return nil
		}
		n = children[0]
	}
	return n
}

func (c *Context) checkFormatOperandTypes(specs []byte, operands []*syntax.Node, shapes map[syntax.Span]formatCellShape, verifiedStock, stockRuntime bool) {
	for i := 0; i < min(len(specs), len(operands)); i++ {
		operand := operands[i]
		if verifiedStock {
			operand = singleFormatExpression(operand)
		}
		if operand == nil || operand.Kind != syntax.AtomNode {
			continue
		}
		tokens := c.significant(operand)
		if len(tokens) != 1 || tokens[0].Flags&(syntax.Packed|syntax.Raw|syntax.Malformed) != 0 {
			continue
		}
		token, spec := tokens[0], specs[i]
		var expected, actual string
		switch token.Kind {
		case syntax.String:
			if spec != 's' {
				expected, actual = "a scalar value", "a string literal"
			}
		case syntax.Integer, syntax.Character:
			if spec == 's' {
				expected, actual = "a string", "a scalar literal"
			} else if spec == 'f' && stockRuntime && token.Kind == syntax.Integer && isSmallDecimalCell(c.sourceWord(token)) {
				expected, actual = "a Float value", "a decimal integer literal (its bits are read as a float, not converted)"
			}
		case syntax.Identifier:
			switch shapes[token.Span] {
			case formatCellScalar:
				if spec == 's' {
					expected, actual = "a string", "a declared scalar"
				}
			case formatCellFloatScalar:
				if spec == 's' {
					expected, actual = "a string", "a declared scalar (Float)"
				} else if spec == 'd' || spec == 'i' || spec == 'u' {
					expected, actual = "an integer cell", "a declared Float scalar"
				}
			case formatCellArray:
				if spec != 's' {
					expected, actual = "a scalar value", "a declared array"
				}
			}
		case syntax.Rational:
			if spec == 's' {
				expected, actual = "a string", "a rational literal"
			} else if spec != 'f' {
				expected, actual = "an integer cell", "a rational literal"
			}
		}
		if expected != "" {
			c.Emit(token.Span, fmt.Sprintf("Format operand %d for %%%c expects %s, not %s", i+1, spec, expected, actual))
		}
	}
}

// The stock formatter reads the operand bits as binary32. A positive
// integer below 2^23 has a zero exponent and nonzero fraction: it cannot
// represent the written integer as a float. Limit the warning to ordinary
// decimal spelling; zero, raw bit-like spellings and explicit casts are silent.
func isSmallDecimalCell(word string) bool {
	if len(word) == 0 || word[0] < '1' || word[0] > '9' {
		return false
	}
	_, err := strconv.ParseUint(word, 10, 23)
	return err == nil
}

type formatCellShape uint8

const (
	formatCellUnknown formatCellShape = iota
	formatCellScalar
	formatCellArray
	formatCellFloatScalar
)

// The pinned atcprintf reads a cell for the known scalar specifiers, and a
// string starting at the addressed argument for %s. Array shape is therefore
// enough to flag obvious mismatches, but not to prove that an array is a valid
// string. Use the existing semantic binding + declarator, never the spelling
// of the argument alone. Keep reference parameters, includes and macros out
// of the declaration proof until their preprocessing/storage is established.
func (c *Context) formatVariableShapes(a *pawn.Analysis) map[syntax.Span]formatCellShape {
	if len(a.Files) == 0 || a.Files[0].AST == nil {
		return nil
	}
	macroNames := make(map[string]bool)
	for _, m := range a.Macros {
		// A local macro could rewrite a declaration prefix or an entire
		// statement before binding. Don't infer its resulting shape.
		if m.Location.File == 1 {
			return nil
		}
		macroNames[m.Name] = true
	}

	// The semantic snapshot identifies parameters but does not record whether
	// they are references or carry a tag set. Require a simple declarator in the
	// lossless tree before using its shape.
	parameters := make(map[syntax.Span]syntax.Span)
	walkCST(c.Tree.Root, func(n *syntax.Node) {
		if n.Kind == syntax.ParameterNode && c.Definite(n.Span) {
			if name, ok := c.simpleFormatParameterName(n); ok {
				parameters[n.Span] = name
			}
		}
	})

	decls := make(map[pawn.SymbolID]formatCellShape)
	var visit func(*pawn.Node)
	visit = func(n *pawn.Node) {
		kind := n.Kind
		parameterName, simpleParameter := parameters[syntax.Span(n.Location.Span)]
		if (kind == pawn.NodeKind(syntax.DeclaratorNode) ||
			kind == pawn.NodeKind(syntax.ParameterNode) && simpleParameter) && n.Guard == 0 &&
			c.Definite(syntax.Span(n.Location.Span)) && len(n.Symbols) == 1 {
			id := n.Symbols[0]
			s, ok := a.Declaration(id)
			if ok && s.Location.File == 1 && !macroNames[s.Name] &&
				(s.Kind == pawn.Variable || s.Kind == pawn.Parameter && simpleParameter &&
					syntax.Span(s.Location.Span) == parameterName) {
				shape := formatCellScalar
				for _, child := range n.Children {
					if child.Kind == pawn.NodeKind(syntax.IndexNode) {
						shape = formatCellArray
						break
					}
				}
				if shape == formatCellScalar && stockFloatDeclaration(a, s) {
					shape = formatCellFloatScalar
				}
				decls[id] = shape
			}
		}
		for _, child := range n.Children {
			visit(child)
		}
	}
	visit(a.Files[0].AST)
	shapes := make(map[syntax.Span]formatCellShape)
	for _, ref := range a.References {
		if ref.Location.File != 1 || ref.Namespace != pawn.ValueName || ref.Guard != 0 ||
			ref.Status != pawn.Resolved || len(ref.Candidates) != 1 ||
			ref.MacroStatus != pawn.Unresolved || len(ref.MacroCandidates) != 0 || macroNames[ref.Name] {
			continue
		}
		if shape := decls[ref.Candidates[0]]; shape != formatCellUnknown {
			shapes[syntax.Span(ref.Location.Span)] = shape
		}
	}
	return shapes
}

// Accept only [const] [tag:] name before dimensions/defaults. A tag set,
// variadic or reference declarator is not a shape proof.
func (c *Context) simpleFormatParameterName(n *syntax.Node) (syntax.Span, bool) {
	for _, child := range n.Children {
		if child.Kind == syntax.InitializerNode {
			return syntax.Span{}, false
		}
	}
	tokens := c.significant(n)
	if len(tokens) > 0 && c.sourceWord(tokens[0]) == "const" {
		tokens = tokens[1:]
	}
	if len(tokens) > 2 && tokens[0].Kind == syntax.Identifier && c.sourceWord(tokens[1]) == ":" {
		tokens = tokens[2:]
	}
	if len(tokens) == 0 || tokens[0].Kind != syntax.Identifier ||
		len(tokens) > 1 && c.sourceWord(tokens[1]) != "=" {
		return syntax.Span{}, false
	}
	return tokens[0].Span, true
}

// Only classify a declaration whose tag uniquely binds to the pinned
// float.inc pragma. Raw bit-printing specifiers and arbitrary casts stay
// outside the check; the tag is evidence of declared intent, not runtime type.
func stockFloatDeclaration(a *pawn.Analysis, sym pawn.Symbol) bool {
	if len(sym.Tags) != 1 || sym.Tags[0] <= 0 || int(sym.Tags[0]) > len(a.References) {
		return false
	}
	ref := a.References[sym.Tags[0]-1]
	if ref.Name != "Float" || ref.Namespace != pawn.TagName || ref.Guard != 0 ||
		ref.Status != pawn.Resolved || len(ref.Candidates) != 1 ||
		ref.MacroStatus != pawn.Unresolved || len(ref.MacroCandidates) != 0 {
		return false
	}
	tag, ok := a.Declaration(ref.Candidates[0])
	return ok && tag.Kind == pawn.Tag && tag.Location.File > 1 &&
		int(tag.Location.File) <= len(a.Files) && a.Files[tag.Location.File-1].Source.Name == "float.inc"
}

// Recognize only the fixed-arity common subset of pinned AMXX atcprintf.
// Translation (%L, %l) can consume additional arguments from a dictionary.
// Other or escape-sensitive formats are left completely unclassified.
func countFormatOperands(format string) (int, bool) {
	specs, _, ok := parseFormatOperands(format, false, false)
	return len(specs), ok
}

// Translation consumes its selector/key first, then interprets a runtime
// dictionary entry (AMXX edfa842, amxmodx/format.cpp, atcprintf).
func parseFormatOperands(format string, verifiedStock, stockRuntime bool) ([]byte, int, bool) {
	if strings.ContainsAny(format, "^\\\x00\r\n") {
		return nil, 0, false
	}
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	var specs []byte
	var translationSlots int
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i < len(format) && format[i] == '%' {
			continue
		}
		// Only model the plain directives for a proven stock formatter.
		if stockRuntime && i < len(format) && (format[i] == 'L' || format[i] == 'l') {
			translationSlots++ // key
			if format[i] == 'L' {
				translationSlots++ // explicit language or player selector
			}
			continue
		}
		if verifiedStock && len(format)-i >= 3 && format[i:i+2] == "0-" &&
			format[i+2] >= '1' && format[i+2] <= '9' {
			// AMXX atcprintf accepts ZEROPAD before LADJUST as well.
			// Keep this alternate order scoped to a single pair of
			// flags followed by a nonzero, bounded width.
			i += 2
		} else if i < len(format) && format[i] == '-' {
			i++
		}
		// Bound width and precision digit counts to avoid modeling
		// implementation-specific arithmetic overflow.
		start := i
		for i < len(format) && isDigit(format[i]) {
			i++
		}
		if i-start > 6 {
			return nil, 0, false
		}
		if i < len(format) && format[i] == '.' {
			i++
			start = i
			for i < len(format) && isDigit(format[i]) {
				i++
			}
			if i-start > 6 {
				return nil, 0, false
			}
		}
		if i == len(format) || !strings.ContainsRune("bcdiufxXsnN", rune(format[i])) {
			return nil, 0, false
		}
		specs = append(specs, format[i])
	}
	return specs, translationSlots, true
}
