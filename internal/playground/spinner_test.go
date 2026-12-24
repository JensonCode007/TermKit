package playground

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func send(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestLiveEdit(t *testing.T) {
	m := New()
	first := m.Init()
	for _, r := range "Go q!" {
		m = send(m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if m.preview.Message != "Go q!" || strings.Count(ansi.Strip(m.View().Content), "Go q!") != 2 {
		t.Fatal(m.View().Content)
	}
	updated, next := m.Update(first())
	m = updated.(Model)
	if next == nil || m.preview.Frame != 1 || m.preview.Message != "Go q!" {
		t.Fatal("timer lost input")
	}
	m = send(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.preview.Message != "Go q" || m.preview.Frame != 1 {
		t.Fatal("editing reset animation")
	}
	m = send(m, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	if m.field.Text != "" || m.preview.Message != sample {
		t.Fatal("clear failed")
	}
	_, quit := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if quit == nil {
		t.Fatal("escape should quit")
	}
}

func TestLayout(t *testing.T) {
	m := New()
	t.Log("\n" + ansi.Strip(m.View().Content))
	m = send(m, tea.PasteMsg{Content: "Test\n" + strings.Repeat("界", 80)})
	if len([]rune(m.field.Text)) != 64 || strings.Contains(m.field.Text, "\n") {
		t.Fatal("paste limit")
	}
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 38, Height: 15}, {Width: 30, Height: 10}, {Width: 10, Height: 3}} {
		m = send(m, size)
		view := m.View().Content
		if lipgloss.Width(view) > size.Width || lipgloss.Height(view) > size.Height {
			t.Errorf("%+v got %d x %d\n%s", size, lipgloss.Width(view), lipgloss.Height(view), ansi.Strip(view))
		}
	}
}
