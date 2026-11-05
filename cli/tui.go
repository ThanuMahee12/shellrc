package main

import (
	"fmt"
	"io"
	"os"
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

// menuItem is one answer to "what do you want?". key is the shortcut that handleKey understands.
type menuItem struct {
	title string
	desc  string
	key   string
}

var menuItems = []menuItem{
	{"init", "create the registry database", "i"},
	{"generate config", "write the ssh config files", "g"},
	{"refresh", "re-read this machine's status", "r"},
	{"settings", "paths and sources", "t"},
}

// keyMap holds every binding. Which ones show in the help bar depends on the screen.
type keyMap struct {
	Menu     key.Binding
	Generate key.Binding
	Refresh  key.Binding
	Sync     key.Binding
	Hosts    key.Binding
	Up       key.Binding
	Down     key.Binding
	Numbers  key.Binding
	Select   key.Binding
	Back     key.Binding
	Quit     key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Menu:     key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "menu")),
		Generate: key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "generate")),
		Refresh:  key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Sync:     key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "sync")),
		Hosts:    key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "hosts")),
		Up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Numbers:  key.NewBinding(key.WithKeys("1", "2", "3", "4"), key.WithHelp("1-4", "choose")),
		Select:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		Back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "dashboard")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// barKeys is a list of bindings the help component can display.
type barKeys []key.Binding

func (b barKeys) ShortHelp() []key.Binding  { return b }
func (b barKeys) FullHelp() [][]key.Binding { return [][]key.Binding{b} }

// model is the dashboard state. It starts on the question.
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
	return model{screen: screenMenu, status: s, keys: newKeyMap(), help: help.New()}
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

// refresh re-reads the machine status from disk.
func (m model) refresh() model {
	home, err := os.UserHomeDir()
	if err != nil {
		m.message = "refresh failed: " + err.Error()
		return m
	}
	m.status = readStatus(home)
	m.message = "status refreshed"
	return m
}

func (m model) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Menu), key.Matches(msg, m.keys.Select):
		m.screen = screenMenu
		m.message = ""
	case key.Matches(msg, m.keys.Quit), key.Matches(msg, m.keys.Back):
		m.quitting = true
		return m, tea.Quit
	case key.Matches(msg, m.keys.Refresh):
		m = m.refresh()
	case key.Matches(msg, m.keys.Generate):
		m.message, _ = handleKey("g")
	case key.Matches(msg, m.keys.Sync):
		m.message, _ = handleKey("s")
	case key.Matches(msg, m.keys.Hosts):
		m.message, _ = handleKey("h")
	}
	return m, nil
}

// choose runs the menu item under the cursor.
func (m model) choose() model {
	item := menuItems[m.cursor]
	if item.key == "r" {
		return m.refresh()
	}
	m.message, _ = handleKey(item.key)
	return m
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
	case key.Matches(msg, m.keys.Numbers):
		if n := int(msg.String()[0] - '1'); n < len(menuItems) {
			m.cursor = n
			m = m.choose()
		}
	case key.Matches(msg, m.keys.Select):
		m = m.choose()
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
		b.WriteString(titleStyle.Render("Hey, what do you want?") + "\n\n")
		for i, item := range menuItems {
			cursor, name := "  ", fmt.Sprintf("%d  %s", i+1, item.title)
			if i == m.cursor {
				cursor, name = selectedStyle.Render("❯ "), selectedStyle.Render(name)
			}
			b.WriteString(cursor + name + "  " + dimStyle.Render(item.desc) + "\n")
		}
		bar = barKeys{m.keys.Numbers, m.keys.Up, m.keys.Down, m.keys.Select, m.keys.Back, m.keys.Quit}
	} else {
		b.WriteString(headerBox(m.status) + "\n")
		renderStyled(&b, m.status, palette{on: true, skipHeader: true})
		bar = barKeys{m.keys.Menu, m.keys.Generate, m.keys.Refresh, m.keys.Quit}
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
