package spinner

import (
	"testing"
)

func TestUpdate(t *testing.T) {
	initial := Spinner{Frame: len(New().frames()) - 1}
	updated, cmd := initial.Update(tick{})
	m := updated.(Spinner)
	if m.Frame != 0 || cmd == nil {
		t.Fatalf("unexpected state: %+v", m)
	}
}
