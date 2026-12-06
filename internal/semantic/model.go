// Package semantic builds navigation and analysis facts from raw AMXX Pawn
// syntax. It does not replace compiler preprocessing or type checking.
package semantic

import "github.com/wopox1337/go-amxx-compiler/internal/syntax"

// IDs are 1-based indices into their corresponding Model slices. Zero is none.
// IDs and slice order are deterministic for the same sources and resolver.
// Across edits, use locations and names rather than persisting IDs.
type FileID int
type ScopeID int
type SymbolID int
type ReferenceID int
type GuardID int
type IncludeID int
type MacroID int
type ExpansionID int
type TagID int

// Location is a half-open byte range in one source occurrence.
type Location struct {
	File FileID
	syntax.Span
}

type Source struct {
	Name  string
	Bytes []byte
}

type File struct {
	Source
	IncludedBy IncludeID
	AST        *Node
	// Syntax retains raw provenance and both lexical and parser diagnostics.
	Syntax syntax.Tree
}

// Node is the semantic projection of a CST construct. Raw trivia, missing
// delimiters and implicit terminators remain available through File.Syntax.
// Recovered error subtrees are opaque; they do not produce semantic facts.
type Node struct {
	Kind       syntax.NodeKind
	Location   Location
	Scope      ScopeID
	Guard      GuardID
	Symbols    []SymbolID
	References []ReferenceID
	Children   []*Node
}

type ScopeKind string

const (
	FileScope     ScopeKind = "file"
	FunctionScope ScopeKind = "function"
	BlockScope    ScopeKind = "block"
	LoopScope     ScopeKind = "loop"
)

type Scope struct {
	Kind     ScopeKind
	Location Location
	Parent   ScopeID
}

// Guard records one conditional arm. Sibling arms of the same conditional
// are mutually exclusive. Guard zero is unconditional.
type Guard struct {
	Parent      GuardID
	Conditional Location
	Arm         Location
	Activity    Activity
}

type Namespace string

const (
	ValueName        Namespace = "value"
	TagName          Namespace = "tag"
	LabelName        Namespace = "label"
	PreprocessorName Namespace = "preprocessor"
)

type SymbolKind string

const (
	Variable   SymbolKind = "variable"
	Constant   SymbolKind = "constant"
	Parameter  SymbolKind = "parameter"
	Function   SymbolKind = "function"
	Forward    SymbolKind = "forward"
	Native     SymbolKind = "native"
	EnumMember SymbolKind = "enum-member"
	Tag        SymbolKind = "tag"
	Label      SymbolKind = "label"
)

type Symbol struct {
	Name      string
	Kind      SymbolKind
	Namespace Namespace
	Location  Location
	Scope     ScopeID
	Guard     GuardID
	// Tag is a reference to the declared tag spelling, if present. It is
	// not an inferred type. Tags on overload sets may have several entries.
	Tags   []ReferenceID
	Static bool
}

type Status string

const (
	Resolved    Status = "resolved"
	Conditional Status = "conditional"
	Ambiguous   Status = "ambiguous"
	Unresolved  Status = "unresolved"
	Unknown     Status = "unknown"
	Builtin     Status = "builtin"
	Implicit    Status = "implicit"
)

// TagIdentity records AMXX's case-sensitive, compilation-wide spelling
// identity, independently of whether that name has a source declaration.
type TagIdentity struct {
	Name    string
	Builtin bool
}

type Reference struct {
	Name      string
	Namespace Namespace
	Location  Location
	Scope     ScopeID
	Guard     GuardID
	Status    Status
	Tag       TagID
	// Candidates are plausible raw declarations, not synthesized expansions.
	Candidates []SymbolID
	// MacroCandidates are preprocessor definitions that might replace this
	// spelling. See MacroStatus. Ordinary bindings can still be useful as
	// fallback navigation when preprocessing is uncertain.
	MacroCandidates []MacroID
	MacroStatus     Status
	Expansion       ExpansionID
}

// Model is an immutable-by-convention index suitable for editor navigation.
// An include expands textually into the surrounding scope; a distinct File
// occurrence retains the exact inclusion path for each declaration.
type Model struct {
	Files      []File
	Scopes     []Scope
	Guards     []Guard
	Symbols    []Symbol
	References []Reference
	Includes   []Include
	Macros     []Macro
	Tags       []TagIdentity
	// Conditions contains opt-in evaluation evidence for #if and #elseif.
	Conditions []Condition
	Expansions []MacroExpansion
}

type Options struct {
	Syntax         syntax.ParseOptions
	ResolveInclude IncludeResolver
	// EvaluateConditions enables conservative, source-ordered conditional
	// analysis. Unknown or inactive include edges are not loaded in this mode.
	EvaluateConditions bool
	// ConditionInputs optionally supplies facts not inferable from macros.
	// It is used only when EvaluateConditions is enabled.
	ConditionInputs ConditionInputs
	// TraceMacroExpansions records bounded replacement provenance without rewriting source.
	TraceMacroExpansions bool
	// Nonpositive limits select 128 includes / 16 MiB of included sources.
	MaxIncludes     int
	MaxIncludeBytes int
}

func Analyze(src Source, opts Options) *Model {
	if opts.MaxIncludes <= 0 {
		opts.MaxIncludes = 128
	}
	if opts.MaxIncludeBytes <= 0 {
		opts.MaxIncludeBytes = 16 << 20
	}
	b := builder{opts: opts, declarations: make(map[bindingKey][]SymbolID), macroEvents: make(map[string][]macroEvent), active: make(map[string]bool)}
	file := b.open(src, 0)
	scope := b.scope(FileScope, 0, Location{file, syntax.Span{Start: 0, End: len(src.Bytes)}})
	b.walkFile(file, scope, 0)
	b.resolve()
	return &b.Model
}
