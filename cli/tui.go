package main

import (
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// keyMap is the set of keys the dashboard answers, with their help text.
type keyMap struct {
	Generate key.Binding
	Sync     key.Binding
	Hosts    key.Binding
	Quit     key.Binding
}

// ShortHelp and FullHelp are what the help component displays.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Generate, k.Sync, k.Hosts, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

func newKeyMap() keyMap {
	return keyMap{
		Generate: key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "generate")),
		Sync:     key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "sync")),
		Hosts:    key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "hosts")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c", "esc"), key.WithHelp("q", "quit")),
	}
}

// model is the dashboard state: the status read from the machine, the last message, and the help bar.
type model struct {
	status   Status
	message  string
	keys     keyMap
	help     help.Model
	width    int
	quitting bool
}

func newModel(s Status) model {
	h := help.New()
	return model{status: s, keys: newKeyMap(), help: h}
}

// Init has nothing to start.
func (m model) Init() tea.Cmd { return nil }

// Update answers keys. The messages are the same ones handleKey gives, so the terminal and the tests agree.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.help.Width = msg.Width
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.Generate):
			m.message, _ = handleKey("g")
		case key.Matches(msg, m.keys.Sync):
			m.message, _ = handleKey("s")
		case key.Matches(msg, m.keys.Hosts):
			m.message, _ = handleKey("h")
		default:
			m.message, _ = handleKey(msg.String())
		}
	}
	return m, nil
}

// View draws the status, the last message, and the key bar.
func (m model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	renderStyled(&b, m.status, palette{on: true})
	if m.message != "" {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Render(m.message) + "\n")
	}
	rule := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(rule)
	b.WriteString("\n" + rule + "\n")
	b.WriteString(m.help.View(m.keys))
	return b.String()
}

// runTUI runs the dashboard as a Bubble Tea program on a terminal.
func runTUI(in io.Reader, out io.Writer, s Status) error {
	p := tea.NewProgram(newModel(s), tea.WithInput(in), tea.WithOutput(out))
	_, err := p.Run()
	return err
}
