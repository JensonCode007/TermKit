package composer

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"termkit.local/gallery/community/confirm"
	"termkit.local/gallery/components/input"
	"termkit.local/gallery/components/progress"
	"termkit.local/gallery/components/select"
	"termkit.local/gallery/components/status"
	"termkit.local/gallery/internal/layout"
)

var triggers = map[string]string{"confirm": "Answer yes", "select": "Confirm", "input": "Submit", "progress": "Reach 100%", "status": "Worker changed"}
var actions = map[string][]string{"progress": {"Set percent"}, "status": {"Online", "Offline", "Toggle"}, "spinner": {"Pause", "Resume"}}

func fired(before, after tea.Model) string {
	switch m := after.(type) {
	case confirm.Prompt:
		if m.Answer == "Yes" && before.(confirm.Prompt).Answer != "Yes" {
			return triggers["confirm"]
		}
	case selectmenu.Menu:
		if m.Confirmed && !before.(selectmenu.Menu).Confirmed {
			return triggers["select"]
		}
	case input.Input:
		if m.Locked && !before.(input.Input).Locked {
			return triggers["input"]
		}
	case progress.Progress:
		if m.Percent == 100 && before.(progress.Progress).Percent < 100 {
			return triggers["progress"]
		}
	case status.Status:
		if m.Offline != before.(status.Status).Offline {
			return triggers["status"]
		}
	}
	return ""
}

func apply(b *layout.Block, r layout.Connection) {
	switch m := b.Model.(type) {
	case progress.Progress:
		m.Percent = r.Value
		b.Model = m
	case status.Status:
		if r.Action == "Toggle" {
			m.Offline = !m.Offline
		} else {
			m.Offline = r.Action == "Offline"
		}
		b.Model = m
	default:
		b.Paused = r.Action == "Pause"
	}
}

func validConnections(a layout.App) bool {
	names := map[string]bool{}
	for _, b := range a.Blocks {
		names[b.Name] = true
	}
	seen := map[[2]string]bool{}
	for _, r := range a.Connections {
		pair := [2]string{r.Source, r.Target}
		if !names[r.Source] || !names[r.Target] || r.Source == r.Target || seen[pair] ||
			r.Event == "" || r.Event != triggers[kind(r.Source)] || !slices.Contains(actions[kind(r.Target)], r.Action) ||
			r.Value < 0 || r.Value > 100 || r.Action != "Set percent" && r.Value != 0 {
			return false
		}
		seen[pair] = true
	}
	return len(a.Connections) <= 64
}

type links struct {
	row, source, target, action, value int
}

func choices(a layout.App, source string) []string {
	var names []string
	for _, b := range a.Blocks {
		if source == "" {
			if triggers[kind(b.Name)] != "" && len(choices(a, b.Name)) > 0 {
				names = append(names, b.Name)
			}
		} else if b.Name != source && len(actions[kind(b.Name)]) > 0 {
			names = append(names, b.Name)
		}
	}
	return names
}

func (e *editor) connect() {
	names := choices(e.app, "")
	if len(names) == 0 {
		e.notice = "Add a source and target first. Try 3 for a menu and 2 for progress."
		return
	}
	l := &links{source: max(0, slices.Index(names, e.app.Blocks[e.app.Focus].Name)), value: 50}
	e.links = l
	l.defaults(e.app)
}

func (l *links) defaults(a layout.App) {
	l.action, l.value = 0, 50
	r := l.rule(a)
	for _, saved := range a.Connections {
		if saved.Source == r.Source && saved.Target == r.Target {
			l.action = slices.Index(actions[kind(r.Target)], saved.Action)
			l.value = saved.Value
		}
	}
}
func (l links) rule(a layout.App) layout.Connection {
	source := choices(a, "")[l.source]
	target := choices(a, source)[l.target]
	r := layout.Connection{Source: source, Event: triggers[kind(source)], Target: target, Action: actions[kind(target)][l.action]}
	if r.Action == "Set percent" {
		r.Value = l.value
	}
	return r
}

func (e *editor) linkKey(k string) {
	a, l := &e.app, e.links
	r := l.rule(*a)
	n := 3
	if r.Action == "Set percent" {
		n++
	}
	switch k {
	case "esc":
		e.links = nil
	case "tab", "down":
		l.row = (l.row + 1) % n
	case "shift+tab", "up":
		l.row = (l.row + n - 1) % n
	case "left", "right":
		d := 1
		if k == "left" {
			d = -1
		}
		cycle := func(i, count int) int { return (i + d + count) % count }
		switch l.row {
		case 0:
			l.source = cycle(l.source, len(choices(*a, "")))
			l.target = 0
			l.defaults(*a)
		case 1:
			l.target = cycle(l.target, len(choices(*a, r.Source)))
			l.defaults(*a)
		case 2:
			l.action = cycle(l.action, len(actions[kind(r.Target)]))
		case 3:
			l.value = max(0, min(100, l.value+5*d))
		}
	case "enter", "delete", "backspace":
		i := slices.IndexFunc(a.Connections, func(c layout.Connection) bool { return c.Source == r.Source && c.Target == r.Target })
		if k != "enter" {
			if i < 0 {
				e.notice = "No connection for this pair."
				return
			}
			a.Connections = slices.Delete(a.Connections, i, i+1)
			e.notice = "Connection removed"
		} else {
			if i >= 0 {
				a.Connections[i] = r
			} else if len(a.Connections) < 64 {
				a.Connections = append(a.Connections, r)
			} else {
				e.notice = "Connection limit reached."
				return
			}
			a.Focus = slices.IndexFunc(a.Blocks, func(b layout.Block) bool { return b.Name == r.Source })
			e.notice = "Connected • Enter to preview"
		}
		e.links = nil
	}
}

func describe(r layout.Connection) string {
	s := fmt.Sprintf("%s · %s → %s · %s", r.Source, r.Event, r.Target, r.Action)
	if r.Action == "Set percent" {
		s += fmt.Sprintf(" %d%%", r.Value)
	}
	return s
}
func (e editor) linkView() tea.View {
	l := e.links
	r := l.rule(e.app)
	fields := []string{"Source   " + r.Source + " · " + r.Event, "Target   " + r.Target, "Action   " + r.Action}
	if r.Action == "Set percent" {
		fields = append(fields, fmt.Sprintf("Value    %d%%", r.Value))
	}
	for i, s := range fields {
		fields[i] = "  " + s
		if i == l.row {
			fields[i] = highlight("› "+s+"  ‹ ›", e.app.Accent)
		}
	}
	lines := append([]string{highlight("TermKit / Connections", e.app.Accent), ""}, fields...)
	lines = append(lines, "", "Tab move   ← → adjust", "Enter save   Del remove   Esc back", e.notice)
	for _, c := range e.app.Connections {
		if c.Source == r.Source {
			line := describe(c)
			if c.Target == r.Target {
				line = highlight(line, e.app.Accent)
			}
			lines = append(lines, line)
		}
	}
	content := lg.NewStyle().Width(max(12, e.app.Width)).Render(strings.Join(lines, "\n"))
	if e.app.Height > 0 {
		rows := strings.Split(content, "\n")
		if len(rows) > e.app.Height {
			content = strings.Join(rows[:e.app.Height], "\n")
		}
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
func highlight(s, color string) string {
	return lg.NewStyle().Foreground(lg.Color(color)).Bold(true).Render(s)
}
