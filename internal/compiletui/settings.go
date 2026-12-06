package compiletui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/wopox1337/go-amxx-compiler/internal/batch"
)

const (
	sourceDirField = iota
	outputField
	includesField
	prefixField
	modeField
	debugField
	compactField
	warningsField
	extraField
	fieldCount
)

type settings struct {
	text                           [4]textinput.Model
	extra                          textarea.Model
	mode, debug, compact, warnings int
	at                             int
}

var modes = []string{"Plugin (.amxx)", "Assembly (.asm)", "Preprocessed (.lst)"}
var debugs = []string{"Compiler default", "0 · No checks or symbols", "1 · Runtime checks", "2 · Checks and symbols", "3 · Debug, no optimization"}
var compacts = []string{"Compiler default", "On", "Off"}
var warnings = []string{"Off", "On"}

func newSettings(o batch.Options, width int) settings {
	var f settings
	for i, value := range []string{o.Directory, o.Output, strings.Join(o.Includes, "; "), o.Prefix} {
		f.text[i] = textinput.New()
		f.text[i].Prompt = ""
		f.text[i].SetValue(value)
		f.text[i].CursorEnd()
	}
	f.text[outputField].Placeholder = "compiled"
	f.text[includesField].Placeholder = "include; vendor/include"
	f.text[prefixField].Placeholder = "Compiler default"
	f.extra = textarea.New()
	f.extra.Prompt = ""
	f.extra.ShowLineNumbers = false
	f.extra.Placeholder = "-sui+"
	f.extra.SetValue(strings.Join(o.Extra, "\n"))
	f.mode = int(o.Mode)
	switch o.Debug {
	case "0", "1", "2", "3":
		f.debug = int(o.Debug[0]-'0') + 1
	}
	switch o.Compact {
	case "+":
		f.compact = 1
	case "-":
		f.compact = 2
	}
	if o.WarningsAsErrors {
		f.warnings = 1
	}
	f.resize(width)
	return f
}

func (f *settings) resize(width int) {
	for i := range f.text {
		f.text[i].SetWidth(max(1, width-6))
	}
	f.extra.SetWidth(max(1, width-6))
	f.extra.SetHeight(3)
}

func (f *settings) focus(next int) tea.Cmd {
	if f.at < len(f.text) {
		f.text[f.at].Blur()
	} else if f.at == extraField {
		f.extra.Blur()
	}
	f.at = next
	switch {
	case f.at < len(f.text):
		return f.text[f.at].Focus()
	case f.at == extraField:
		return f.extra.Focus()
	}
	return nil
}

func (f *settings) move(delta int) tea.Cmd {
	return f.focus((f.at + delta + fieldCount) % fieldCount)
}

func (f *settings) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch {
	case f.at < len(f.text):
		f.text[f.at], cmd = f.text[f.at].Update(msg)
	case f.at == extraField:
		f.extra, cmd = f.extra.Update(msg)
	default:
		key, ok := msg.(tea.KeyPressMsg)
		if !ok {
			return nil
		}
		at, choices := f.choice(f.at)
		switch key.Keystroke() {
		case "left":
			*at = (*at + len(choices) - 1) % len(choices)
		case "right", "space", "enter":
			*at = (*at + 1) % len(choices)
		}
	}
	return cmd
}

func (f *settings) choice(index int) (*int, []string) {
	switch index {
	case modeField:
		return &f.mode, modes
	case debugField:
		return &f.debug, debugs
	case compactField:
		return &f.compact, compacts
	default:
		return &f.warnings, warnings
	}
}

func (f *settings) options(current string) (batch.Options, error) {
	dir := strings.TrimSpace(f.text[sourceDirField].Value())
	if dir == "" {
		return batch.Options{}, fmt.Errorf("enter a source directory")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(current, dir)
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return batch.Options{}, fmt.Errorf("source directory not found: %s", dir)
	}
	return batch.Options{
		Directory:        filepath.Clean(dir),
		Output:           strings.TrimSpace(f.text[outputField].Value()),
		Includes:         values(f.text[includesField].Value(), ";"),
		Prefix:           strings.TrimSpace(f.text[prefixField].Value()),
		Extra:            values(f.extra.Value(), "\n"),
		Debug:            [...]string{"", "0", "1", "2", "3"}[f.debug],
		Compact:          [...]string{"", "+", "-"}[f.compact],
		Mode:             batch.Mode(f.mode),
		WarningsAsErrors: f.warnings == 1,
	}, nil
}

func values(value, separator string) []string {
	var result []string
	for item := range strings.SplitSeq(value, separator) {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}
