package composer

import (
	"image"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestMouse(t *testing.T) {
	e := New().(editor)
	e.app.Width, e.app.Height = 80, 32
	now := time.Now()
	cells := make([]image.Rectangle, 2)
	v := e.renderView(cells)
	if !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion {
		t.Fatal("mouse disabled")
	}
	first := tea.MouseClickMsg{Button: tea.MouseLeft, X: 4, Y: cells[0].Min.Y + 1}
	second := first
	second.X = cells[1].Min.X + 4
	send := func(msg tea.MouseMsg) { now = now.Add(time.Millisecond * 40); e.handleMouse(msg, now) }
	send(first)
	send(tea.MouseMotionMsg(second))
	if !strings.Contains(e.View().Content, "↔ progress") {
		t.Fatal("missing target")
	}
	send(tea.MouseReleaseMsg(second))
	if e.app.Focus != 1 || e.app.Blocks[1].Name != "spinner" {
		t.Fatal("drop")
	}
	send(first)
	send(tea.MouseReleaseMsg(first))
	if e.app.Focus != 0 || e.editing {
		t.Fatal("select")
	}
	send(first)
	if !e.editing {
		t.Fatal("double click")
	}
	e = key(e, tea.KeyEsc)
	seam := first
	seam.X = cells[0].Max.X - 1
	send(seam)
	seam.X = 48
	send(tea.MouseMotionMsg(seam))
	send(tea.MouseReleaseMsg(seam))
	if e.app.Root == nil || e.app.Root.Percent != 60 {
		t.Fatal("resize")
	}
	e = key(key(e, 'v'), '5')
	cells = make([]image.Rectangle, 3)
	e.renderView(cells)
	seam.X = 5
	seam.Y = cells[0].Max.Y - 1
	send(seam)
	seam.Y += 4
	send(tea.MouseReleaseMsg(seam))
	if e.app.Root.First.Percent <= 50 || e.app.Root.Percent != 60 {
		t.Fatal("wrong divider")
	}
	e.app.Width = 40
	e.renderView(cells)
	first.Y = cells[2].Min.Y + 1
	send(first)
	if e.app.Focus != 2 {
		t.Fatal("stacked selection")
	}
}
