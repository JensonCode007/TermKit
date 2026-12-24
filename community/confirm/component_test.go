package confirm

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestChoice(t *testing.T) {
	var p tea.Model = New()
	for _, key := range []struct {
		code   rune
		answer string
	}{{'y', "Yes"}, {'n', "No"}, {tea.KeyBackspace, ""}} {
		p, _ = p.Update(tea.KeyPressMsg{Code: key.code})
		if p.(Prompt).Answer != key.answer {
			t.Fatal(p)
		}
	}
}
