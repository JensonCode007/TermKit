// Package confirm provides a keyboard-driven confirmation prompt.
package confirm

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Prompt struct {
	Question string
	Answer   string
}

func New() Prompt            { return Prompt{Question: "Continue with installation?"} }
func (Prompt) Init() tea.Cmd { return nil }
func (p Prompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "y", "Y":
			p.Answer = "Yes"
		case "n", "N":
			p.Answer = "No"
		case "backspace":
			p.Answer = ""
		}
	}
	return p, nil
}
func (p Prompt) View() tea.View {
	choice := p.Answer
	if choice == "" {
		choice = "[y/n]"
	}
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("#6EE7AB"))
	return tea.NewView(p.Question + " " + accent.Render(choice))
}
