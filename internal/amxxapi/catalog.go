// Package amxxapi indexes raw native and callback declarations from pinned
// in-memory AMX Mod X include inputs, without running a compiler.
package amxxapi

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/pawn"
)

const maxFiles = 128
const maxBytes = 8 << 20

// Header represents exact, individually pinned source bytes.
type Header struct {
	Path   string
	Text   string
	SHA256 string // lower-case hex digest of the original bytes
}

// Snapshot identifies one caller-selected SDK revision, with no mutable fallback.
type Snapshot struct {
	SDK, Revision string
	Headers       []Header
}

// Options provides entry paths, ordered include directories relative to the
// snapshot ("." is its root), and only caller-proven condition inputs.
type Options struct {
	Roots       []string
	IncludeDirs []string
	Conditions  pawn.ConditionInputs
}

type Availability string

const (
	Observed    Availability = "observed"    // active in the analyzer model, not an ABI guarantee
	Conditional Availability = "conditional" // true preprocessing state not proved
)

// Declaration is source metadata. Forward declarations are callback
// candidates, not proof the game or a module will dispatch them.
type Declaration struct {
	Name         string
	Kind         pawn.SymbolKind
	Path         string
	Span         pawn.Span // full signature, zero-based half-open original-byte span
	Line         int       // one-based
	Signature    string    // verbatim, not normalized or macro-expanded
	Availability Availability
	Deprecated   *Deprecation // nil unless a nearby explicit annotation exists
}

type Deprecation struct {
	Source  string // "pragma" or "doc-comment"
	Message string
}

type IncludeGap struct {
	From, Operand string
	Status        pawn.IncludeStatus
}

type Catalog struct {
	SDK, Revision string
	Declarations  []Declaration
	IncludeGaps   []IncludeGap
}

type key struct {
	file       string
	start, end int
	kind       pawn.SymbolKind
}

// Build returns a deterministic catalog rooted at explicitly selected headers.
// The same raw declaration reached through more than one root appears once;
// separate declarations with the same name are not merged or resolved.
func Build(snapshot Snapshot, opts Options) (Catalog, error) {
	out := Catalog{SDK: snapshot.SDK, Revision: snapshot.Revision}
	if strings.TrimSpace(snapshot.SDK) == "" || len(snapshot.SDK) > 200 ||
		strings.TrimSpace(snapshot.Revision) == "" || len(snapshot.Revision) > 200 ||
		len(snapshot.Headers) == 0 || len(snapshot.Headers) > maxFiles ||
		len(opts.Roots) == 0 || len(opts.Roots) > 16 || len(opts.IncludeDirs) > 16 {
		return Catalog{}, fmt.Errorf("invalid SDK index identity or input size")
	}
	files := make(map[string]pawn.Source, len(snapshot.Headers))
	total := 0
	for _, h := range snapshot.Headers {
		total += len(h.Text)
		if !validPath(h.Path) || h.Path == "." || total > maxBytes || len(h.Text) > 1<<20 {
			return Catalog{}, fmt.Errorf("invalid SDK header path or input size: %q", h.Path)
		}
		if _, ok := files[h.Path]; ok {
			return Catalog{}, fmt.Errorf("duplicate SDK header %q", h.Path)
		}
		hash := sha256.Sum256([]byte(h.Text))
		if hex.EncodeToString(hash[:]) != h.SHA256 {
			return Catalog{}, fmt.Errorf("SDK header digest mismatch: %q", h.Path)
		}
		files[h.Path] = pawn.Source{Name: h.Path, Text: h.Text}
	}
	for _, dir := range opts.IncludeDirs {
		if !validPath(dir) {
			return Catalog{}, fmt.Errorf("invalid include directory %q", dir)
		}
	}
	resolver := func(req pawn.IncludeRequest) (pawn.Source, bool) {
		if !validPath(req.Path) || req.Path == "." {
			return pawn.Source{}, false
		}
		dirs := opts.IncludeDirs
		if len(dirs) == 0 {
			dirs = []string{"."}
		}
		if req.LocalSearch {
			dirs = append([]string{".", path.Dir(req.From)}, dirs...)
		}
		for _, dir := range dirs {
			// AMXX's case-sensitive spelling order inside one search directory.
			for _, name := range []string{req.Path, req.Path + ".inc", req.Path + ".p", req.Path + ".pawn"} {
				if h, ok := files[path.Join(dir, name)]; ok {
					return h, true
				}
			}
		}
		return pawn.Source{}, false
	}

	decls := make(map[key]Declaration)
	gaps := make(map[IncludeGap]bool)
	for _, entry := range opts.Roots {
		root, ok := files[entry]
		if !ok {
			return Catalog{}, fmt.Errorf("SDK root not indexed: %q", entry)
		}
		a := pawn.Analyze(root, pawn.Options{EvaluateConditions: true, ResolveInclude: resolver, ConditionInputs: opts.Conditions, MaxIncludes: maxFiles, MaxIncludeBytes: maxBytes})
		for _, include := range a.Includes {
			if include.Status != pawn.IncludeLoaded && include.Status != pawn.IncludeInactive {
				gaps[IncludeGap{include.Request.From, include.Request.Path, include.Status}] = true
			}
		}
		for _, f := range a.Files {
			collect(a, f, f.AST, firstBarrier(a, f), decls)
		}
	}
	for _, d := range decls {
		out.Declarations = append(out.Declarations, d)
	}
	sort.Slice(out.Declarations, func(i, j int) bool {
		a, b := out.Declarations[i], out.Declarations[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Span.Start != b.Span.Start {
			return a.Span.Start < b.Span.Start
		}
		if a.Span.End != b.Span.End {
			return a.Span.End < b.Span.End
		}
		return a.Kind < b.Kind
	})
	for g := range gaps {
		out.IncludeGaps = append(out.IncludeGaps, g)
	}
	sort.Slice(out.IncludeGaps, func(i, j int) bool {
		a, b := out.IncludeGaps[i], out.IncludeGaps[j]
		if a.From != b.From {
			return a.From < b.From
		}
		if a.Operand != b.Operand {
			return a.Operand < b.Operand
		}
		return a.Status < b.Status
	})
	return out, nil
}

func validPath(p string) bool {
	return len(p) <= 240 && fs.ValidPath(p) && !strings.ContainsAny(p, "\\:\x00\r\n")
}

// A proven inactive #endinput does not make later source conditional. Common
// include guards are one such case when the caller provides symbol evidence.
func firstBarrier(a *pawn.Analysis, f pawn.File) int {
	barrier := len(f.Source.Text)
	var visit func(*pawn.Node)
	visit = func(n *pawn.Node) {
		if n == nil || n.Location.Start >= barrier {
			return
		}
		if n.Guard > 0 && a.Guards[n.Guard-1].Activity == pawn.ActivityInactive {
			return
		}
		switch n.Kind {
		case pawn.NodeDirective:
			offset := n.Location.Start
			index := sort.Search(len(f.Directives), func(i int) bool { return f.Directives[i].Start >= offset })
			if index < len(f.Directives) && f.Directives[index].Start == offset {
				switch f.Directives[index].Name {
				case "endinput", "endscript", "error":
					barrier = offset
				}
			}
		case pawn.NodeFile, pawn.NodeConditional, pawn.NodeBranch:
			for _, child := range n.Children {
				visit(child)
			}
		}
	}
	visit(f.AST)
	return barrier
}

func collect(a *pawn.Analysis, f pawn.File, n *pawn.Node, barrier int, out map[key]Declaration) {
	if n == nil {
		return
	}
	if n.Kind == pawn.NodeFunction && n.Scope > 0 && a.Scopes[n.Scope-1].Kind == pawn.FileScope {
		location := n.Location
		signature, ok := a.SourceText(location)
		if !ok || !clean(f, location.Span) {
			return
		}
		activity := Observed
		if location.Start > barrier {
			activity = Conditional
		}
		for g := n.Guard; g != 0; g = a.Guards[g-1].Parent {
			switch a.Guards[g-1].Activity {
			case pawn.ActivityInactive:
				return
			case pawn.ActivityUnknown:
				activity = Conditional
			}
		}
		for _, id := range n.Symbols {
			s, ok := a.Declaration(id)
			if !ok || s.Kind != pawn.Native && s.Kind != pawn.Forward {
				continue
			}
			line := sort.SearchInts(f.LineStarts, location.Start+1)
			d := Declaration{Name: s.Name, Kind: s.Kind, Path: f.Source.Name, Span: location.Span, Line: line, Signature: signature, Availability: activity, Deprecated: deprecated(f, location.Start)}
			k := key{d.Path, d.Span.Start, d.Span.End, d.Kind}
			// A proven route overrides another route through an unknown guard.
			if prev, ok := out[k]; !ok || prev.Availability == Conditional && d.Availability == Observed {
				out[k] = d
			}
		}
		return
	}
	// Only walk a file and preprocessor branches; recovered nested declarations
	// are not part of its public API.
	if n.Kind == pawn.NodeFile || n.Kind == pawn.NodeConditional || n.Kind == pawn.NodeBranch {
		for _, child := range n.Children {
			collect(a, f, child, barrier, out)
		}
	}
}

func clean(f pawn.File, s pawn.Span) bool {
	for _, d := range f.Diagnostics {
		// A recovered zero-width missing token can sit exactly at the end.
		if d.Start >= s.Start && d.Start < s.End || d.Start == s.End && d.Start == d.End {
			return false
		}
	}
	for _, tok := range f.Tokens[sort.Search(len(f.Tokens), func(i int) bool { return f.Tokens[i].End > s.Start }):] {
		if tok.Start >= s.End {
			break
		}
		if (tok.Flags&pawn.TokenMalformed != 0) ||
			(tok.Flags&pawn.TokenUncertain != 0 && (tok.Kind == pawn.TokenString || tok.Kind == pawn.TokenCharacter) &&
				strings.ContainsAny(f.Source.Text[tok.Start:tok.End], "^\\")) {
			return false
		}
	}
	return true
}
