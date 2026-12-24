package status

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestUpdate(t *testing.T) {
	initial := Status{}
	updated, _ := initial.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	m := updated.(Status)
	if !m.Offline {
		t.Fatalf("unexpected state: %+v", m)
	}
}
