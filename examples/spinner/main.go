// Run with go run ./examples/spinner from the TermKit checkout.
package main

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"termkit.local/gallery/components/spinner"
)

// The lesson controls playback. The installed spinner needs no lesson code.
type lesson struct {
	model   spinner.Spinner
	playing bool
	pending bool
	step    bool
	last    string
}

func start() lesson {
	return lesson{model: spinner.New(), last: "Waiting for your first tick"}
}

// Start paused so you can inspect frame zero.
func (lesson) Init() tea.Cmd { return nil }

func (l lesson) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch key := msg.(type) {
	case tea.KeyPressMsg:
		switch key.String() {
		case "esc", "ctrl+c", "q":
			return l, tea.Quit
		case "r":
			// Keep track of any outstanding timer until its message arrives.
			reset := start()
			reset.pending = l.pending
			return reset, nil
		case "right":
			l.playing = false
			l.step = true
		case "space", " ":
			l.playing = !l.playing
			l.step = false
		default:
			return l, nil
		}
		if !l.pending && (l.playing || l.step) {
			l.pending = true
			return l, l.model.Init()
		}
		return l, nil
	}

	// Window resizes and other unrelated messages leave the spinner unchanged.
	updated, next := l.model.Update(msg)
	if next == nil {
		return l, nil
	}
	l.pending = false
	if !l.playing && !l.step {
		return l, nil
	}

	before := l.model.Frame
	l.model = updated.(spinner.Spinner)
	l.last = fmt.Sprintf("tick    %d → %d", before, l.model.Frame)
	l.step = false
	if l.playing {
		l.pending = true
		return l, next
	}
	// Withhold the next command to freeze the view after a single step.
	return l, nil
}

var green = lipgloss.NewStyle().Foreground(lipgloss.Color("#78F3AD")).Bold(true)

func (l lesson) View() tea.View {
	mode := "Paused"
	if l.playing {
		mode = "Playing"
	}
	return tea.NewView(fmt.Sprintf(
		"%s    %s\n\nModel    Frame = %d\nUpdate   %s\nView     %s\n\n→ Step    Space Play/pause    R Reset    Esc Quit\n",
		green.Render("TermKit  /  Spinner"), mode, l.model.Frame, l.last, l.model.View().Content))
}

func main() {
	if _, err := tea.NewProgram(start()).Run(); err != nil {
		log.Fatal(err)
	}
}
