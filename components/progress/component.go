package progress

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"strings"
)

var defaults = Progress{Percent: 70, Width: 24, Step: 5, Color: "#6EE7AB", Filled: "█", Empty: "░"}

type Progress struct {
	Percent, Width, Step int
	Color, Filled, Empty string
}

func (Progress) Init() tea.Cmd { return nil }
func (m Progress) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	step := m.Step
	if step <= 0 {
		step = defaults.Step
	}
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "left":
			m.Percent = max(0, m.Percent-step)
		case "right":
			m.Percent = min(100, m.Percent+step)
		}
	}

	return m, nil
}
func (m Progress) View() tea.View {
	if m.Width <= 0 {
		m.Width = defaults.Width
	}
	if m.Color == "" {
		m.Color = defaults.Color
	}
	if m.Filled == "" {
		m.Filled = defaults.Filled
	}
	if m.Empty == "" {
		m.Empty = defaults.Empty
	}
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color(m.Color))
	m.Percent = max(0, min(m.Percent, 100))
	n := m.Percent * m.Width / 100
	return tea.NewView(accent.Render(strings.Repeat(m.Filled, n)) + strings.Repeat(m.Empty, m.Width-n) + fmt.Sprintf("  %d%%", m.Percent))
}

func New() Progress { return defaults }
