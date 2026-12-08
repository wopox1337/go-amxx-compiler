package pawnlint

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

// SafeEdit removes one redundant tag prefix from the exact analyzed source.
// Offsets are zero-based, end-exclusive UTF-8 bytes.
type SafeEdit struct {
	Start int
	End   int
}

// PlanSafeEdits is read-only. It honors the engine's configured severity,
// path overrides and suppressions. The fixer only handles repeated casts on
// one line to a resolved, named tag in a standalone .sma. It assumes the
// caller has not injected a prefix or external preprocessor symbols.
func (e *Engine) PlanSafeEdits(file File) ([]SafeEdit, error) {
	findings, err := e.Analyze(file)
	if err != nil {
		return nil, err
	}
	return planSafeEdits(file, findings)
}

func planSafeEdits(file File, findings []Finding) ([]SafeEdit, error) {
	if file.StockIncludes != nil || !strings.HasSuffix(strings.ToLower(file.Path), ".sma") {
		return nil, nil
	}
	var candidates []SafeEdit
	for _, finding := range findings {
		if finding.Path == file.Path && finding.Rule == RepeatedTagCast {
			candidates = append(candidates, SafeEdit{finding.Start.Offset, finding.End.Offset})
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	tree := syntax.Parse(file.Path, file.Source, file.Options)
	if len(tree.Diagnostics) != 0 || len(tree.Lexed.Diagnostics) != 0 {
		return nil, nil
	}
	for _, directive := range tree.Lexed.Directives {
		if directive.Name != "pragma" {
			return nil, nil
		}
		modes := strings.Fields(string(tree.Lexed.Bytes(directive.Span)))
		if len(modes) != 3 || modes[0] != "#pragma" || modes[1] != "semicolon" || modes[2] != "1" {
			return nil, nil
		}
	}

	var edits []SafeEdit
	for _, edit := range candidates {
		start, end := edit.Start, edit.End
		if start < 0 || end <= start || end > len(file.Source) {
			return nil, fmt.Errorf("invalid safe edit %d:%d", start, end)
		}
		prefix := file.Source[start:end]
		// The production rule proves tag identity and nested unary shape.
		// Require identical prefix bytes, allowing only spaces and tabs
		// between the two casts. The deletion never includes that whitespace.
		if end-start < 2 || !asciiTagName(prefix[:len(prefix)-1]) || prefix[len(prefix)-1] != ':' {
			continue
		}
		left := bytes.TrimRight(file.Source[:start], " \t")
		before := len(left) - len(prefix)
		if before < 0 || !bytes.Equal(left[before:], prefix) {
			continue
		}
		edits = append(edits, edit)
	}
	slices.SortFunc(edits, func(a, b SafeEdit) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.End, b.End))
	})
	edits = slices.Compact(edits)
	if _, err := safeEditSize(len(file.Source), edits); err != nil {
		return nil, err
	}
	return edits, nil
}

func asciiTagName(name []byte) bool {
	for i, b := range name {
		if b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || i > 0 && (b >= '0' && b <= '9' || b == '_') {
			continue
		}
		return false
	}
	return len(name) > 0
}

// ApplySafeEdits returns a new buffer without modifying source. Apply only
// to the same snapshot used for planning. Reject unsorted, overlapping, and
// invalid ranges rather than guessing how to resolve conflicts.
func ApplySafeEdits(source []byte, edits []SafeEdit) ([]byte, error) {
	removed, err := safeEditSize(len(source), edits)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(source)-removed)
	last := 0
	for _, edit := range edits {
		out = append(out, source[last:edit.Start]...)
		last = edit.End
	}
	return append(out, source[last:]...), nil
}

func safeEditSize(size int, edits []SafeEdit) (int, error) {
	removed, last := 0, 0
	for _, edit := range edits {
		if edit.Start < last || edit.End <= edit.Start || edit.End > size {
			return 0, fmt.Errorf("invalid or overlapping safe edit %d:%d", edit.Start, edit.End)
		}
		last = edit.End
		removed += edit.End - edit.Start
	}
	return removed, nil
}
