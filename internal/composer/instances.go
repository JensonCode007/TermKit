package composer

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/internal/layout"
	"termkit.local/gallery/internal/playground"
)

const maxPanels = 32

func kind(name string) string {
	id, _, _ := strings.Cut(name, "-")
	return id
}

// Names become directory names in exported projects. Accept only canonical IDs.
func validName(name string) bool {
	id, suffix, numbered := strings.Cut(name, "-")
	if !slices.Contains(ids, id) {
		return false
	}
	if !numbered {
		return true
	}
	n, err := strconv.Atoi(suffix)
	return err == nil && n >= 2 && n <= maxPanels && strconv.Itoa(n) == suffix
}

func (e *editor) duplicate(direction string) {
	a := &e.app
	i := a.Focus
	original := a.Blocks[i].Name
	id := kind(original)
	name := id
	for n := 2; ; n++ {
		if _, exists := e.props[name]; !exists {
			break
		}
		name = fmt.Sprintf("%s-%d", id, n)
	}
	p := playground.NewProperties(id)
	if err := p.Restore(e.props[original].Values()); err != nil {
		e.notice = err.Error()
		return
	}
	if direction != "" && a.Root == nil {
		a.Root = initial(len(a.Blocks), a.Grid)
	}
	if a.Root != nil {
		a.Root = insert(a.Root, i, direction == "h")
	}
	e.props[name] = p
	a.Blocks = slices.Insert(a.Blocks, i+1, layout.Block{Name: name})
	a.Focus = i + 1
	e.level = 0
	e.render(name, p)
}

// Schedule the earliest frame boundary across all spinners. Broadcasting
// a component's private tick would restart every spinner's timer.
type frameTime time.Time

func (e editor) animate(now time.Time) tea.Cmd {
	elapsed := now.Sub(e.started)
	delay := 300 * time.Millisecond
	for i, b := range e.app.Blocks {
		if s, ok := b.Model.(spinner.Spinner); ok && !b.Paused {
			s.Frame = int(elapsed / s.Speed)
			e.app.Blocks[i].Model = s
			delay = min(delay, s.Speed-elapsed%s.Speed)
		}
	}
	return tea.Tick(delay, func(t time.Time) tea.Msg { return frameTime(t) })
}
