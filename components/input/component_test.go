package input

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestUpdate(t *testing.T) {
	initial := Input{Text: "Go界"}
	updated, _ := initial.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m := updated.(Input)
	if m.Text != "Go" {
		t.Fatalf("unexpected state: %+v", m)
	}
}
