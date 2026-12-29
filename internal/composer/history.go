package composer

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	"encoding/json"
	"fmt"
)

type checkpoint struct {
	data  []byte
	focus int
}
type history struct {
	past, future []checkpoint
	drag         checkpoint
}

func (e editor) capture() checkpoint {
	// JSON detaches the split tree and the mutable connections slice.
	data, err := json.Marshal(e.snapshot())
	if err != nil {
		panic(err)
	}
	return checkpoint{data, e.app.Focus}
}

func push(stack []checkpoint, c checkpoint) []checkpoint {
	if len(stack) >= 64 {
		stack = stack[1:]
	}
	return append(stack, c)
}

func (e editor) travel(redo bool) editor {
	from, to := &e.past, &e.future
	label := "Undo"
	if redo {
		from, to = to, from
		label = "Redo"
	}
	if len(*from) == 0 {
		e.notice = label + " history is empty"
		return e
	}
	last := (*from)[len(*from)-1]
	var d design
	if err := json.Unmarshal(last.data, &d); err != nil {
		e.notice = err.Error()
		return e
	}
	model, err := restore(d)
	if err != nil {
		e.notice = err.Error()
		return e
	}
	*to = push(*to, e.capture())
	*from = (*from)[:len(*from)-1]
	next := model.(editor)
	next.app.Width, next.app.Height = e.app.Width, e.app.Height
	next.app.Focus = last.focus
	next.history = e.history
	next.notice = label
	return next
}

// Group a drag or an applied property form into one change. Timer ticks,
// preview interactions and keyboard navigation never enter the history.
func (e editor) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var before checkpoint
	switch m := msg.(type) {
	case tea.MouseClickMsg:
		if !e.preview && !e.editing && e.links == nil && e.picker == 0 {
			e.drag = e.capture()
		}
	case tea.MouseReleaseMsg:
		before = e.drag
		e.drag = checkpoint{}
	case tea.KeyPressMsg:
		if e.mouse.active && m.String() != "esc" {
			before = e.drag
		}
		e.drag = checkpoint{}
		if !e.preview && !e.mouse.active {
			if !e.editing && e.links == nil && e.picker == 0 && e.pending == "" {
				switch m.String() {
				case "z", "ctrl+z":
					return e.travel(false), nil
				case "y", "ctrl+y":
					return e.travel(true), nil
				}
			}
			before = e.capture()
		}
	case tea.WindowSizeMsg:
		before = e.drag
		e.drag = checkpoint{}
	}
	model, cmd := e.update(msg)
	next := model.(editor)
	if before.data != nil && !bytes.Equal(before.data, next.capture().data) {
		next.past = push(next.past, before)
		next.future = nil
	}
	return next, cmd
}

func (e editor) choose(k string) editor {
	items := starters()
	switch k {
	case "up", "shift+tab":
		e.picker = (e.picker+len(items)-2)%len(items) + 1
	case "down", "tab":
		e.picker = e.picker%len(items) + 1
	case "esc":
		e.picker = 0
	case "enter":
		s := items[e.picker-1]
		m, err := Starter(s.id)
		if err != nil {
			e.notice = fmt.Sprint(err)
			e.picker = 0
			return e
		}
		next := m.(editor)
		next.history = e.history
		next.app.Width, next.app.Height = e.app.Width, e.app.Height
		next.notice = s.title + " • Enter to try"
		return next
	default:
		if len(k) == 1 && k[0] >= '1' && k[0] <= '5' {
			e.picker = int(k[0] - '0')
		}
	}
	return e
}
