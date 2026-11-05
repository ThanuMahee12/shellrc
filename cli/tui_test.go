package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func press(m model, k tea.KeyMsg) model {
	next, _ := m.Update(k)
	return next.(model)
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestMenuOpensAndBack(t *testing.T) {
	m := newModel(Status{})
	if m.screen != screenDashboard {
		t.Fatal("should start on the dashboard")
	}
	m = press(m, runes("m"))
	if m.screen != screenMenu {
		t.Fatal("m should open the menu")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.screen != screenDashboard {
		t.Fatal("esc should go back to the dashboard")
	}
}

func TestMenuCursorMovesAndStaysInRange(t *testing.T) {
	m := press(newModel(Status{}), runes("m"))
	m = press(m, tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Fatalf("cursor should stay at the top, got %d", m.cursor)
	}
	for i := 0; i < len(menuItems)+3; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	if m.cursor != len(menuItems)-1 {
		t.Fatalf("cursor should stop at the last item, got %d", m.cursor)
	}
}

func TestMenuSelectShowsMessage(t *testing.T) {
	m := press(newModel(Status{}), runes("m"))
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyDown}) // Hosts
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.message, "database") {
		t.Fatalf("hosts message wrong: %q", m.message)
	}
	if m.screen != screenMenu {
		t.Fatal("choosing an action should stay on the menu")
	}
}

func TestMenuQuitItemQuits(t *testing.T) {
	m := press(newModel(Status{}), runes("m"))
	for i := 0; i < len(menuItems)-1; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.quitting {
		t.Fatal("the Quit item should quit")
	}
}

func TestDashboardKeys(t *testing.T) {
	if m := press(newModel(Status{}), runes("q")); !m.quitting {
		t.Fatal("q should quit")
	}
	if m := press(newModel(Status{}), tea.KeyMsg{Type: tea.KeyCtrlC}); !m.quitting {
		t.Fatal("ctrl+c should quit")
	}
	if m := press(newModel(Status{}), runes("g")); !strings.Contains(m.message, "generate") {
		t.Fatalf("g message wrong: %q", m.message)
	}
}

func TestMenuViewShowsItemsAndCursor(t *testing.T) {
	m := press(newModel(Status{}), runes("m"))
	view := m.View()
	for _, want := range []string{"Generate config", "Sync", "Hosts", "Quit", "❯"} {
		if !strings.Contains(view, want) {
			t.Fatalf("menu view missing %q:\n%s", want, view)
		}
	}
}

func TestHeaderBoxShowsNameAndVersion(t *testing.T) {
	box := headerBox(Status{Version: "1.2.3", OS: "windows", Arch: "amd64"})
	for _, want := range []string{"╭", "╰", "shellrc", "v1.2.3", "windows · amd64"} {
		if !strings.Contains(box, want) {
			t.Fatalf("box missing %q:\n%s", want, box)
		}
	}
}
