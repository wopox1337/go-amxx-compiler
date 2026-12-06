// Package pawn analyzes raw AMX Mod X Pawn source in memory. It never
// runs a compiler, reads the filesystem or network, or executes user code.
// Facts are for navigation and analysis, not proof that source compiles.
package pawn

// Span is a zero-based, half-open byte range (not a rune or UTF-16 range).
type Span struct{ Start, End int }
type Location struct {
	File FileID
	Span
}

// Source.Text holds original bytes, which need not be valid UTF-8. Name is a
// caller-defined identity; the analyzer never opens it.
type Source struct {
	Name string
	Text string
}

// IncludeResolver runs synchronously. Return a consistent canonical name for
// the same source so that recursive includes can be detected.
type IncludeResolver func(IncludeRequest) (Source, bool)

type Options struct {
	InitialEscape        byte // zero selects Pawn's caret
	StrictSemicolons     bool
	ResolveInclude       IncludeResolver
	EvaluateConditions   bool
	TraceMacroExpansions bool
	ConditionInputs      ConditionInputs
	// Nonpositive bounds use 128 resolver calls and 16 MiB of included text.
	MaxIncludes, MaxIncludeBytes int
}

// Analysis is a detached, caller-owned snapshot. IDs are one-based indexes
// into the corresponding slices, with zero meaning no link. IDs are local to
// this snapshot and must not be persisted across edits.
type Analysis struct {
	Files      []File
	Scopes     []Scope
	Guards     []Guard
	Symbols    []Symbol
	References []Reference
	Includes   []Include
	Macros     []Macro
	Tags       []TagIdentity
	Conditions []Condition
	Expansions []MacroExpansion
}

type FileID int

type ScopeID int

type SymbolID int

type ReferenceID int

type GuardID int

type IncludeID int

type MacroID int

type ExpansionID int

type TagID int

type ScopeKind string

type Scope struct {
	Kind     ScopeKind
	Location Location
	Parent   ScopeID
}

type Namespace string

type SymbolKind string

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

type Guard struct {
	Parent      GuardID
	Conditional Location
	Arm         Location
	Activity    Activity
}

type Node struct {
	Kind       NodeKind
	Location   Location
	Scope      ScopeID
	Guard      GuardID
	Symbols    []SymbolID
	References []ReferenceID
	Children   []*Node
}

type Activity uint8

type ConditionDecision string

type Condition struct {
	Location Location
	Guard    GuardID
	Decision ConditionDecision
	// Reads are ordered token lookups. A read through a macro alias has
	// its call site in the containing macro's replacement source.
	Reads []ConditionRead
}

type ConditionRead struct {
	Name        string
	Location    Location
	DefinedTest bool
	Candidates  []MacroID
	// Symbol is the earlier source declaration, if used as evidence.
	Symbol   SymbolID
	Evidence ConditionEvidence
	Status   Status
}

type ConditionInputs struct {
	// Constants contains the invocation's numeric compiler symbols, such
	// as compiler.Request.Defines (CLI NAME=value), not text macros.
	Constants map[string]int32
	// Absent is an explicit caller guarantee that the compiler symbol is
	// absent at these query sites, including across compiler passes. It is
	// not inferred from missing raw declarations. Pending macro or source
	// evidence still takes precedence.
	Absent map[string]bool
	// EarlierGlobals enables evidence from the verified plain source
	// declarations new NAME; and const NAME = nonnegativeDecimal;.
	EarlierGlobals bool
}

type ConditionEvidence string

type ExpansionStatus string

type ExpansionReason string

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

type IncludeRequest struct {
	From   string
	Path   string
	Quoted bool
	// LocalSearch is true for quoted or bare operands and false for angle forms.
	LocalSearch bool
	Optional    bool
}

type IncludeStatus string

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

const (
	FileScope     ScopeKind = "file"
	FunctionScope ScopeKind = "function"
	BlockScope    ScopeKind = "block"
	LoopScope     ScopeKind = "loop"
)

const (
	ValueName        Namespace = "value"
	TagName          Namespace = "tag"
	LabelName        Namespace = "label"
	PreprocessorName Namespace = "preprocessor"
)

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

const (
	Resolved    Status = "resolved"
	Conditional Status = "conditional"
	Ambiguous   Status = "ambiguous"
	Unresolved  Status = "unresolved"
	Unknown     Status = "unknown"
	Builtin     Status = "builtin"
	Implicit    Status = "implicit"
)

const (
	ActivityUnknown Activity = iota
	ActivityActive
	ActivityInactive
)

const (
	ConditionUnknown ConditionDecision = "unknown"
	ConditionTrue    ConditionDecision = "true"
	ConditionFalse   ConditionDecision = "false"
	ConditionSkipped ConditionDecision = "skipped"
)

const (
	EvidenceMacro          ConditionEvidence = "macro"
	EvidenceCallerConstant ConditionEvidence = "caller-constant"
	EvidenceCallerAbsent   ConditionEvidence = "caller-absent"
	EvidenceEarlierGlobal  ConditionEvidence = "earlier-global"
)

const (
	ExpansionComplete ExpansionStatus = "complete"
	ExpansionUnknown  ExpansionStatus = "unknown"
)

const (
	MacroEnvironment ExpansionReason = "uncertain-environment"
	MacroPattern     ExpansionReason = "unsupported-pattern"
	MacroInvocation  ExpansionReason = "unsupported-invocation"
	MacroReplacement ExpansionReason = "unsupported-replacement"
	MacroBoundary    ExpansionReason = "requires-surrounding-tokens"
	MacroLimit       ExpansionReason = "expansion-limit"
	MacroCycle       ExpansionReason = "expansion-cycle"
)

const (
	IncludeLoaded      IncludeStatus = "loaded"
	IncludeUnavailable IncludeStatus = "unavailable"
	IncludeOpaque      IncludeStatus = "nonliteral"
	IncludeCycle       IncludeStatus = "cycle"
	IncludeLimited     IncludeStatus = "limit"
	IncludeInactive    IncludeStatus = "inactive"
	IncludeDeferred    IncludeStatus = "conditional"
)
