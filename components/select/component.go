package selectmenu

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var defaults = Menu{Title: "Select environment", Color: "#6EE7AB", Marker: "❯", Options: []string{"Production", "Staging", "Development"}}

type Menu struct {
	Title, Color, Marker string
	Options              []string
	Index                int
	Confirmed            bool
}

func (m Menu) normalized() Menu {
	if len(m.Options) == 0 {
		m.Options = defaults.Options
	}
	m.Index = max(0, min(m.Index, len(m.Options)-1))
	if m.Title == "" {
		m.Title = defaults.Title
	}
	if m.Marker == "" {
		m.Marker = defaults.Marker
	}
	if m.Color == "" {
		m.Color = defaults.Color
	}
	return m
}

func (Menu) Init() tea.Cmd { return nil }
func (m Menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m = m.normalized()
	if k, ok := msg.(tea.KeyPressMsg); ok {
		if k.String() == "enter" {
			m.Confirmed = !m.Confirmed
		}
		if !m.Confirmed {
			switch k.String() {
			case "up":
				m.Index = (m.Index + len(m.Options) - 1) % len(m.Options)
			case "down":
				m.Index = (m.Index + 1) % len(m.Options)
			}
		}
	}

	return m, nil
}
func (m Menu) View() tea.View {
	m = m.normalized()
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color(m.Color))
	if m.Confirmed {
		return tea.NewView(accent.Render("✓ " + m.Options[m.Index]))
	}
	s := m.Title + "\n"
	for i, o := range m.Options {
		if i == m.Index {
			s += accent.Render(m.Marker + " " + o)
		} else {
			s += "  " + o
		}
		s += "\n"
	}
	return tea.NewView(s)
}

func New() Menu { m := defaults; m.Options = append([]string(nil), defaults.Options...); return m }
