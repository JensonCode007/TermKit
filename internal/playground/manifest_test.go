package playground

import (
	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/internal/manifest"
	"testing"
)

func TestConfiguration(t *testing.T) {
	spec, err := manifest.Read("../../components/spinner")
	if err != nil {
		t.Fatal(err)
	}
	spec.Properties = append(spec.Properties, manifest.Property{ID: "active", Type: "boolean", Label: "Active", Default: false})
	m := Configure(spec)
	for _, code := range []rune{tea.KeyDown, tea.KeyRight, tea.KeyDown, tea.KeyRight, tea.KeyDown, tea.KeyRight, tea.KeyDown, tea.KeyRight} {
		m, _ = m.Update(tea.KeyPressMsg{Code: code})
	}
	v := m.(configuration).values()
	if v["active"] != true || v["speed"] != 100 || v["style"] != "◐◓◑◒" || v["color"] != "#62D8FF" || v["message"] != sample {
		t.Fatal(v)
	}
	if m.View().Content == "" {
		t.Fatal("empty view")
	}
}
