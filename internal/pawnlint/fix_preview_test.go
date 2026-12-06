package pawnlint

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestSafeEditPreviewRoundTrip(t *testing.T) {
	e := configured(t, `{"rules":{"tags.repeated-cast":"warning"}}`)
	file := File{Path: "script.sma", Source: []byte(fixBefore)}
	initial := bytes.Clone(file.Source)
	preview, err := e.PreviewSafeEdits(file)
	if err != nil || len(preview.Edits) != 3 || len(preview.SourceSHA256) != 64 {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	for i, edit := range preview.Edits {
		if edit.Removed != "Badge:" || string(initial[edit.Start:edit.End]) != edit.Removed ||
			(i > 0 && preview.Edits[i-1].End > edit.Start) {
			t.Fatalf("bad preview edit: %+v", edit)
		}
	}
	payload, err := json.Marshal(preview)
	if err != nil {
		t.Fatal(err)
	}
	var transported SafeEditPreview
	if err := json.Unmarshal(payload, &transported); err != nil {
		t.Fatal(err)
	}
	got, err := transported.ApplyTo(file)
	want := []byte(strings.NewReplacer("Badge:Badge:Badge:", "Badge:", "Badge:Badge:", "Badge:").Replace(fixBefore))
	if err != nil || !bytes.Equal(got, want) || !bytes.Equal(file.Source, initial) {
		t.Fatalf("got %q want %q; error %v", got, want, err)
	}
	file.Source = got
	again, err := e.PreviewSafeEdits(file)
	if err != nil || len(again.Edits) != 0 || again.Edits == nil {
		t.Fatalf("second preview = %+v, %v", again, err)
	}
}

func TestSafeEditPreviewRejectsStaleAndMalformed(t *testing.T) {
	e := configured(t, `{"rules":{"tags.repeated-cast":"warning"}}`)
	file := File{Path: "script.sma", Source: []byte(fixBefore)}
	preview, err := e.PreviewSafeEdits(file)
	if err != nil || len(preview.Edits) < 2 {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	for _, tc := range []struct {
		name   string
		want   error
		mutate func(*SafeEditPreview, *File)
	}{
		{"renamed file", ErrStaleSafeEditPreview, func(_ *SafeEditPreview, f *File) { f.Path = "other.sma" }},
		{"same-length unrelated edit", ErrStaleSafeEditPreview, func(_ *SafeEditPreview, f *File) { f.Source[1] = 'P' }},
		{"changed removed content", ErrInvalidSafeEditPreview, func(p *SafeEditPreview, _ *File) { p.Edits[0].Removed = "Other:" }},
		{"overlap", ErrInvalidSafeEditPreview, func(p *SafeEditPreview, _ *File) { p.Edits[1] = p.Edits[0] }},
		{"out of bounds", ErrInvalidSafeEditPreview, func(p *SafeEditPreview, f *File) { p.Edits[len(p.Edits)-1].End = len(f.Source) + 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, f := preview, file
			p.Edits = append([]SafePreviewEdit(nil), p.Edits...)
			f.Source = bytes.Clone(f.Source)
			tc.mutate(&p, &f)
			if buf, err := p.ApplyTo(f); !errors.Is(err, tc.want) || buf != nil {
				t.Fatalf("applied bad preview: got %q; err %v", buf, err)
			}
		})
	}
}

func TestSafeEditPreviewNoOpReturnsSeparateBuffer(t *testing.T) {
	e := configured(t, `{"rules":{"tags.repeated-cast":"off"}}`)
	for _, source := range [][]byte{nil, []byte(fixBefore)} {
		file := File{Path: "script.sma", Source: source}
		p, err := e.PreviewSafeEdits(file)
		if err != nil || len(p.Edits) != 0 || p.Edits == nil {
			t.Fatalf("no-op preview = %+v, %v", p, err)
		}
		for _, edits := range [][]SafePreviewEdit{p.Edits, nil} {
			p.Edits = edits
			out, err := p.ApplyTo(file)
			if err != nil || out == nil || !bytes.Equal(out, source) {
				t.Fatalf("no-op apply = %q, %v", out, err)
			}
			if len(out) > 0 {
				out[0] = '!'
				if source[0] == '!' {
					t.Fatal("no-op output aliases the source")
				}
			}
		}
	}
}
