package status

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var defaults = Status{Primary: "API", Secondary: "Worker", Color: "#6EE7AB", Border: "Rounded"}

type Status struct {
	Offline                           bool
	Primary, Secondary, Color, Border string
}

func (Status) Init() tea.Cmd { return nil }
func (m Status) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.Code == tea.KeySpace {
		m.Offline = !m.Offline
	}
	return m, nil
}
func (m Status) View() tea.View {
	if m.Primary == "" {
		m.Primary = defaults.Primary
	}
	if m.Secondary == "" {
		m.Secondary = defaults.Secondary
	}
	if m.Color == "" {
		m.Color = defaults.Color
	}
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color(m.Color))
	online := accent.Render("● Online")
	worker := online
	if m.Offline {
		worker = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffbd75")).Render("● Offline")
	}
	border := lipgloss.RoundedBorder()
	switch m.Border {
	case "Double":
		border = lipgloss.DoubleBorder()
	case "Square":
		border = lipgloss.NormalBorder()
	}
	name := lipgloss.NewStyle().Width(max(lipgloss.Width(m.Primary), lipgloss.Width(m.Secondary)) + 3)
	return tea.NewView(lipgloss.NewStyle().Border(border).BorderForeground(lipgloss.Color(m.Color)).Padding(0, 1).Render(name.Render(m.Primary) + online + "\n" + name.Render(m.Secondary) + worker))
}

func New() Status { return defaults }
