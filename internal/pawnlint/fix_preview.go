package pawnlint

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// ErrStaleSafeEditPreview means the supplied path or exact source bytes
// differ from the snapshot that produced the preview.
var ErrStaleSafeEditPreview = errors.New("safe edit preview does not match the current path or source; generate a new preview")

// ErrInvalidSafeEditPreview means a matching snapshot has an invalid edit
// range or different removed bytes than those recorded in the preview.
var ErrInvalidSafeEditPreview = errors.New("invalid safe edit preview")

// SafeEditPreview is a transportable preview for the exact path and source
// snapshot analyzed. The ranges are zero-based, end-exclusive UTF-8 bytes.
type SafeEditPreview struct {
	Path string `json:"path"`
	// SourceSHA256 fingerprints only the source bytes. Path is checked
	// independently. This is a staleness check, not an authenticity signature.
	SourceSHA256 string            `json:"sourceSha256"`
	Edits        []SafePreviewEdit `json:"edits"`
}

// SafePreviewEdit represents one safe deletion and the bytes it would remove.
type SafePreviewEdit struct {
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Removed string `json:"removed"`
}

// PreviewSafeEdits runs the existing conservative planner. It does not write
// files or retain the source. It returns an empty edits array for a clean file.
func (e *Engine) PreviewSafeEdits(file File) (SafeEditPreview, error) {
	edits, err := e.PlanSafeEdits(file)
	if err != nil {
		return SafeEditPreview{}, err
	}
	preview := SafeEditPreview{
		Path:         file.Path,
		SourceSHA256: sourceFingerprint(file.Source),
		Edits:        make([]SafePreviewEdit, 0, len(edits)),
	}
	for _, edit := range edits {
		preview.Edits = append(preview.Edits, SafePreviewEdit{
			Start: edit.Start, End: edit.End, Removed: string(file.Source[edit.Start:edit.End]),
		})
	}
	return preview, nil
}

// ApplyTo returns a new buffer without changing file.Source. Use only a
// trusted planner result. The content hash prevents applying a stale preview,
// including edits to bytes outside the selected ranges. Re-plan after a source,
// path, or lint configuration change. A matching preview with no edits (nil
// or empty) returns a separate copy of the input, including a non-nil empty
// buffer for empty source. On error the returned buffer is nil.
func (p SafeEditPreview) ApplyTo(file File) ([]byte, error) {
	if file.Path != p.Path || sourceFingerprint(file.Source) != p.SourceSHA256 {
		return nil, ErrStaleSafeEditPreview
	}
	edits := make([]SafeEdit, 0, len(p.Edits))
	for _, edit := range p.Edits {
		edits = append(edits, SafeEdit{Start: edit.Start, End: edit.End})
	}
	if _, err := safeEditSize(len(file.Source), edits); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSafeEditPreview, err)
	}
	for _, edit := range p.Edits {
		if string(file.Source[edit.Start:edit.End]) != edit.Removed {
			return nil, fmt.Errorf("%w: unexpected bytes at %d:%d", ErrInvalidSafeEditPreview, edit.Start, edit.End)
		}
	}
	return ApplySafeEdits(file.Source, edits)
}

func sourceFingerprint(source []byte) string {
	sum := sha256.Sum256(source)
	return hex.EncodeToString(sum[:])
}
