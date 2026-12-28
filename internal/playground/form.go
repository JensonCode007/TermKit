package playground

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"termkit.local/gallery/components/input"
	"termkit.local/gallery/components/progress"
	"termkit.local/gallery/components/select"
	"termkit.local/gallery/components/status"
)

// Each editor returns a real component model. Its fields become the exported defaults.
type setting struct {
	name                   string
	entry                  input.Input
	options                []string
	value, low, high, step int
}

func textSetting(name, s string, limit int) setting {
	return setting{name: name, entry: input.Input{Text: s, Limit: limit}}
}
func number(name string, v, low, high, step int) setting {
	return setting{name: name, value: v, low: low, high: high, step: step}
}
func pick(name string, opts ...string) setting { return setting{name: name, options: opts} }
func (f setting) selected() string             { return f.options[f.value] }
func (f setting) text(fallback string) string {
	if strings.TrimSpace(f.entry.Text) == "" {
		return fallback
	}
	return f.entry.Text
}

func fieldsFor(id string) []setting {
	var fields []setting
	switch id {
	case "progress":
		p := progress.New()
		fields = []setting{number("Percent", p.Percent, 0, 100, 5), number("Width", p.Width, 8, 40, 2), number("Step", p.Step, 1, 20, 1), pick("Style", "Block", "Line", "ASCII")}
	case "input":
		i := input.New()
		fields = []setting{textSetting("Label", i.Label, 24), textSetting("Initial text", "", 48), number("Limit", i.Limit, 1, 48, 1), pick("Prompt", i.Prompt, ">", "→", "$")}
	case "select":
		s := selectmenu.New()
		fields = []setting{textSetting("Title", s.Title, 28), textSetting("Options", strings.Join(s.Options, ", "), 96), pick("Marker", s.Marker, ">", "→", "•")}
	case "status":
		s := status.New()
		fields = []setting{textSetting("Service", s.Primary, 16), textSetting("Worker", s.Secondary, 16), pick("Worker state", "Online", "Offline"), pick("Border", s.Border, "Double", "Square")}
	default:
		return nil
	}
	names := make([]string, len(colors))
	for i, c := range colors {
		names[i] = c.name
	}
	return append(fields, pick("Color", names...))
}

func (m Model) settings() any {
	if m.id == "spinner" {
		return m.preview.Config
	}
	return m.component()
}

func (m Model) component() tea.Model {
	f := m.fields
	return m.componentWithColor(colors[f[len(f)-1].value].value)
}
func (m Model) componentWithColor(color string) tea.Model {
	f := m.fields
	switch m.id {
	case "progress":
		p := progress.New()
		p.Percent, p.Width, p.Step, p.Color = f[0].value, f[1].value, f[2].value, color
		switch f[3].selected() {
		case "Line":
			p.Filled, p.Empty = "━", "─"
		case "ASCII":
			p.Filled, p.Empty = "#", "-"
		}
		return p
	case "input":
		i := input.New()
		i.Label, i.Limit, i.Prompt, i.Color = f[0].text(i.Label), f[2].value, f[3].selected(), color
		r := []rune(f[1].entry.Text)
		i.Text = string(r[:min(len(r), i.Limit)])
		return i
	case "select":
		s := selectmenu.New()
		s.Title, s.Marker, s.Color = f[0].text(s.Title), f[2].selected(), color
		var options []string
		for _, option := range strings.Split(f[1].entry.Text, ",") {
			if o := strings.TrimSpace(option); o != "" {
				options = append(options, o)
			}
		}
		if len(options) > 0 {
			s.Options = options
		}
		return s
	case "status":
		s := status.New()
		s.Primary, s.Secondary, s.Offline, s.Border, s.Color = f[0].text(s.Primary), f[1].text(s.Secondary), f[2].value == 1, f[3].selected(), color
		return s
	}
	panic("unregistered editor")
}

func (m Model) change(msg tea.Msg) Model {
	m.fields = slices.Clone(m.fields)
	k := ""
	if key, ok := msg.(tea.KeyPressMsg); ok {
		k = key.String()
	}
	n := len(m.fields) + 1
	switch k {
	case "tab", "down":
		m.focus = (m.focus + 1) % n
	case "shift+tab", "up":
		m.focus = (m.focus + n - 1) % n
	case "ctrl+s":
		m.saving = true
	case "enter":
		if m.focus == n-1 {
			m.saving = true
		} else {
			m.focus++
		}
	default:
		if m.focus == n-1 {
			return m
		}
		field := &m.fields[m.focus]
		if field.entry.Limit > 0 {
			if k == "ctrl+u" {
				field.entry.Text = ""
			} else {
				updated, _ := field.entry.Update(msg)
				field.entry = updated.(input.Input)
			}
		} else if k == "right" || k == "left" {
			delta := 1
			if k == "left" {
				delta = -1
			}
			if count := len(field.options); count > 0 {
				field.value = (field.value + delta + count) % count
			} else {
				field.value = max(field.low, min(field.high, field.value+delta*field.step))
			}
		}
	}
	return m
}

func (m Model) formView() tea.View {
	w := max(1, min(m.width, 64))
	frame := w >= 42 && m.height >= 18
	inner, limit := w, m.height
	if frame {
		inner -= 6
		limit -= 4
	}
	title := row(key.Render("TermKit"), label.Render(m.title), inner)
	exit := "Esc Quit"
	if m.fromCatalog {
		exit = "Esc Back"
	}
	help := "Tab Move   ← → Adjust   " + exit
	action := key.Render("Ctrl+S") + " Export Go"
	var rows []string
	if m.saving {
		rows = []string{key.Render("Export Go source"), "ui/" + tail(m.folder.Text, max(1, inner-17)) + "▏/component.go", muted.Render("Relative to the current directory")}
		action = "Enter Save   Esc Back"
		help = "Ctrl+U Clear folder"
	} else {
		for i, f := range m.fields {
			value := fmt.Sprint(f.value)
			if len(f.options) > 0 {
				value = f.selected()
			}
			if f.name == "Color" {
				c := colors[f.value]
				value = label.Foreground(lipgloss.Color(c.value)).Render("■ " + value + " " + c.value)
			}
			if f.entry.Limit > 0 {
				value = tail(f.entry.Text, max(1, inner-len(f.name)-5))
				name := muted.Render("  " + f.name)
				if i == m.focus {
					name = key.Render("› " + f.name)
					value += label.Foreground(cyan).Render("▏")
				}
				rows = append(rows, row(name, value, inner))
			} else {
				rows = append(rows, m.setting(i, f.name, value, inner))
			}
		}
		if m.focus == len(m.fields) {
			action = key.Render("› Enter  Export Go")
		}
		if m.focus < len(m.fields) && m.fields[m.focus].entry.Limit > 0 {
			help = "Tab Move   Ctrl+U Clear   " + exit
		}
		if m.id == "select" && m.focus == 1 {
			help = "Comma separates options   Ctrl+U Clear"
		}
	}
	status := label.Foreground(mint).Render(m.notice)
	if m.failed {
		status = label.Foreground(lipgloss.Color("#FF91AA")).Render(m.notice)
	}
	lines := append([]string{title, ""}, rows...)
	lines = append(lines, "", label.Foreground(mint).Render("Live preview"))
	preview := strings.Split(strings.TrimSuffix(m.component().View().Content, "\n"), "\n")
	space := limit - len(lines) - 3
	if space < 1 {
		if m.saving {
			lines = rows[:2]
		} else if m.focus < len(rows) {
			lines = []string{rows[m.focus]}
		} else {
			lines = nil
		}
		space = max(0, limit-len(lines)-3)
	}
	for i, s := range preview {
		if i >= space {
			break
		}
		if i == space-1 && len(preview) > space {
			s = fmt.Sprintf("+ %d more lines", len(preview)-i)
		}
		lines = append(lines, "  "+s)
	}
	if m.notice != "" || len(lines)+3 <= limit {
		lines = append(lines, status)
	}
	lines = append(lines, action, muted.Render(help))
	return panel(lines, inner, limit, frame)
}

func panel(lines []string, inner, limit int, frame bool) tea.View {
	lines = lines[:min(len(lines), max(1, limit))]
	for i, s := range lines {
		lines[i] = ansi.Truncate(s, inner, "…")
	}
	body := strings.Join(lines, "\n")
	if frame {
		body = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(violet).Padding(1, 2).Width(inner + 6).Render(body)
	}
	return tea.NewView(body)
}
