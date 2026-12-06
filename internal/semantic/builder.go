package semantic

import "github.com/wopox1337/go-amxx-compiler/internal/syntax"

type bindingKey struct {
	scope     ScopeID
	namespace Namespace
	name      string
}

type builder struct {
	Model
	opts                                Options
	declarations                        map[bindingKey][]SymbolID
	macroEvents                         map[string][]macroEvent
	active                              map[string]bool
	symbolOrder, refOrder               []int
	order, includeBytes, includeLookups int
	unknownIncludes                     []unknownInclude
	opaqueFlow, opaqueUnit              bool
	verifiedGlobals                     map[SymbolID]globalEvidence
}

type unknownInclude struct {
	order int
	guard GuardID
}

func (b *builder) open(src Source, includedBy IncludeID) FileID {
	tree := syntax.Parse(src.Name, src.Bytes, b.opts.Syntax)
	b.Files = append(b.Files, File{Source: src, IncludedBy: includedBy, Syntax: tree})
	return FileID(len(b.Files))
}

func (b *builder) walkFile(file FileID, scope ScopeID, guard GuardID) {
	f := b.Files[file-1]
	b.active[f.Name] = true
	previousFlow := b.opaqueFlow
	b.opaqueFlow = false
	ast := b.walk(file, f.Syntax.Root, scope, guard)
	b.opaqueFlow = previousFlow
	delete(b.active, f.Name)
	b.Files[file-1].AST = ast
}

func (b *builder) scope(kind ScopeKind, parent ScopeID, loc Location) ScopeID {
	b.Scopes = append(b.Scopes, Scope{Kind: kind, Location: loc, Parent: parent})
	return ScopeID(len(b.Scopes))
}

type lexeme struct {
	text string
	item syntax.Item
}

func (b *builder) direct(file FileID, n *syntax.Node) []lexeme {
	f := b.Files[file-1]
	var out []lexeme
	for _, c := range n.Children {
		if c.Kind != syntax.TokenNode {
			continue
		}
		t := f.Syntax.Lexed.Items[c.Token]
		if t.Kind.IsTrivia() || t.Kind == syntax.EOF {
			continue
		}
		out = append(out, lexeme{string(f.Bytes[t.Start:t.End]), t})
	}
	return out
}

func (b *builder) addSymbol(n *Node, name lexeme, k SymbolKind, ns Namespace, tags []ReferenceID, static bool) {
	loc := Location{n.Location.File, name.item.Span}
	b.Symbols = append(b.Symbols, Symbol{Name: name.text, Kind: k, Namespace: ns, Location: loc, Scope: n.Scope, Guard: n.Guard, Tags: tags, Static: static})
	id := SymbolID(len(b.Symbols))
	b.order++
	b.symbolOrder = append(b.symbolOrder, b.order)
	declScope := n.Scope
	if ns == TagName {
		declScope = 1
	}
	key := bindingKey{declScope, ns, name.text}
	b.declarations[key] = append(b.declarations[key], id)
	n.Symbols = append(n.Symbols, id)
}

func (b *builder) addRef(n *Node, name lexeme, ns Namespace) ReferenceID {
	if name.item.Flags&syntax.Malformed != 0 {
		return 0
	}
	b.References = append(b.References, Reference{Name: name.text, Namespace: ns, Location: Location{n.Location.File, name.item.Span}, Scope: n.Scope, Guard: n.Guard})
	id := ReferenceID(len(b.References))
	b.order++
	b.refOrder = append(b.refOrder, b.order)
	n.References = append(n.References, id)
	return id
}

func ident(x lexeme) bool {
	return x.item.Kind == syntax.Identifier || x.item.Kind == syntax.Placeholder
}

func has(words []lexeme, text string) bool {
	for _, w := range words {
		if w.text == text {
			return true
		}
	}
	return false
}

// walk needs parent context only for declarator kind/static and the function
// body's shared scope. All derived facts retain the scope they were read in.
func (b *builder) walk(file FileID, n *syntax.Node, scope ScopeID, guard GuardID) *Node {
	return b.visit(file, n, scope, guard, context{})
}

type context struct {
	decl       SymbolKind
	static     bool
	shareBlock bool
	skipAtom   bool
}

func (b *builder) visit(file FileID, raw *syntax.Node, scope ScopeID, guard GuardID, cx context) *Node {
	switch raw.Kind {
	case syntax.TokenNode, syntax.MissingNode, syntax.ImplicitEndNode:
		return nil
	}
	n := &Node{Kind: raw.Kind, Location: Location{file, raw.Span}, Scope: scope, Guard: guard}
	var child context
	switch n.Kind {
	case syntax.ErrorNode:
		return n
	case syntax.DirectiveNode:
		b.directive(n, b.direct(file, raw))
		return n
	case syntax.ConditionalNode:
		b.walkConditional(n, raw)
		return n
	case syntax.FunctionNode:
		words := b.functionHeader(file, raw)
		name, tags := b.declaratorName(n, words)
		if name != nil {
			k := Function
			if has(words, "native") {
				k = Native
			}
			if has(words, "forward") {
				k = Forward
			}
			b.addSymbol(n, *name, k, ValueName, tags, has(words, "static"))
		}
		scope = b.scope(FunctionScope, scope, n.Location)
		child.shareBlock = true
	case syntax.BlockNode:
		if !cx.shareBlock {
			scope = b.scope(BlockScope, scope, n.Location)
			n.Scope = scope
		}
	case syntax.LoopNode:
		if words := b.direct(file, raw); len(words) > 0 && words[0].text == "for" {
			scope = b.scope(LoopScope, scope, n.Location)
			n.Scope = scope
		}
	case syntax.VariableNode:
		words := b.direct(file, raw)
		child.decl, child.static = Variable, has(words, "static")
		if has(words, "const") {
			child.decl = Constant
		}
	case syntax.DeclaratorNode, syntax.ParameterNode, syntax.EnumMemberNode:
		words := b.direct(file, raw)
		name, tags := b.declaratorName(n, words)
		k := cx.decl
		if n.Kind == syntax.ParameterNode {
			k = Parameter
		}
		if n.Kind == syntax.EnumMemberNode {
			k = EnumMember
		}
		for _, c := range raw.Children {
			if n.Kind == syntax.ParameterNode && c.Kind == syntax.InitializerNode &&
				(name == nil || c.End <= name.item.Start) {
				for _, tag := range b.tagSet(file, c) {
					tags = append(tags, b.addRef(n, tag, TagName))
				}
				continue
			}
			if cn := b.walk(file, c, scope, guard); cn != nil {
				n.Children = append(n.Children, cn)
			}
		}
		if name != nil {
			b.addSymbol(n, *name, k, ValueName, tags, cx.static)
		}
		return n
	case syntax.EnumNode:
		words := b.enumHeader(file, raw)
		name, tags := b.enumHeaderSymbols(n, words)
		if name != nil {
			b.addSymbol(n, *name, Constant, ValueName, tags, false)
		}
	case syntax.UnaryNode:
		words := b.direct(file, raw)
		if len(words) >= 2 && ident(words[0]) && words[1].text == ":" {
			b.addRef(n, words[0], TagName)
		}
	case syntax.AtomNode:
		words := b.direct(file, raw)
		if len(words) == 1 && ident(words[0]) && words[0].text != "_" && !cx.skipAtom {
			b.addRef(n, words[0], ValueName)
		}
	case syntax.LabelNode:
		words := b.direct(file, raw)
		if len(words) > 0 && ident(words[0]) {
			n.Scope = b.functionScope(scope)
			b.addSymbol(n, words[0], Label, LabelName, nil, false)
		}
	case syntax.JumpNode:
		words := b.direct(file, raw)
		if len(words) > 0 && words[0].text == "goto" {
			for _, c := range raw.Children {
				if c.Kind == syntax.AtomNode {
					w := b.direct(file, c)
					if len(w) == 1 && ident(w[0]) {
						b.addRef(n, w[0], LabelName)
						child.skipAtom = true
					}
				}
			}
		}
	}
	for _, c := range raw.Children {
		if cn := b.visit(file, c, scope, guard, child); cn != nil {
			n.Children = append(n.Children, cn)
		}
	}
	if n.Kind == syntax.VariableNode {
		b.observeGlobal(n)
	}
	return n
}

func (b *builder) functionScope(scope ScopeID) ScopeID {
	for scope != 0 && b.Scopes[scope-1].Kind != FunctionScope && b.Scopes[scope-1].Parent != 0 {
		scope = b.Scopes[scope-1].Parent
	}
	return scope
}

// Only the declaration prefix supplies a name: state names and prototype
// aliases after the parameter list do not declare a different function.
func (b *builder) functionHeader(file FileID, n *syntax.Node) []lexeme {
	for i, c := range n.Children {
		if c.Kind == syntax.ParametersNode || c.Kind == syntax.BlockNode || c.Kind == syntax.MissingNode {
			return b.direct(file, &syntax.Node{Children: n.Children[:i]})
		}
	}
	return b.direct(file, n)
}

func (b *builder) enumHeader(file FileID, n *syntax.Node) []lexeme {
	for i, c := range n.Children {
		if c.Kind == syntax.GroupNode || c.Kind == syntax.EnumMemberNode ||
			(c.Kind == syntax.TokenNode && string(b.Files[file-1].Bytes[c.Start:c.End]) == "{") {
			return b.direct(file, &syntax.Node{Children: n.Children[:i]})
		}
	}
	return b.direct(file, n)
}

func (b *builder) enumHeaderSymbols(n *Node, words []lexeme) (*lexeme, []ReferenceID) {
	for i := 1; i < len(words); i++ {
		if !ident(words[i]) {
			continue
		}
		if i+1 < len(words) && words[i+1].text == ":" {
			if words[i].text != "_" {
				b.addSymbol(n, words[i], Tag, TagName, nil, false)
			}
			continue
		}
		w := words[i]
		// In Pawn, an enum name without explicit tag also defines a tag.
		if i == 1 {
			b.addSymbol(n, w, Tag, TagName, nil, false)
		}
		return &w, nil
	}
	return nil, nil
}

func (b *builder) declaratorName(n *Node, words []lexeme) (*lexeme, []ReferenceID) {
	var tags []ReferenceID
	// Pawn array-returning functions may place extents before the
	// function name, as in native [MAX_FMT_LENGTH]fmt(...). An
	// identifier in an extent is not the declaration's name.
	depth := 0
	for i, w := range words {
		if n.Kind == syntax.FunctionNode {
			switch w.text {
			case "[":
				depth++
				continue
			case "]":
				if depth == 0 {
					return nil, tags
				}
				depth--
				continue
			}
			if depth > 0 {
				continue
			}
		}
		if w.text == "=" || w.text == "..." {
			break
		}
		if !ident(w) {
			continue
		}
		if i+1 < len(words) && words[i+1].text == ":" {
			tags = append(tags, b.addRef(n, w, TagName))
			continue
		}
		if w.text == "_" {
			continue
		}
		return &w, tags
	}
	return nil, tags
}

func (b *builder) tagSet(file FileID, n *syntax.Node) []lexeme {
	var out []lexeme
	for _, c := range n.Children {
		if c.Kind != syntax.AtomNode {
			continue
		}
		w := b.direct(file, c)
		if len(w) == 1 && ident(w[0]) {
			out = append(out, w[0])
		}
	}
	return out
}
