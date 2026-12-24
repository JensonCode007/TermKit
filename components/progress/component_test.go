package progress

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestUpdate(t *testing.T) {
	initial := Progress{Percent: 99}
	updated, _ := initial.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m := updated.(Progress)
	if m.Percent != 100 {
		t.Fatalf("unexpected state: %+v", m)
	}
}
