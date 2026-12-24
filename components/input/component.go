package input

import (
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var defaults = Input{Label: "Project name", Color: "#6EE7AB", Limit: 24, Prompt: "❯"}

type Input struct {
	Text                 string
	Label, Color, Prompt string
	Locked               bool
	Limit                int
}

func (m Input) appendText(text string) Input {
	limit := m.Limit
	if limit <= 0 {
		limit = defaults.Limit
	}
	runes := []rune(m.Text)
	for _, r := range text {
		if len(runes) >= limit {
			break
		}
		if unicode.IsPrint(r) {
			runes = append(runes, r)
		}
	}
	m.Text = string(runes)
	return m
}

func (Input) Init() tea.Cmd { return nil }
func (m Input) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if paste, ok := msg.(tea.PasteMsg); ok && !m.Locked {
		return m.appendText(paste.Content), nil
	}
	if k, ok := msg.(tea.KeyPressMsg); ok {
		r := []rune(m.Text)
		switch {
		case k.String() == "enter":
			m.Locked = !m.Locked
		case m.Locked:
		case k.String() == "backspace" && len(r) > 0:
			m.Text = string(r[:len(r)-1])
		case k.Text != "":
			m = m.appendText(k.Text)
		}
	}

	return m, nil
}
func (m Input) View() tea.View {
	if m.Label == "" {
		m.Label = defaults.Label
	}
	if m.Prompt == "" {
		m.Prompt = defaults.Prompt
	}
	if m.Color == "" {
		m.Color = defaults.Color
	}
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color(m.Color))
	if m.Locked {
		return tea.NewView(accent.Render("✓ " + m.Text))
	}
	return tea.NewView(m.Label + "\n" + accent.Render(m.Prompt+" ") + m.Text + accent.Render("▌"))
}

func New() Input { return defaults }
