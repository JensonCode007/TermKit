package layout

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"image"
	"strings"
)

type Connection struct {
	Source, Event, Target, Action string
	Value                         int
}

type Style struct{ Title, Frame, Padding, Align string }
type Block struct {
	Style  Style
	Paused bool
	Name   string
	Model  tea.Model
}

type App struct {
	Connections               []Connection
	Fired                     func(before, after tea.Model) string
	Apply                     func(*Block, Connection)
	Cells                     []image.Rectangle
	Drop                      string
	Root                      *Split
	Blocks                    []Block
	Focus, Width, Height, Gap int
	Accent                    string
	Grid                      bool
}

func (a App) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, b := range a.Blocks {
		cmds = append(cmds, b.Model.Init())
	}
	return tea.Batch(cmds...)
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.Width, a.Height = m.Width, m.Height
	case tea.KeyPressMsg:
		switch m.String() {
		case "esc", "ctrl+c":
			return a, tea.Quit
		case "tab", "shift+tab":
			d := 1
			if m.String() == "shift+tab" {
				d = -1
			}
			a.Focus = (a.Focus + d + len(a.Blocks)) % len(a.Blocks)
			return a, nil
		}
	}
	var cmds []tea.Cmd
	for i, b := range a.Blocks {
		switch msg.(type) {
		case tea.KeyPressMsg, tea.PasteMsg:
			if i != a.Focus {
				continue
			}
		}
		model, cmd := b.Model.Update(msg)
		if !b.Paused {
			a.Blocks[i].Model = model
		}
		// Dispatch only direct user events, after the source has updated.
		if _, ok := msg.(tea.KeyPressMsg); ok && len(a.Connections) > 0 {
			event := a.Fired(b.Model, model)
			for _, r := range a.Connections {
				if r.Source == b.Name && event == r.Event {
					for j, target := range a.Blocks {
						if target.Name == r.Target {
							a.Apply(&a.Blocks[j], r)
							break
						}
					}
				}
			}
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return a, tea.Batch(cmds...)
}

func (a App) Canvas(reserved int) string {
	if a.Root != nil {
		return a.nested(reserved)
	}
	width := min(96, a.Width)
	cols := 1
	if a.Grid && width >= 78 && len(a.Blocks) > 1 {
		cols = 2
	}
	inner := max(8, (width-(cols-1)*a.Gap)/cols-4)
	var rows []string
	y := 0
	for i := range a.Blocks {
		card := a.card(i, inner+4, 0)
		if i%cols == 0 {
			if len(rows) > 0 {
				y += lg.Height(rows[len(rows)-1]) + a.Gap
			}
			rows = append(rows, card)
		} else {
			j := len(rows) - 1
			rows[j] = lg.JoinHorizontal(lg.Top, rows[j], strings.Repeat(" ", a.Gap), card)
		}
		a.record(i, (i%cols)*(inner+4+a.Gap), y, inner+4, lg.Height(card))
	}
	// Scroll the canvas to keep the focused row visible on short terminals.
	sep := strings.Repeat("\n", 1+a.Gap)
	content := strings.Join(rows, sep)
	if a.Height <= 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	available := max(1, a.Height-reserved)
	if len(lines) <= available {
		return content
	}
	focus := a.Focus / cols
	start := 0
	for _, row := range rows[:focus] {
		start += lg.Height(row) + a.Gap
	}
	start = min(start, len(lines)-available)
	for i, r := range a.Cells {
		a.Cells[i] = r.Sub(image.Pt(0, start))
	}
	return strings.Join(lines[start:start+available], "\n")
}

func (a App) View() tea.View {
	return tea.NewView(a.Canvas(1) + "\nTab focus   Esc quit")
}

func (a App) card(i, width, height int) string {
	b := a.Blocks[i]
	color := "#8192A8"
	name := b.Style.Title
	if name == "" {
		name = b.Name
	}
	label := "  " + name
	if i == a.Focus {
		color = a.Accent
		label = "› " + name
	}
	if b.Name == a.Drop {
		color = "#FFBD75"
		label = "↔ " + name
	}
	if b.Paused {
		label += " [paused]"
	}
	title := lg.NewStyle().Bold(true).Foreground(lg.Color(color)).Render(label)
	border := lg.RoundedBorder()
	switch b.Style.Frame {
	case "Square":
		border = lg.NormalBorder()
	case "Double":
		border = lg.DoubleBorder()
	case "Thick":
		border = lg.ThickBorder()
	}
	pad := 1
	switch b.Style.Padding {
	case "Compact":
		pad = 0
	case "Wide":
		pad = 2
	}
	align := lg.Left
	switch b.Style.Align {
	case "Center":
		align = lg.Center
	case "Right":
		align = lg.Right
	}
	return lg.NewStyle().Border(border).BorderForeground(lg.Color(color)).Padding(0, pad).Align(align).Width(width).Height(height).Render(title + "\n" + b.Model.View().Content)

}

// Split divides a rectangle. Nil children consume one block each in reading order.
type Split struct {
	Across        bool
	Percent       int
	First, Second *Split
}

func (s *Split) Count() int {
	if s == nil {
		return 1
	}
	return s.First.Count() + s.Second.Count()
}

func (s *Split) Valid(n int) bool {
	if s == nil {
		return n == 1
	}
	if n < 2 || s.Percent < 10 || s.Percent > 90 {
		return false
	}
	left := s.First.Count()
	return left < n && s.First.Valid(left) && s.Second.Valid(n-left)
}

type pane struct {
	split                   *Split
	first, second           *pane
	index, width, minHeight int
	across                  bool
}

// Measure wrapped content before allocating the remaining vertical space.
func (a App) measure(s *Split, i, w int) *pane {
	p := &pane{split: s, index: i, width: w}
	if s == nil {
		p.minHeight = lg.Height(a.card(i, w, 0))
		return p
	}
	left, right := w, w
	p.across = s.Across && w >= 48+a.Gap
	if p.across {
		space := w - a.Gap
		left = max(24, min(space-24, space*s.Percent/100))
		right = space - left
	}
	p.first = a.measure(s.First, i, left)
	p.second = a.measure(s.Second, i+s.First.Count(), right)
	p.minHeight = p.first.minHeight + p.second.minHeight + a.Gap
	if p.across {
		p.minHeight = max(p.first.minHeight, p.second.minHeight)
	}
	return p
}

func (a App) draw(p *pane, h, x, y int, focusY *int) string {
	if p.split == nil {
		if p.index == a.Focus {
			*focusY = y
		}
		a.record(p.index, x, y, p.width, h)
		return a.card(p.index, p.width, h)
	}
	if p.across {
		return lg.JoinHorizontal(lg.Top, a.draw(p.first, h, x, y, focusY), strings.Repeat(" ", a.Gap), a.draw(p.second, h, x+p.first.width+a.Gap, y, focusY))
	}
	space := h - a.Gap
	top := max(p.first.minHeight, min(space-p.second.minHeight, space*p.split.Percent/100))
	return a.draw(p.first, top, x, y, focusY) + strings.Repeat("\n", 1+a.Gap) + a.draw(p.second, space-top, x, y+top+a.Gap, focusY)
}

func (a App) nested(reserved int) string {
	p := a.measure(a.Root, 0, max(12, a.Width))
	available := max(1, a.Height-reserved)
	if a.Height == 0 {
		available = p.minHeight
	}
	y := 0
	content := a.draw(p, max(p.minHeight, available), 0, 0, &y)
	lines := strings.Split(content, "\n")
	if len(lines) <= available {
		return content
	}
	start := min(y, len(lines)-available)
	for i, r := range a.Cells {
		a.Cells[i] = r.Sub(image.Pt(0, start))
	}
	return strings.Join(lines[start:start+available], "\n")
}

func (a App) record(i, x, y, w, h int) {
	if i < len(a.Cells) {
		a.Cells[i] = image.Rect(x, y, x+w, y+h)
	}
}
