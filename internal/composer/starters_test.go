package composer

import (
	"bytes"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/components/progress"
)

func TestStarters(t *testing.T) {
	for _, s := range starters() {
		t.Run(s.id, func(t *testing.T) {
			m, err := Starter(s.id)
			if err != nil {
				t.Fatal(err)
			}
			e := m.(editor)
			if s.id == "installer" {
				e = key(key(e, tea.KeyEnter), 'y')
				if e.app.Blocks[2].Model.(progress.Progress).Percent != 25 {
					t.Fatal("confirmation did not start installation")
				}
				e = key(e, tea.KeyEsc)
			}
			dir, err := e.export(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(filepath.Join(dir, "design.json"))
			if err != nil || !bytes.Equal(reopened.(editor).capture().data, e.capture().data) {
				t.Fatal("round trip", err)
			}
			if testing.Short() {
				return
			}
			cmd := exec.Command("go", "test", "-mod=readonly", ".")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatal(err, string(out))
			}
		})
	}
}

func TestHistory(t *testing.T) {
	e := New().(editor)
	original := e.capture()
	e = key(key(key(e, 't'), '3'), tea.KeyEnter)
	if e.app.Blocks[0].Name != "confirm" {
		t.Fatal("picker")
	}
	e = key(e, 'z')
	if !bytes.Equal(original.data, e.capture().data) {
		t.Fatal("undo")
	}
	e = key(e, 'y')
	if e.app.Blocks[0].Name != "confirm" {
		t.Fatal("redo")
	}
	e = key(e, 'p')
	for range 2 {
		e = key(e, tea.KeyTab)
	}
	e = key(key(e, tea.KeyRight), tea.KeyEnter)
	if e.app.Blocks[0].Style.Frame != "Square" {
		t.Fatal("frame")
	}
	e = key(e, 'z')
	if e.app.Blocks[0].Style.Frame != "Rounded" {
		t.Fatal("undo style")
	}
	e = key(key(e, 'd'), 'y')
	if len(e.future) != 0 || len(e.app.Blocks) != 5 {
		t.Fatal("branched history")
	}
	e = key(key(e, 'h'), 'd')
	old := literal(e.app.Root)
	e = key(key(e, tea.KeyRight), 'z')
	if old != literal(e.app.Root) {
		t.Fatal("undo split")
	}
}

func TestOldSnapshot(t *testing.T) {
	d := New().(editor).snapshot()
	d.Version = 1
	for _, b := range d.Blocks {
		for _, field := range []string{"Panel title", "Frame", "Padding", "Align"} {
			delete(b.Properties, field)
		}
	}
	m, err := restore(d)
	if err != nil || m.(editor).app.Blocks[0].Style.Frame != "Rounded" {
		t.Fatal(err)
	}
}

func TestDragIsOneUndo(t *testing.T) {
	e := New().(editor)
	e.app.Width, e.app.Height = 80, 32
	cells := make([]image.Rectangle, 2)
	e.renderView(cells)
	m := tea.MouseClickMsg{X: cells[0].Max.X - 1, Y: cells[0].Min.Y + 1, Button: tea.MouseLeft}
	send := func(msg tea.Msg) { next, _ := e.Update(msg); e = next.(editor) }
	send(m)
	for range 5 {
		m.X++
		send(tea.MouseMotionMsg(m))
	}
	send(tea.MouseReleaseMsg(m))
	if e.app.Root == nil || len(e.past) != 1 {
		t.Fatal("gesture was not grouped")
	}
	if key(e, 'z').app.Root != nil {
		t.Fatal("undo resize")
	}
}
