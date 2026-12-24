package selectmenu

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestUpdate(t *testing.T) {
	initial := Menu{}
	updated, _ := initial.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m := updated.(Menu)
	if m.Index != 2 {
		t.Fatalf("unexpected state: %+v", m)
	}
}
