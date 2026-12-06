package compiletui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/wopox1337/go-amxx-compiler/internal/identity"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("44"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

func (m *model) View() tea.View {
	var lines []string
	switch m.screen {
	case settingsScreen:
		lines = m.settingsView()
	case buildScreen:
		lines = m.buildView()
	default:
		lines = m.sourcesView()
	}
	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.width, "…")
	}
	view := tea.NewView(strings.Join(lines, "\n"))
	view.AltScreen = true
	return view
}

func (m *model) sourcesView() []string {
	folder := clean(m.options.Directory)
	lines := []string{
		titleStyle.Render(identity.Name + "  /  Sources"),
		folder,
		fmt.Sprintf("%d of %d selected  ·  %s", m.selectedCount(), len(m.files), modes[m.options.Mode]),
		"",
	}
	if len(m.files) == 0 {
		lines = append(lines, "No Pawn sources found. Press o to choose a folder.")
	}
	for i := m.first; i < min(len(m.files), m.first+m.bodyHeight()); i++ {
		file := m.files[i]
		name, err := filepath.Rel(m.options.Directory, file.path)
		if err != nil {
			name = file.path
		}
		name = strings.ReplaceAll(clean(name), "\n", " ")
		check := "[ ]"
		if file.selected {
			check = "[x]"
		}
		row := check + " " + name
		if i == m.cursor {
			lines = append(lines, selectedStyle.Render("› "+row))
		} else {
			lines = append(lines, "  "+row)
		}
	}
	lines = append(lines, "", errorStyle.Render(clean(m.message)))
	if m.width < 76 {
		return append(lines, "↑↓ Move   Space Select   A All", "O Options   F5 Build   R Refresh   Q Quit")
	}
	return append(lines, "↑↓ Navigate   Space Select   A All   O Options   F5 Build   R Refresh   Q Quit")
}

func (m *model) settingsView() []string {
	lines := []string{titleStyle.Render(identity.Name + "  /  Compiler options"), identity.Copyright + "  ·  Go port"}
	names := [...]string{
		"Source directory", "Output directory", "Include directories (; separated)", "Prefix file",
		"Output format", "Debug and optimization", "Compact encoding", "Warnings as errors", "Extra arguments (one per line)",
	}
	var fields [fieldCount][]string
	for i, name := range names {
		marker := "  "
		if i == m.form.at {
			marker = selectedStyle.Render("› ")
			name = selectedStyle.Render(name)
		}
		switch {
		case i < len(m.form.text):
			fields[i] = []string{marker + name, "    " + m.form.text[i].View()}
		case i == extraField:
			fields[i] = []string{marker + name}
			fields[i] = append(fields[i], strings.Split(m.form.extra.View(), "\n")...)
		default:
			value, choices := m.form.choice(i)
			fields[i] = []string{marker + name + "  ‹ " + choices[*value] + " ›"}
		}
	}
	help := []string{"Tab Next   Shift+Tab Previous   ←→ Change   Ctrl+S Apply   Esc Back"}
	if m.width < 76 {
		help = []string{"Tab / Shift+Tab Navigate   ←→ Change", "Ctrl+S Apply   Esc Back"}
	}
	body := max(4, m.height-len(lines)-len(help)-2)
	from, used := m.form.at, len(fields[m.form.at])
	for from > 0 && used+len(fields[from-1]) <= body {
		from--
		used += len(fields[from])
	}
	for i := from; i < len(fields) && len(lines)+len(fields[i]) <= body+2; i++ {
		lines = append(lines, fields[i]...)
	}
	lines = append(lines, "", errorStyle.Render(clean(m.message)))
	return append(lines, help...)
}

func (m *model) buildView() []string {
	state := fmt.Sprintf("%d / %d finished  ·  %d failed", m.completed, len(m.jobs), m.failed)
	action := "↑↓ Scroll   Esc Back   F5 Rebuild   Q Quit"
	switch {
	case m.cancel != nil && m.canceled:
		state = "Stopping current build…  ·  " + state
		action = "↑↓ Scroll"
	case m.cancel != nil:
		state = "Building " + clean(filepath.Base(m.jobs[m.completed].Source)) + "  ·  " + state
		action = "↑↓ Scroll   Esc / Ctrl+C Cancel"
	case m.canceled:
		state = "Canceled  ·  " + state
	}
	lines := []string{titleStyle.Render(identity.Name + "  /  Build log"), state, ""}
	lines = append(lines, strings.Split(m.viewer.View(), "\n")...)
	return append(lines, "", errorStyle.Render(clean(m.message)), action)
}
