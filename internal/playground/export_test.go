package playground

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestCustomizeAndExport(t *testing.T) {
	t.Chdir(t.TempDir())
	const message = "Build \"Go\" at C:\\work 界"
	m := send(New(), tea.PasteMsg{Content: message})
	press := func(code rune) { m = send(m, tea.KeyPressMsg{Code: code}) }
	save := func() { m = send(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}) }
	for range 3 {
		press(tea.KeyTab)
		press(tea.KeyRight)
	}
	c := m.preview.Config
	if c.Message != message || c.Speed != 100*time.Millisecond || c.Color != colors[1].value || c.Frames != animations[1].value {
		t.Fatalf("%+v", c)
	}
	save()
	if !m.saving {
		t.Fatal("missing export prompt")
	}
	press(tea.KeyEsc)
	if _, err := os.Stat("ui"); !os.IsNotExist(err) {
		t.Fatal("cancel wrote files")
	}
	save()
	press(tea.KeyEnter)
	if m.saving || m.failed {
		t.Fatal(m.notice)
	}
	path := "ui/spinner/component.go"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{strconv.Quote(message), c.Color, c.Frames, "100 * time.Millisecond"} {
		if !strings.Contains(string(data), s) {
			t.Fatalf("missing %s", s)
		}
	}
	if strings.Contains(string(data), "termkit.local") {
		t.Fatal("runtime import")
	}
	save()
	press(tea.KeyEnter)
	if !strings.HasPrefix(m.notice, "Unchanged") {
		t.Fatal(m.notice)
	}
	if err := os.WriteFile(path, []byte("user edits"), 0644); err != nil {
		t.Fatal(err)
	}
	save()
	press(tea.KeyEnter)
	if !m.failed || !m.saving {
		t.Fatal("expected conflict")
	}
	if got, _ := os.ReadFile(path); string(got) != "user edits" {
		t.Fatal("lost edits")
	}
	m.folder.Text = "../escape"
	press(tea.KeyEnter)
	if !m.failed {
		t.Fatal("unsafe destination")
	}
	m.folder.Text = "alternate"
	press(tea.KeyEnter)
	if m.failed {
		t.Fatal(m.notice)
	}
}

func TestSpeedBoundsAndStyleWrap(t *testing.T) {
	m := New()
	m.focus = speedField
	for range 50 {
		m.adjust(-1)
	}
	if m.preview.Speed != 40*time.Millisecond {
		t.Fatal(m.preview.Speed)
	}
	for range 50 {
		m.adjust(1)
	}
	if m.preview.Speed != 300*time.Millisecond {
		t.Fatal(m.preview.Speed)
	}
	m.focus = styleField
	m.preview.Frame = 9
	m.adjust(-1)
	if m.style != len(animations)-1 || m.preview.Frame != 0 {
		t.Fatal("style wrap")
	}
	for range animations {
		m.adjust(1)
		_ = m.View()
	}
}
