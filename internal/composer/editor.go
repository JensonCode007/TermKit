package composer

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"

	"termkit.local/gallery/internal/layout"
	"termkit.local/gallery/internal/playground"
)

var ids = []string{"spinner", "progress", "select", "input", "status", "confirm"}
var colors = []string{"#6EE7AB", "#B097FF", "#5DD9FF", "#FF82AB", "#FFBD75"}
var hints = map[string]string{"confirm": "Y yes   N no   Backspace reset", "progress": "← → change progress", "select": "↑ ↓ choose • Enter confirm", "status": "Space toggle worker", "input": "Type • Enter lock/unlock", "spinner": "Automatic animation"}

type editor struct {
	history
	picker  int
	links   *links
	mouse   pointer
	pending string
	level   int
	props   map[string]playground.Properties
	editing bool
	draft   playground.Properties
	app     layout.App
	palette int
	preview bool
	notice  string
	started time.Time
}

func New() tea.Model {
	e := editor{props: make(map[string]playground.Properties), app: layout.App{Fired: fired, Apply: apply, Width: 80, Grid: true, Accent: colors[0]}, started: time.Now()}
	e.add("spinner")
	e.add("progress")
	e.app.Focus = 0
	return e
}

func (e editor) Init() tea.Cmd { return e.animate(e.started) }

func (e *editor) add(id string) {
	for i, b := range e.app.Blocks {
		if b.Name == id {
			e.app.Focus = i
			return
		}
	}
	e.props[id] = playground.NewProperties(kind(id))
	e.app.Focus = len(e.app.Blocks)
	e.app.Blocks = append(e.app.Blocks, layout.Block{Name: id})
	e.paint()
}
func (e *editor) paint() {
	e.app.Accent = colors[e.palette]
	for id, p := range e.props {
		e.render(id, p)
	}
}

func (e editor) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	a := &e.app
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		e.mouse = pointer{}
		a.Width, a.Height = m.Width, m.Height
		return e, nil
	case tea.MouseMsg:
		if e.picker == 0 && e.links == nil && !e.preview && !e.editing && e.pending == "" {
			e.handleMouse(m, time.Now())
		}
		return e, nil
	case tea.KeyPressMsg:
		if e.mouse.active && m.String() == "esc" {
			e.undoResize()
			e.mouse = pointer{}
			return e, nil
		}
		e.mouse = pointer{}
		k := m.String()
		e.notice = ""
		if k == "ctrl+c" {
			return e, tea.Quit
		}
		if e.picker > 0 {
			return e.choose(k), nil
		}
		if e.links != nil {
			e.linkKey(k)
			return e, nil
		}
		if e.editing {
			id := a.Blocks[a.Focus].Name
			switch k {
			case "enter", "esc":
				if k == "enter" {
					e.props[id] = e.draft
				}
				e.editing = false
				e.paint()
			default:
				e.edit(msg)
			}
			return e, nil
		}
		if !e.preview && len(a.Blocks) >= maxPanels {
			adding := k == "d"
			if len(k) == 1 && k[0] >= '1' && k[0] <= '6' {
				_, exists := e.props[ids[k[0]-'1']]
				adding = !exists
			}
			if adding {
				e.notice = fmt.Sprintf("Limit reached • %d panels", maxPanels)
				e.pending = ""
				return e, nil
			}
		}
		if !e.preview && k == "d" {
			e.duplicate(e.pending)
			e.pending = ""
			return e, nil
		}
		if e.pending != "" {
			if k == "esc" {
				e.pending = ""
			} else if len(k) == 1 && k[0] >= '1' && k[0] <= '6' {
				e.split(ids[k[0]-'1'], e.pending == "h")
				e.pending = ""
			}
			return e, nil
		}
		if k == "tab" || k == "shift+tab" {
			e.level = 0
		}
		if e.preview && k == "esc" {
			e.paint()
			for j := range a.Blocks {
				a.Blocks[j].Paused = false
			}
			e.preview = false
			return e, nil
		}
		if !e.preview && k != "tab" && k != "shift+tab" {
			i := a.Focus
			switch k {
			case "esc":
				return e, tea.Quit
			case "1", "2", "3", "4", "5", "6":
				id := ids[k[0]-'1']
				e.level = 0
				if _, ok := e.props[id]; !ok && a.Root != nil {
					e.split(id, false)
				} else {
					e.add(id)
				}
			case "h", "v":
				e.pending = k
			case "left", "right", "b", "r":
				if a.Root == nil {
					a.Root = initial(len(a.Blocks), a.Grid)
				}
				s, n := e.target()
				if s == nil {
					e.notice = "Split a panel first with H or V."
					break
				}
				switch k {
				case "b":
					e.level = (e.level + 1) % n
				case "r":
					s.Across = !s.Across
				case "left":
					s.Percent = max(10, s.Percent-5)
				case "right":
					s.Percent = min(90, s.Percent+5)
				}
			case "up", "down":
				j := i + 1
				if k == "up" {
					j = i - 1
				}
				if j >= 0 && j < len(a.Blocks) {
					a.Blocks[i], a.Blocks[j] = a.Blocks[j], a.Blocks[i]
					a.Focus = j
				}
			case "backspace", "delete":
				if len(a.Blocks) > 1 {
					a.Root = remove(a.Root, i)
					e.level = 0
					id := a.Blocks[i].Name
					a.Connections = slices.DeleteFunc(a.Connections, func(c layout.Connection) bool { return c.Source == id || c.Target == id })
					delete(e.props, id)
					a.Blocks = slices.Delete(a.Blocks, i, i+1)
					a.Focus = min(i, len(a.Blocks)-1)
				} else {
					e.notice = "Keep at least one component."
				}
			case "c":
				e.palette = (e.palette + 1) % len(colors)
				e.paint()
			case "g":
				a.Root = nil
				e.level = 0
				a.Grid = !a.Grid
			case "s":
				a.Gap = (a.Gap + 1) % 3
			case "enter":
				e.preview = true
			case "t":
				e.picker = 1
			case "e":
				e.connect()
			case "p":
				e.editing = true
				e.draft = e.props[a.Blocks[i].Name]
			case "ctrl+d":
				path, err := e.save(".")
				if err != nil {
					e.notice = err.Error()
				} else {
					e.notice = "Design saved • " + path
				}
			case "ctrl+s":
				dir, err := e.export(".")
				if err != nil {
					e.notice = err.Error()
				} else {
					e.notice = "Saved • cd " + dir + " && go run ."
				}
			}
			return e, nil
		}
	case tea.PasteMsg:
		if e.editing {
			e.edit(msg)
			return e, nil
		}
		if !e.preview {
			return e, nil
		}
	default:
		if tick, ok := msg.(frameTime); ok {
			return e, e.animate(time.Time(tick))
		}
		return e, nil
	}
	next, cmd := a.Update(msg)
	e.app = next.(layout.App)
	return e, cmd
}

func (e editor) View() tea.View {
	if e.picker > 0 {
		return e.pickerView()
	}
	if e.links != nil {
		return e.linkView()
	}
	return e.renderView(nil)
}
func (e editor) renderView(cells []image.Rectangle) tea.View {

	a := e.app
	accent := lg.NewStyle().Bold(true).Foreground(lg.Color(a.Accent))
	a.Cells = cells
	if e.mouse.active && e.mouse.target >= 0 && e.mouse.target != e.mouse.source {
		a.Drop = a.Blocks[e.mouse.target].Name
	}
	mode := "Stack"
	if a.Grid {
		mode = "Grid"
		if a.Width < 78 {
			mode = "Grid (stacked)"
		}
	}
	if a.Root != nil {
		mode = e.splitLabel()
	}
	header := fmt.Sprintf("TermKit / Layout   %s   Gap %d   %s", mode, a.Gap, a.Accent)
	var menu []string
	for i, id := range ids {
		menu = append(menu, fmt.Sprintf("%d %s", i+1, id))
	}
	help := strings.Join(menu, "   ") + "\nTab focus   ↑ ↓ move   Del remove   G reset layout   C color   S gap\nH split right   V split below   ← → resize   B parent   R rotate\nE connections   D duplicate   P properties   Enter preview   Drag panel or divider\nT templates   Z undo   Y redo\nCtrl+D save design   Ctrl+S export Go   Esc quit"
	if e.preview {
		header = "TermKit / Live preview"
		help = hints[kind(a.Blocks[a.Focus].Name)] + "\nTab focus   Esc edit"
	}
	if e.editing {
		help = "Tab move   ← → adjust   Ctrl+U clear   Enter apply   Esc cancel"
	}
	if e.pending != "" {
		side := "below"
		if e.pending == "h" {
			side = "to the right"
		}
		help = "Add or move " + side + " • D duplicate • Esc cancel\n" + strings.Join(menu, "   ")
	}
	if e.notice != "" {
		help += "\n" + accent.Render(e.notice)
	}
	wrap := lg.NewStyle().Width(max(12, a.Width))
	top, bottom := wrap.Render(accent.Render(header)), wrap.Render(help)
	reserved := lg.Height(top) + lg.Height(bottom)
	canvas := a.Canvas(reserved)
	if e.editing {
		w := max(12, min(42, a.Width-2))
		panel := lg.NewStyle().Border(lg.RoundedBorder()).BorderForeground(lg.Color(a.Accent)).Render(e.draft.Panel(w))
		if a.Width >= 92 {
			a.Width -= lg.Width(panel) + 2
			canvas = lg.JoinHorizontal(lg.Top, a.Canvas(reserved), "  ", panel)
		} else {
			canvas = a.Canvas(reserved+lg.Height(panel)) + "\n" + panel
		}
	}
	offset := image.Pt(0, lg.Height(top))
	clip := image.Rect(0, 0, a.Width, lg.Height(canvas))
	for i, r := range cells {
		cells[i] = r.Intersect(clip).Add(offset)
	}
	view := tea.NewView(top + "\n" + canvas + "\n" + bottom)
	view.AltScreen = true
	if !e.editing && !e.preview && e.pending == "" {
		view.MouseMode = tea.MouseModeCellMotion
	}
	return view
}
