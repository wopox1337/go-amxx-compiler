package syntax

// NodeKind describes the editable source structure, not the result of preprocessing.
type NodeKind string

const (
	FileNode          NodeKind = "file"
	TokenNode         NodeKind = "token"
	MissingNode       NodeKind = "missing"
	ImplicitEndNode   NodeKind = "implicit-terminator"
	ErrorNode         NodeKind = "error"
	DirectiveNode     NodeKind = "directive"
	ConditionalNode   NodeKind = "conditional"
	BranchNode        NodeKind = "branch"
	FunctionNode      NodeKind = "function"
	ParametersNode    NodeKind = "parameters"
	ArgumentsNode     NodeKind = "arguments"
	NamedArgumentNode NodeKind = "named-argument"
	ComparisonNode    NodeKind = "comparison-chain"
	StringConcatNode  NodeKind = "string-concatenation"
	ParameterNode     NodeKind = "parameter"
	VariableNode      NodeKind = "variable-declaration"
	DeclaratorNode    NodeKind = "declarator"
	EnumNode          NodeKind = "enum"
	EnumMemberNode    NodeKind = "enum-member"
	BlockNode         NodeKind = "block"
	StatementNode     NodeKind = "expression-statement"
	IfNode            NodeKind = "if"
	LoopNode          NodeKind = "loop"
	SwitchNode        NodeKind = "switch"
	CaseNode          NodeKind = "case"
	JumpNode          NodeKind = "jump"
	LabelNode         NodeKind = "label"
	AtomNode          NodeKind = "atom"
	UnaryNode         NodeKind = "unary-expression"
	BinaryNode        NodeKind = "binary-expression"
	TernaryNode       NodeKind = "conditional-expression"
	CallNode          NodeKind = "call"
	IndexNode         NodeKind = "index"
	GroupNode         NodeKind = "parenthesized"
	InitializerNode   NodeKind = "initializer"
)

// Tree owns a raw syntax tree over Lexed. All original bytes are reachable
// exactly once as TokenNode leaves. A MissingNode has a zero-width span.
type Tree struct {
	Lexed       Result
	Root        *Node
	Diagnostics []ParseDiagnostic
}

type Node struct {
	Span
	Kind NodeKind
	// Token holds a raw item index on TokenNode; -1 otherwise.
	Token    int
	Children []*Node
	// Detail is the directive name, the missing spelling, or an error reason.
	Detail string
}

type ParseDiagnostic struct {
	Span
	Message string
}

// ParseOptions configures the raw-source parser. StrictSemicolons supplies
// the initial invocation mode; only definite local pragmas update that mode.
type ParseOptions struct {
	Options
	StrictSemicolons bool
}

// Parse lexes and parses a raw Pawn buffer without evaluating its preprocessor.
func Parse(name string, source []byte, opts ParseOptions) Tree {
	r := Lex(name, source, opts.Options)
	p := cstParser{Tree: Tree{Lexed: r}, strict: opts.StrictSemicolons,
		dirs: make(map[int]Directive, len(r.Directives)), next: make([]int, len(r.Items))}
	for _, d := range r.Directives {
		p.dirs[d.Start] = d
	}
	next := len(r.Items) - 1
	for i := next; i >= 0; i-- {
		if !r.Items[i].Kind.IsTrivia() {
			next = i
		}
		p.next[i] = next
	}
	children := p.list(true, false)
	p.Root = p.node(FileNode, 0, len(r.Items), children...)
	return p.Tree
}

// parsed spans are item-index ranges until a node is materialized. Parent
// gaps become token leaves, so trivia never has two owners.
type parsed struct {
	lo, hi int
	*Node
}

type cstParser struct {
	Tree
	i, depth, branches int
	next               []int
	dirs               map[int]Directive
	strict, uncertain  bool
}

const maxParseDepth = 128

func (p *cstParser) node(k NodeKind, lo, hi int, children ...parsed) *Node {
	start := p.Lexed.Items[lo].Start
	end := start
	if lo < hi {
		end = p.Lexed.Items[hi-1].End
	}
	n := &Node{Kind: k, Span: Span{start, end}, Token: -1}
	leaf := func(i int) *Node {
		return &Node{Kind: TokenNode, Span: p.Lexed.Items[i].Span, Token: i}
	}
	for _, c := range children {
		for ; lo < c.lo; lo++ {
			n.Children = append(n.Children, leaf(lo))
		}
		n.Children = append(n.Children, c.Node)
		lo = c.hi
	}
	for ; lo < hi; lo++ {
		n.Children = append(n.Children, leaf(lo))
	}
	return n
}

func (p *cstParser) part(k NodeKind, lo int, children ...parsed) parsed {
	return parsed{lo, p.i, p.node(k, lo, p.i, children...)}
}

func (p *cstParser) sig() int   { return p.next[p.i] }
func (p *cstParser) item() Item { return p.Lexed.Items[p.sig()] }
func (p *cstParser) spelling(i int) string {
	return string(p.Lexed.Bytes(p.Lexed.Items[i].Span))
}
func (p *cstParser) at() string { return p.spelling(p.sig()) }
func (p *cstParser) take()      { p.i = p.sig() + 1 }
func (p *cstParser) eat(s string) bool {
	if p.at() != s {
		return false
	}
	p.take()
	return true
}
func (p *cstParser) eol() bool {
	for i := p.i; i < p.sig(); i++ {
		t := p.Lexed.Items[i]
		if t.Kind == LineBreak {
			return true
		}
		if t.Kind == BlockComment {
			for _, b := range p.Lexed.Bytes(t.Span) {
				if b == '\r' || b == '\n' {
					return true
				}
			}
		}
	}
	return false
}
func (p *cstParser) missing(s string) parsed {
	n := p.part(MissingNode, p.i)
	n.Detail = s
	p.Diagnostics = append(p.Diagnostics, ParseDiagnostic{n.Span, "expected " + s})
	return n
}
func (p *cstParser) require(s string, children *[]parsed) {
	if !p.eat(s) {
		*children = append(*children, p.missing(s))
	}
}
func (p *cstParser) error(lo int, reason string) parsed {
	n := p.part(ErrorNode, lo)
	n.Detail = reason
	p.Diagnostics = append(p.Diagnostics, ParseDiagnostic{n.Span, reason})
	return n
}
func (p *cstParser) directiveName() string {
	if p.item().Kind != DirectiveMarker {
		return ""
	}
	return p.dirs[p.item().Start].Name
}
func branchEnd(s string) bool {
	return s == "else" || s == "elseif" || s == "endif"
}
func (p *cstParser) list(top, branch bool) (children []parsed) {
	for p.item().Kind != EOF {
		if (!top && p.at() == "}") || (branch && branchEnd(p.directiveName())) ||
			(!top && p.branches > 0 && branchEnd(p.directiveName())) {
			break
		}
		before := p.i
		children = append(children, p.unit(top))
		if before == p.i {
			children = children[:len(children)-1]
			p.take()
			children = append(children, p.error(before, "unexpected token"))
		}
	}
	return
}

func (p *cstParser) directive() parsed {
	lo := p.sig()
	d := p.dirs[p.item().Start]
	p.take()
	for p.Lexed.Items[p.i].Kind != EOF && p.Lexed.Items[p.i].Start < d.End {
		p.i++
	}
	// An include or branch can change the compiler's semicolon requirement.
	// Retain newline structure but suppress strict-mode separator diagnostics
	// until a definite explicit setting is seen again.
	switch d.Name {
	case "include", "tryinclude":
		p.uncertain = true
	case "pragma":
		if v, ok := p.semicolonPragma(lo, p.i); ok {
			p.uncertain = p.branches != 0
			p.strict = v
		}
	}
	n := p.part(DirectiveNode, lo)
	n.Detail = d.Name
	return n
}

func (p *cstParser) semicolonPragma(lo, hi int) (bool, bool) {
	var words []string
	for i := lo + 1; i < hi; i++ {
		if !p.Lexed.Items[i].Kind.IsTrivia() {
			words = append(words, p.spelling(i))
			if len(words) > 3 {
				return false, false
			}
		}
	}
	if len(words) != 3 || words[0] != "pragma" || words[1] != "semicolon" {
		return false, false
	}
	return words[2] == "1", words[2] == "1" || words[2] == "0"
}

func (p *cstParser) conditional(top bool) parsed {
	lo := p.sig()
	var arms []parsed
	entryStrict, entryUncertain := p.strict, p.uncertain
	anyChange := false
	for {
		begin := p.sig()
		p.strict, p.uncertain = entryStrict, entryUncertain
		d := p.directive()
		p.branches++
		children := append([]parsed{d}, p.list(top, true)...)
		p.branches--
		anyChange = anyChange || p.strict != entryStrict || p.uncertain != entryUncertain
		arms = append(arms, p.part(BranchNode, begin, children...))
		if name := p.directiveName(); name != "elseif" && name != "else" {
			break
		}
	}
	if p.directiveName() == "endif" {
		arms = append(arms, p.directive())
	} else {
		arms = append(arms, p.missing("#endif"))
	}
	p.strict, p.uncertain = entryStrict, entryUncertain || anyChange
	return p.part(ConditionalNode, lo, arms...)
}

func (p *cstParser) unit(top bool) parsed {
	lo := p.sig()
	if p.depth >= maxParseDepth {
		return p.overflow()
	}
	p.depth++
	defer func() { p.depth-- }()
	if p.item().Kind == DirectiveMarker {
		if p.directiveName() == "if" {
			return p.conditional(top)
		}
		return p.directive()
	}
	switch p.at() {
	case "enum":
		return p.enumeration()
	case "new", "const":
		return p.variables()
	case "static", "stock", "public":
		if !p.functionAhead() {
			return p.variables()
		}
	case "native", "forward":
		return p.function()
	}
	if top && p.functionAhead() {
		return p.function()
	}
	if top && p.at() == "}" {
		p.take()
		return p.error(lo, "unmatched closing brace")
	}
	return p.statement()
}

// Keep overflow opaque and make progress without consuming matching
// delimiters of the enclosing structure.
func (p *cstParser) overflow() parsed {
	lo := p.sig()
	var parens, braces, brackets int
	for p.item().Kind != EOF && p.item().Kind != DirectiveMarker {
		s := p.at()
		if p.sig() != lo && parens == 0 && braces == 0 && brackets == 0 &&
			(s == ")" || s == "}" || s == "]" || s == ";" || s == "," || p.eol()) {
			break
		}
		if s == "(" {
			parens++
		}
		if s == ")" {
			parens--
		}
		if s == "{" {
			braces++
		}
		if s == "}" {
			braces--
		}
		if s == "[" {
			brackets++
		}
		if s == "]" {
			brackets--
		}
		p.take()
	}
	if p.i <= lo && p.item().Kind != EOF && p.item().Kind != DirectiveMarker {
		p.take()
	}
	if p.i <= lo {
		return p.missing("nested syntax")
	}
	return p.error(lo, "syntax nesting limit reached")
}
