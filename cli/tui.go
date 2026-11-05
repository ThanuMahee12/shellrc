package main

import (
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// screen is which view the user is on. Every key goes to the current screen only.
type screen int

const (
	screenDashboard screen = iota
	screenMenu
)

// menuItem is one action in the menu. key is the shortcut that handleKey understands.
type menuItem struct {
	title string
	desc  string
	key   string
}

var menuItems = []menuItem{
	{"Generate config", "write the ssh config files", "g"},
	{"Sync", "read the registered source", "s"},
	{"Hosts", "browse the host list", "h"},
	{"Quit", "leave shellrc", "q"},
}

// keyMap holds every binding. Which ones show in the help bar depends on the screen.
type keyMap struct {
	Menu     key.Binding
	Generate key.Binding
	Sync     key.Binding
	Hosts    key.Binding
	Up       key.Binding
	Down     key.Binding
	Select   key.Binding
	Back     key.Binding
	Quit     key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Menu:     key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "menu")),
		Generate: key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "generate")),
		Sync:     key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "sync")),
		Hosts:    key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "hosts")),
		Up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Select:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		Back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// barKeys is a list of bindings the help component can display.
type barKeys []key.Binding

func (b barKeys) ShortHelp() []key.Binding  { return b }
func (b barKeys) FullHelp() [][]key.Binding { return [][]key.Binding{b} }

// model is the dashboard state.
type model struct {
	screen   screen
	status   Status
	cursor   int
	message  string
	keys     keyMap
	help     help.Model
	width    int
	quitting bool
}

func newModel(s Status) model {
	return model{status: s, keys: newKeyMap(), help: help.New()}
}

// Init has nothing to start.
func (m model) Init() tea.Cmd { return nil }

// Update sends each key to the current screen.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.help.Width = msg.Width
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		if m.screen == screenMenu {
			return m.updateMenu(msg)
		}
		return m.updateDashboard(msg)
	}
	return m, nil
}

func (m model) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Menu), key.Matches(msg, m.keys.Select):
		m.screen = screenMenu
		m.message = ""
	case key.Matches(msg, m.keys.Quit), key.Matches(msg, m.keys.Back):
		m.quitting = true
		return m, tea.Quit
	case key.Matches(msg, m.keys.Generate):
		m.message, _ = handleKey("g")
	case key.Matches(msg, m.keys.Sync):
		m.message, _ = handleKey("s")
	case key.Matches(msg, m.keys.Hosts):
		m.message, _ = handleKey("h")
	}
	return m, nil
}

func (m model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Back):
		m.screen = screenDashboard
		m.message = ""
	case key.Matches(msg, m.keys.Quit):
		m.quitting = true
		return m, tea.Quit
	case key.Matches(msg, m.keys.Up):
		if m.cursor > 0 {
			m.cursor--
		}
	case key.Matches(msg, m.keys.Down):
		if m.cursor < len(menuItems)-1 {
			m.cursor++
		}
	case key.Matches(msg, m.keys.Select):
		item := menuItems[m.cursor]
		if item.key == "q" {
			m.quitting = true
			return m, tea.Quit
		}
		m.message, _ = handleKey(item.key)
	}
	return m, nil
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	messageStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
)

// headerBox is the opening box: the name and version inside a rounded border, with the platform below.
func headerBox(s Status) string {
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("6")).Padding(0, 2)
	title := titleStyle.Render("◆ shellrc") + " " + dimStyle.Render(versionLabel(s.Version))
	return box.Render(title) + "\n" + dimStyle.Render(s.OS+" · "+s.Arch) + "\n"
}

// View draws the current screen, the last message, and the key bar for that screen.
func (m model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	var bar barKeys
	if m.screen == screenMenu {
		b.WriteString(headerBox(m.status) + "\n")
		b.WriteString(dimStyle.Render("menu") + "\n\n")
		for i, item := range menuItems {
			cursor, name := "  ", item.title
			if i == m.cursor {
				cursor, name = selectedStyle.Render("❯ "), selectedStyle.Render(item.title)
			}
			b.WriteString(cursor + name + "  " + dimStyle.Render(item.desc) + "\n")
		}
		bar = barKeys{m.keys.Up, m.keys.Down, m.keys.Select, m.keys.Back, m.keys.Quit}
	} else {
		b.WriteString(headerBox(m.status) + "\n")
		renderStyled(&b, m.status, palette{on: true, skipHeader: true})
		bar = barKeys{m.keys.Menu, m.keys.Generate, m.keys.Sync, m.keys.Hosts, m.keys.Quit}
	}
	if m.message != "" {
		b.WriteString("\n" + messageStyle.Render(m.message) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render(rule) + "\n")
	b.WriteString(m.help.View(bar))
	return b.String()
}

// runTUI runs the dashboard as a Bubble Tea program on a terminal.
func runTUI(in io.Reader, out io.Writer, s Status) error {
	p := tea.NewProgram(newModel(s), tea.WithInput(in), tea.WithOutput(out))
	_, err := p.Run()
	return err
}
