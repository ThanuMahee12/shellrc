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

func TestStartsOnTheQuestion(t *testing.T) {
	m := newModel(Status{})
	if m.screen != screenMenu {
		t.Fatal("should start on the question")
	}
	view := m.View()
	for _, want := range []string{"Hey, what do you want?", "1  init", "2  generate config", "3  refresh", "4  settings"} {
		if !strings.Contains(view, want) {
			t.Fatalf("question view missing %q:\n%s", want, view)
		}
	}
}

func TestEscShowsDashboardAndMReturnsToQuestion(t *testing.T) {
	m := press(newModel(Status{}), tea.KeyMsg{Type: tea.KeyEsc})
	if m.screen != screenDashboard {
		t.Fatal("esc should show the dashboard")
	}
	m = press(m, runes("m"))
	if m.screen != screenMenu {
		t.Fatal("m should return to the question")
	}
}

func TestCursorMovesAndStaysInRange(t *testing.T) {
	m := press(newModel(Status{}), tea.KeyMsg{Type: tea.KeyUp})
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

func TestNumberKeysChooseDirectly(t *testing.T) {
	cases := map[string]string{"1": "init", "2": "generate", "4": "settings"}
	for number, want := range cases {
		m := press(newModel(Status{}), runes(number))
		if !strings.Contains(m.message, want) {
			t.Fatalf("key %s: message %q should mention %q", number, m.message, want)
		}
	}
	m := press(newModel(Status{}), runes("2"))
	if m.cursor != 1 {
		t.Fatalf("key 2 should move the cursor to item 2, got %d", m.cursor)
	}
}

func TestEnterChoosesTheItemUnderTheCursor(t *testing.T) {
	m := press(newModel(Status{}), tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.message, "generate") {
		t.Fatalf("enter on item 2 should explain generate, got %q", m.message)
	}
	if m.screen != screenMenu {
		t.Fatal("choosing an action should stay on the question")
	}
}

func TestRefreshRereadsStatus(t *testing.T) {
	m := newModel(Status{Label: "stale"})
	m = press(m, runes("3"))
	if m.message != "status refreshed" {
		t.Fatalf("refresh message wrong: %q", m.message)
	}
	if m.status.Label == "stale" {
		t.Fatal("refresh should replace the status")
	}
}

func TestQuitKeys(t *testing.T) {
	if m := press(newModel(Status{}), runes("q")); !m.quitting {
		t.Fatal("q should quit from the question")
	}
	if m := press(newModel(Status{}), tea.KeyMsg{Type: tea.KeyCtrlC}); !m.quitting {
		t.Fatal("ctrl+c should quit")
	}
	d := press(newModel(Status{}), tea.KeyMsg{Type: tea.KeyEsc})
	if m := press(d, runes("q")); !m.quitting {
		t.Fatal("q should quit from the dashboard")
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
