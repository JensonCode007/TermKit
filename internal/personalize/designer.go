package personalize

import (
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Designer struct {
	design               Design
	focus, width, height int
	notice               string
	managing             bool
	action               int
}

func (m Designer) Managing() bool { return m.managing }

var actions = []string{"Apply PowerShell prompt", "Apply Windows Terminal theme", "Restore PowerShell prompt", "Restore Windows Terminal theme"}

func (m Designer) manageKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "q":
		m.managing = false
	case "down", "tab":
		m.action = (m.action + 1) % len(actions)
	case "up", "shift+tab":
		m.action = (m.action + len(actions) - 1) % len(actions)
	case "enter":
		kind := "prompt"
		if m.action%2 == 1 {
			kind = "theme"
		}
		var design *Design
		if m.action < 2 {
			design = &m.design
		}
		result, err := manage(kind, design)
		if err != nil {
			m.notice = err.Error()
			break
		}
		m.notice = result
		if design != nil {
			if err = m.design.save(); err != nil {
				m.notice = "Applied, but could not save design. " + err.Error()
			}
		}
	}
	return m, nil
}

type returned struct{ err error }

func New() Designer {
	d, err := Load()
	m := Designer{design: d, width: 72, height: 24}
	if err != nil {
		m.notice = err.Error()
	}
	return m
}
func (Designer) Init() tea.Cmd { return nil }

func cycle(items []string, current string, delta int) string {
	return items[(slices.Index(items, current)+len(items)+delta)%len(items)]
}
func (m *Designer) adjust(delta int) {
	d := &m.design
	switch m.focus {
	case 0:
		names := make([]string, len(palettes))
		for i, p := range palettes {
			names[i] = p.Name
		}
		d.Theme = cycle(names, d.Theme, delta)
	case 1:
		d.Shell = cycle(shells, d.Shell, delta)
	case 2:
		d.Layout = cycle(layouts, d.Layout, delta)
	case 3:
		d.Directory = cycle(paths, d.Directory, delta)
	case 4:
		d.Symbol = cycle(symbols, d.Symbol, delta)
	case 5:
		d.Clock = !d.Clock
	}
}

func (m Designer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = event.Width, event.Height
	case returned:
		m.notice = "Back in TermKit. Your original shell is unchanged."
		if event.err != nil {
			m.notice = event.err.Error()
		}
	case tea.KeyPressMsg:
		m.notice = ""
		if m.managing {
			return m.manageKey(event.String())
		}
		switch event.String() {
		case "a":
			m.managing = true
			m.action = 0
		case "esc", "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "down":
			m.focus = (m.focus + 1) % 6
		case "shift+tab", "up":
			m.focus = (m.focus + 5) % 6
		case "right", "space", " ":
			m.adjust(1)
		case "left":
			m.adjust(-1)
		case "r":
			m.design = Default()
			m.notice = "Defaults restored in the preview."
		case "s", "ctrl+s":
			if err := m.design.save(); err != nil {
				m.notice = err.Error()
			} else {
				m.notice = "Saved. Press A to apply permanently on Windows."
			}
		case "e", "ctrl+e":
			dir, err := m.design.export()
			if err != nil {
				m.notice = err.Error()
			} else {
				m.notice = "Exported ./" + dir + "/   See README.txt"
			}
		case "enter":
			cmd, cleanup, err := m.design.command()
			if err != nil {
				m.notice = err.Error()
				return m, nil
			}
			return m, tea.ExecProcess(cmd, func(err error) tea.Msg { cleanup(); return returned{err} })
		}
	}
	return m, nil
}

func (m Designer) View() tea.View {
	d := m.design
	p := d.palette()
	w, h := max(1, min(70, m.width)), max(1, m.height)
	frame := w >= 48 && h >= 22
	if frame {
		w -= 6
		h -= 4
	}
	bright := lipgloss.NewStyle().Bold(true)
	mint := bright.Foreground(lipgloss.Color("#78F3AD"))
	violet := bright.Foreground(lipgloss.Color("#B6A2FF"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("#9DAABF"))
	pad := func(a, b string) string {
		return a + strings.Repeat(" ", max(1, w-lipgloss.Width(a)-lipgloss.Width(b))) + b
	}
	clock := "Off"
	if d.Clock {
		clock = "On"
	}
	lines := []string{pad(mint.Render("TermKit"), bright.Render("Terminal designer"))}
	if frame {
		lines = append(lines, "")
	}
	names := []string{"Palette", "Shell", "Layout", "Directory", "Symbol", "Clock"}
	values := []string{d.Theme, d.Shell, d.Layout, d.Directory, d.Symbol, clock}
	for i, name := range names {
		if h < 14 && i != m.focus {
			continue
		}
		a, b := dim.Render("  "+name), values[i]+"  "
		if i == m.focus {
			a = mint.Render("› " + name)
			b = mint.Render("‹ " + values[i] + " ›")
		}
		lines = append(lines, pad(a, b))
	}
	path := "TermKit"
	if d.Directory == "Full path" {
		path = "~/Projects/TermKit"
		if d.Shell == "PowerShell" {
			path = `C:\Projects\TermKit`
		}
	}
	accent, secondary := "\x1b["+rgb(p.Accent), "\x1b["+rgb(p.Secondary)
	example := d.compose(path, time.Now().Format("15:04"), accent, secondary, "\x1b[39m", "\n")
	example += "\x1b[" + rgb(p.Foreground) + "echo hello\x1b[39m"
	box := lipgloss.NewStyle().Width(w).Background(lipgloss.Color(p.Background))
	if w >= 40 {
		box = box.Padding(0, 2)
	}
	if frame {
		lines = append(lines, "", violet.Render("Preview")+"  "+dim.Render("Sample directory"))
	}
	for _, line := range strings.Split(example, "\n") {
		lines = append(lines, box.Render(ansi.Truncate(line, max(1, w-4), "…")))
	}
	if frame {
		lines = append(lines, "")
	}
	notice := m.notice
	if notice == "" {
		notice = "Try opens a temporary shell. Type exit to return."
	}
	lines = append(lines, dim.Render(notice))
	if w >= 46 {
		lines = append(lines, mint.Render("Enter")+" Try    "+mint.Render("S")+" Save    "+mint.Render("E")+" Export    "+mint.Render("R")+" Reset", mint.Render("A")+" Apply / restore    "+dim.Render("↑↓ Move   ←→ Change   Esc Back"))
	} else {
		lines = append(lines, "Enter Try   S Save   E Export", "A Apply / restore   Esc Back")
	}
	if m.managing {
		lines = []string{mint.Render("Permanent settings") + "   " + d.Theme, ""}
		for i, label := range actions {
			if i == m.action {
				label = mint.Render("› " + label)
			} else {
				label = "  " + label
			}
			lines = append(lines, label)
		}
		detail := "Affects new PowerShell sessions for this user."
		if m.action%2 == 1 {
			detail = "Affects the default Windows Terminal profile."
		}
		if m.action == 0 && d.Shell != "PowerShell" {
			detail = "Select PowerShell in the designer first."
		}
		lines = append(lines, "", dim.Render(ansi.Truncate(detail, w, "…")), "↑↓ Select   Enter Confirm   Esc Back")
		if m.notice != "" {
			lines = append(lines, "")
			lines = append(lines, strings.Split(ansi.Hardwrap(m.notice, w, false), "\n")...)
		}
	}
	if h < 6 {
		lines = lines[1:]
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, w, "…")
	}
	body := strings.Join(lines, "\n")
	if frame {
		body = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#AF93FF")).Padding(1, 2).Width(w + 6).Render(body)
	}
	return tea.NewView(body)
}
