package pawn

// File combines the concrete tree and semantic AST with original source.
type File struct {
	Source      Source
	IncludedBy  IncludeID
	Tokens      []Token
	Directives  []Directive
	LineStarts  []int
	Diagnostics []Diagnostic
	Syntax      *SyntaxNode
	AST         *Node
}

type TokenKind string

const (
	TokenEOF              TokenKind = "eof"
	TokenBOM              TokenKind = "bom"
	TokenWhitespace       TokenKind = "whitespace"
	TokenLineBreak        TokenKind = "line-break"
	TokenLineContinuation TokenKind = "line-continuation"
	TokenLineComment      TokenKind = "line-comment"
	TokenBlockComment     TokenKind = "block-comment"
	TokenDirectiveMarker  TokenKind = "directive-marker"
	TokenIdentifier       TokenKind = "identifier"
	TokenKeyword          TokenKind = "keyword"
	TokenPlaceholder      TokenKind = "placeholder"
	TokenInteger          TokenKind = "integer"
	TokenRational         TokenKind = "rational"
	TokenString           TokenKind = "string"
	TokenCharacter        TokenKind = "character"
	TokenOperator         TokenKind = "operator"
	TokenPunctuation      TokenKind = "punctuation"
	TokenUnknown          TokenKind = "unknown"
)

type TokenFlags uint8

const (
	TokenPacked TokenFlags = 1 << iota
	TokenRaw
	TokenUncertain
	TokenMalformed
)

// Tokens, in order, partition the original bytes, followed by zero-width EOF.
type Token struct {
	Span
	Kind  TokenKind
	Flags TokenFlags
}
type Directive struct {
	Span
	Name      string
	Continued bool
}
type DiagnosticKind string

const (
	LexicalDiagnostic DiagnosticKind = "lexical"
	SyntaxDiagnostic  DiagnosticKind = "syntax"
)

type Diagnostic struct {
	Span
	Kind          DiagnosticKind
	Code, Message string
}

// NodeKind names the source construct. Consumers should allow new kinds.
type NodeKind string

const (
	NodeFile        NodeKind = "file"
	NodeToken       NodeKind = "token"
	NodeError       NodeKind = "error"
	NodeMissing     NodeKind = "missing"
	NodeImplicitEnd NodeKind = "implicit-terminator"
	NodeDirective   NodeKind = "directive"
	NodeConditional NodeKind = "conditional"
	NodeBranch      NodeKind = "branch"
	NodeFunction    NodeKind = "function"
	NodeBlock       NodeKind = "block"
	NodeVariable    NodeKind = "variable-declaration"
	NodeEnum        NodeKind = "enum"
)

// Token is a zero-based File.Tokens index for NodeToken, or -1 otherwise.
type SyntaxNode struct {
	Span
	Kind     NodeKind
	Token    int
	Detail   string
	Children []*SyntaxNode
}
