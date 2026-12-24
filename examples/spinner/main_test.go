package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestPlayback(t *testing.T) {
	l := start()
	right := tea.KeyPressMsg{Code: tea.KeyRight}
	space := tea.KeyPressMsg{Code: tea.KeySpace}
	if l.Init() != nil {
		t.Fatal("expected a paused start")
	}
	m, first := l.Update(right)
	if first == nil {
		t.Fatal("missing first timer")
	}
	m, cmd := m.Update(first())
	if cmd != nil || m.(lesson).model.Frame != 1 || !strings.Contains(m.View().Content, "0 → 1") {
		t.Fatal("single step failed")
	}
	m, cmd = m.Update(space)
	if cmd == nil {
		t.Fatal("play should start the timer")
	}
	m, cmd = m.Update(cmd())
	if cmd == nil || m.(lesson).model.Frame != 2 {
		t.Fatal("expected continuous playback")
	}
	m, _ = m.Update(space)
	m, cmd = m.Update(cmd())
	if cmd != nil || m.(lesson).model.Frame != 2 {
		t.Fatal("a pending tick advanced a paused spinner")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if m.(lesson).model.Frame != 0 {
		t.Fatal("reset failed")
	}
}
