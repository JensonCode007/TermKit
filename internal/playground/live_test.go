package playground

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	registry "termkit.local/gallery"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/internal/manifest"
)

func TestLiveSpinner(t *testing.T) {
	spec, err := manifest.Read("../../components/spinner")
	if err != nil {
		t.Fatal(err)
	}
	data, err := registry.Source("spinner")
	if err != nil {
		t.Fatal(err)
	}
	model, err := Live(spec, data, func(cfg spinner.Config) tea.Model { return spinner.NewWithConfig(cfg) })
	if err != nil {
		t.Fatal(err)
	}
	stale := model.Init()
	press := func(k rune) { model, _ = model.Update(tea.KeyPressMsg{Code: k}) }
	for _, k := range []rune{tea.KeyTab, tea.KeyRight, tea.KeyTab, tea.KeyRight, tea.KeyTab, tea.KeyRight} {
		press(k)
	}
	model, _ = model.Update(stale())
	c := model.(configuration)
	got := c.live.model.(spinner.Spinner)
	if got.Frame != 0 || got.Speed != 100*time.Millisecond || got.Frames != "◐◓◑◒" || got.Color != "#62D8FF" {
		t.Fatal(got)
	}
	press(tea.KeyF2)
	press(tea.KeyRight)
	press(tea.KeyEsc)
	if model.(configuration).live.interacting || model.(configuration).values()["speed"] != 100 {
		t.Fatal("interaction changed settings")
	}
	t.Chdir(t.TempDir())
	if _, err := c.saveLive(); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile("ui/spinner/component.go")
	if err != nil || !strings.Contains(string(saved), "100 * 1000000") || !strings.Contains(string(saved), "◐◓◑◒") {
		t.Fatal(err, string(saved))
	}
	press(tea.KeyLeft)
	if _, err := model.(configuration).saveLive(); err == nil {
		t.Fatal("overwrote export")
	}
}
func TestLiveInvalidBinding(t *testing.T) {
	spec, err := manifest.Read("../../components/spinner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Live(spec, nil, func(struct{ Message int }) tea.Model { return nil }); err == nil {
		t.Fatal("wrong field type accepted")
	}
}
