package spinner

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Config describes the appearance of one spinner. Speed is the delay per frame.
type Config struct {
	Message string
	Speed   time.Duration
	Color   string
	Frames  string `json:"style"`
}

// The playground writes your choices here when you export.
var defaults = Config{
	Message: "Installing packages...",
	Speed:   90 * time.Millisecond,
	Color:   "#6EE7AB",
	Frames:  "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏",
}

// Spinner tracks the current frame separately from its configuration.
type Spinner struct {
	Config
	Frame int
}

func New() Spinner { return NewWithConfig(Config{}) }

func NewWithMessage(message string) Spinner { return NewWithConfig(Config{Message: message}) }

// NewWithConfig fills in omitted fields so callers can override just one setting.
func NewWithConfig(c Config) Spinner {
	if c.Message == "" {
		c.Message = defaults.Message
	}
	if c.Speed <= 0 {
		c.Speed = defaults.Speed
	}
	if c.Color == "" {
		c.Color = defaults.Color
	}
	if c.Frames == "" {
		c.Frames = defaults.Frames
	}
	return Spinner{Config: c}
}

type tick time.Time

// A tick schedules the next timer using the current speed.
func (m Spinner) Init() tea.Cmd {
	delay := m.Speed
	if delay <= 0 {
		delay = defaults.Speed
	}
	return tea.Tick(delay, func(t time.Time) tea.Msg { return tick(t) })
}

func (m Spinner) frames() []rune {
	if m.Frames == "" {
		return []rune(defaults.Frames)
	}
	return []rune(m.Frames)
}

func (m Spinner) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tick); ok {
		m.Frame = (m.Frame + 1) % len(m.frames())
		return m, m.Init()
	}
	return m, nil
}

func (m Spinner) View() tea.View {
	frames := m.frames()
	color := m.Color
	if color == "" {
		color = defaults.Color
	}
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	return tea.NewView(accent.Render(string(frames[m.Frame%len(frames)])) + " " + m.Message)
}
