package compiletui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/wopox1337/go-amxx-compiler/internal/batch"
)

func TestSelectionOptionsBuildAndCancel(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.sma", "b.sma"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("public fn() {}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m := newModel(t.Context(), "compile", dir, nil)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 12})
	if !strings.Contains(m.View().Content, "2 of 2 selected") {
		t.Fatal(m.View().Content)
	}
	m.sourcesKey("space")
	m.sourcesKey("o")
	m.form.mode = int(batch.Assembly)
	m.form.text[outputField].SetValue("build")
	m.settingsKey(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if m.screen != sourcesScreen || m.selectedCount() != 1 || m.options.Mode != batch.Assembly {
		t.Fatal("options and selection were not retained")
	}
	if cmd := m.sourcesKey("f5"); cmd == nil || m.screen != buildScreen || len(m.jobs) != 1 {
		t.Fatal("no job scheduled")
	}
	job := m.jobs[0]
	if filepath.Base(job.Source) != "b.sma" || job.Target != filepath.Join(dir, "build", "b.asm") {
		t.Fatalf("unexpected job: %+v", job)
	}
	m.buildKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.canceled || m.buildCtx.Err() == nil {
		t.Fatal("escape did not cancel the active build")
	}
	m.finish(finished{job, batch.ProcessResult{Err: m.buildCtx.Err()}})
	if m.cancel != nil || !strings.Contains(m.View().Content, "Canceled") {
		t.Fatal(m.View().Content)
	}
}
