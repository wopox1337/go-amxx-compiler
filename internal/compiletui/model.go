// Package compiletui contains the interactive frontend to the batch compiler.
package compiletui

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/wopox1337/go-amxx-compiler/internal/batch"
)

type screen uint8

const (
	sourcesScreen screen = iota
	settingsScreen
	buildScreen
)

type source struct {
	path     string
	selected bool
}

type finished struct {
	job    batch.Job
	result batch.ProcessResult
}

type model struct {
	ctx        context.Context
	executable string
	options    batch.Options
	explicit   []string
	files      []source
	cursor     int
	first      int
	form       settings
	screen     screen
	width      int
	height     int
	message    string

	viewer            viewport.Model
	log               strings.Builder
	jobs              []batch.Job
	buildCtx          context.Context
	cancel            context.CancelFunc
	completed, failed int
	canceled          bool
}

func Run(ctx context.Context, executable, directory string, files []string, input io.Reader, output io.Writer) error {
	m := newModel(ctx, executable, directory, files)
	defer func() {
		if m.cancel != nil {
			m.cancel()
		}
	}()
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(input), tea.WithOutput(output)).Run()
	return err
}

func newModel(ctx context.Context, executable, directory string, files []string) *model {
	m := &model{
		ctx: ctx, executable: executable, options: batch.Options{Directory: directory},
		explicit: append([]string(nil), files...), width: 80, height: 24,
		viewer: viewport.New(),
	}
	m.viewer.SoftWrap = true
	m.resize(80, 24)
	m.reload(false)
	return m
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(event.Width, event.Height)
		return m, nil
	case finished:
		return m, m.finish(event)
	case tea.KeyPressMsg:
		key := event.Keystroke()
		if key == "ctrl+c" {
			if m.cancel != nil {
				m.cancelBuild()
				return m, nil
			}
			return m, tea.Quit
		}
		switch m.screen {
		case sourcesScreen:
			return m, m.sourcesKey(key)
		case settingsScreen:
			return m, m.settingsKey(event)
		case buildScreen:
			return m, m.buildKey(event)
		}
	}
	if m.screen == settingsScreen {
		return m, m.form.update(msg)
	}
	return m, nil
}

func (m *model) sourcesKey(key string) tea.Cmd {
	m.message = ""
	switch strings.ToLower(key) {
	case "q", "esc":
		return tea.Quit
	case "o":
		m.screen = settingsScreen
		m.form = newSettings(m.options, m.width)
		return m.form.focus(0)
	case "r":
		m.reload(true)
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup":
		m.move(-m.bodyHeight())
	case "pgdown":
		m.move(m.bodyHeight())
	case "home":
		m.move(-len(m.files))
	case "end":
		m.move(len(m.files))
	case "space":
		if len(m.files) > 0 {
			m.files[m.cursor].selected = !m.files[m.cursor].selected
		}
	case "a":
		on := m.selectedCount() < len(m.files)
		for i := range m.files {
			m.files[i].selected = on
		}
	case "enter", "f5":
		return m.start()
	}
	return nil
}

func (m *model) settingsKey(event tea.KeyPressMsg) tea.Cmd {
	switch event.Keystroke() {
	case "esc":
		m.screen, m.message = sourcesScreen, ""
	case "tab":
		return m.form.move(1)
	case "shift+tab":
		return m.form.move(-1)
	case "ctrl+s":
		next, err := m.form.options(m.options.Directory)
		if err != nil {
			m.message = err.Error()
			return nil
		}
		sameDirectory := next.Directory == m.options.Directory
		if !sameDirectory {
			m.explicit = nil
		}
		m.options = next
		m.screen, m.message = sourcesScreen, ""
		m.reload(sameDirectory)
	default:
		return m.form.update(event)
	}
	return nil
}

func (m *model) buildKey(event tea.KeyPressMsg) tea.Cmd {
	switch event.Keystroke() {
	case "esc":
		if m.cancel != nil {
			m.cancelBuild()
			return nil
		}
		m.screen, m.message = sourcesScreen, ""
	case "q":
		if m.cancel == nil {
			return tea.Quit
		}
	case "f5":
		if m.cancel == nil {
			return m.start()
		}
	default:
		var cmd tea.Cmd
		m.viewer, cmd = m.viewer.Update(event)
		return cmd
	}
	return nil
}

func (m *model) reload(keepSelection bool) {
	previous := make(map[string]bool)
	if keepSelection {
		for _, file := range m.files {
			previous[file.path] = file.selected
		}
	}
	names, err := batch.Discover(m.options.Directory, false, true)
	if err != nil {
		m.message = err.Error()
		return
	}
	requested := make(map[string]bool)
	for _, name := range m.explicit {
		if !filepath.IsAbs(name) {
			name = filepath.Join(m.options.Directory, name)
		}
		name = filepath.Clean(name)
		if !batch.IsFile(name) {
			m.message = "Source file not found: " + name
			continue
		}
		if !requested[name] {
			requested[name] = true
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	m.files = make([]source, 0, len(names))
	for _, name := range names {
		selected := len(m.explicit) == 0 || requested[name]
		if value, ok := previous[name]; ok {
			selected = value
		}
		m.files = append(m.files, source{path: name, selected: selected})
	}
	m.move(0)
}

func (m *model) selectedCount() int {
	count := 0
	for _, file := range m.files {
		if file.selected {
			count++
		}
	}
	return count
}

func (m *model) move(delta int) {
	m.cursor = max(0, min(len(m.files)-1, m.cursor+delta))
	m.first = max(0, min(m.first, m.cursor))
	if m.cursor >= m.first+m.bodyHeight() {
		m.first = m.cursor - m.bodyHeight() + 1
	}
	m.first = min(m.first, max(0, len(m.files)-m.bodyHeight()))
}

func (m *model) resize(width, height int) {
	m.width, m.height = max(1, width), max(1, height)
	if m.screen == settingsScreen {
		m.form.resize(m.width)
	}
	m.viewer.SetWidth(max(1, m.width-2))
	m.viewer.SetHeight(m.bodyHeight())
	m.move(0)
}

func (m *model) bodyHeight() int {
	reserved := 7
	if m.width < 76 {
		reserved++
	}
	return max(1, m.height-reserved)
}

func (m *model) start() tea.Cmd {
	var sources []string
	for _, file := range m.files {
		if file.selected {
			sources = append(sources, file.path)
		}
	}
	jobs, err := m.options.Plan(sources)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	m.jobs = jobs
	m.completed, m.failed, m.canceled = 0, 0, false
	m.log.Reset()
	m.viewer.SetContent("")
	m.screen, m.message = buildScreen, ""
	m.buildCtx, m.cancel = context.WithCancel(m.ctx)
	return m.next()
}

func (m *model) next() tea.Cmd {
	job := m.jobs[m.completed]
	ctx, executable := m.buildCtx, m.executable
	return func() tea.Msg { return finished{job, job.Build(ctx, executable)} }
}

func (m *model) cancelBuild() {
	m.canceled = true
	m.cancel()
}

func (m *model) finish(event finished) tea.Cmd {
	result := event.result
	_, _ = fmt.Fprintf(&m.log, "\n%s  (%s)\n", clean(event.job.Source), result.Duration.Round(time.Millisecond))
	for _, text := range []string{result.Stdout, result.Stderr} {
		if text = strings.TrimSuffix(clean(text), "\n"); text != "" {
			m.log.WriteString(text + "\n")
		}
	}
	switch {
	case result.Err != nil:
		m.failed++
		m.log.WriteString(clean(result.Err.Error()) + "\n")
	case result.ExitCode != 0:
		m.failed++
		_, _ = fmt.Fprintf(&m.log, "Compiler exit code %d\n", result.ExitCode)
	default:
		m.log.WriteString("Saved " + clean(event.job.Target) + "\n")
	}
	m.viewer.SetContent(m.log.String())
	m.viewer.GotoBottom()
	m.completed++
	if m.canceled || m.completed == len(m.jobs) {
		m.cancel()
		m.cancel = nil
		return nil
	}
	return m.next()
}

func clean(s string) string {
	s = ansi.Strip(strings.ReplaceAll(s, "\r\n", "\n"))
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
