// Package playground composes the editable input and spinner in one Bubble Tea app.
package playground

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"termkit.local/gallery/components/input"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/internal/remote"
)

const (
	messageField = iota
	styleField
	colorField
	speedField
	exportField
	fieldCount
)

type choice struct{ name, value string }

var colors = []choice{
	{"Mint", spinner.New().Color}, {"Cyan", "#62D8FF"}, {"Violet", "#AF93FF"}, {"Rose", "#FF82AB"}, {"Amber", "#FFBE62"}, {"Lime", "#B5EB72"}, {"White", "#F6F7FF"},
}

type Model struct {
	download            *remote.Item
	id, title           string
	fromCatalog         bool
	fields              []setting
	field               input.Input
	preview             spinner.Spinner
	width, height       int
	focus, style, color int
	saving              bool
	folder              input.Input
	notice              string
	failed              bool
}

func New() Model {
	style, color := spinnerFields[styleField].value, spinnerFields[colorField].value
	preview := spinner.NewWithConfig(spinner.Config{Message: sample, Color: spinnerColors[color].value, Frames: animations[style].value, Speed: time.Duration(spinnerFields[speedField].value) * time.Millisecond})
	return Model{id: "spinner", title: "Spinner", style: style, color: color, field: input.Input{Limit: spinnerFields[messageField].entry.Limit}, preview: preview, width: 64, height: 24, folder: input.Input{Text: "spinner", Limit: 32}}
}

func (m Model) Init() tea.Cmd {
	if m.id != "spinner" {
		return nil
	}
	return m.preview.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = event.Width, event.Height
	case tea.KeyPressMsg:
		k := event.String()
		if k == "ctrl+c" || (k == "esc" && !m.saving) {
			return m, tea.Quit
		}
		m.notice, m.failed = "", false
		if m.saving {
			switch k {
			case "esc":
				m.saving = false
			case "enter":
				result, err := m.exportSource()
				if err != nil {
					m.notice, m.failed = err.Error(), true
				} else {
					m.saving = false
					m.notice = result
				}
			case "ctrl+u":
				m.folder.Text = ""
			default:
				m = m.edit(msg)
			}
			return m, nil
		}
		if m.id != "spinner" {
			if m.download != nil {
				m.saving = k == "ctrl+s" || k == "enter"
				return m, nil
			}
			return m.change(event), nil
		}
		switch k {
		case "ctrl+s":
			m.saving = true
		case "tab", "down":
			m.focus = (m.focus + 1) % fieldCount
		case "shift+tab", "up":
			m.focus = (m.focus + fieldCount - 1) % fieldCount
		case "left":
			m.adjust(-1)
		case "right":
			m.adjust(1)
		case "enter":
			if m.focus == exportField {
				m.saving = true
			} else {
				m.focus++
			}
		case "ctrl+u":
			if m.focus == messageField {
				m.field.Text = ""
				m.preview.Message = sample
			}
		default:
			m = m.edit(msg)
		}
	case tea.PasteMsg:
		if m.download != nil && !m.saving {
			return m, nil
		}
		if m.id != "spinner" && !m.saving {

			return m.change(event), nil
		}
		m.notice, m.failed = "", false
		m = m.edit(msg)
	default:
		if m.id != "spinner" {
			return m, nil
		}
		// The pending timer finishes normally. Each following tick uses the new delay.
		updated, next := m.preview.Update(msg)
		m.preview = updated.(spinner.Spinner)
		return m, next
	}
	return m, nil
}

func (m *Model) adjust(delta int) {
	switch m.focus {
	case styleField:
		m.style = (m.style + len(animations) + delta) % len(animations)
		m.preview.Frames = animations[m.style].value
		m.preview.Frame = 0
	case colorField:
		m.color = (m.color + len(spinnerColors) + delta) % len(spinnerColors)
		m.preview.Color = spinnerColors[m.color].value
	case speedField:
		f := spinnerFields[speedField]
		m.preview.Speed = time.Duration(max(f.low, min(f.high, int(m.preview.Speed.Milliseconds())+delta*f.step))) * time.Millisecond
	}
}

func (m Model) edit(msg tea.Msg) Model {
	if m.saving {
		updated, _ := m.folder.Update(msg)
		m.folder = updated.(input.Input)
	} else if m.focus == messageField {
		updated, _ := m.field.Update(msg)
		m.field = updated.(input.Input)
		m.preview.Message = m.field.Text
		if m.field.Text == "" {
			m.preview.Message = sample
		}
	}
	return m
}

var (
	violet = lipgloss.Color("#AF93FF")
	mint   = lipgloss.Color("#65EAB9")
	cyan   = lipgloss.Color("#62D8FF")
	muted  = lipgloss.NewStyle().Foreground(lipgloss.Color("#97A6C1"))
	label  = lipgloss.NewStyle().Bold(true)
	key    = label.Foreground(violet)
)

func row(left, right string, width int) string {
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return ansi.Truncate(left, width, "")
	}
	return left + strings.Repeat(" ", gap) + right
}

func tail(text string, width int) string {
	if extra := lipgloss.Width(text) - width; extra > 0 {
		text = ansi.TruncateLeft(text, extra, "")
		if lipgloss.Width(text) > width {
			text = ansi.TruncateLeft(text, 2, "")
		}
	}
	return text
}

func (m Model) setting(id int, name, value string, width int) string {
	if m.focus == id && !m.saving {
		return row(key.Render("› "+name), key.Render("‹ ")+value+key.Render(" ›"), width)
	}
	return row(muted.Render("  "+name), value+"  ", width)
}

func (m Model) View() tea.View {
	if m.download != nil {
		return m.downloadView()
	}
	if m.id != "spinner" {
		return m.formView()
	}
	width := max(1, min(m.width, 64))
	full := width >= 42 && m.height >= 20
	inner := width
	if full {
		inner -= 6
	}
	accent := label.Foreground(lipgloss.Color(m.preview.Color))
	cursor := label.Foreground(cyan).Render("▏")
	visible := m.preview
	room := inner - 5
	if !full && inner >= 26 {
		room = inner - 9
	}
	visible.Message = tail(m.preview.Message, max(1, room))
	preview := visible.View().Content
	text := visible.Message
	editing := m.focus == messageField && !m.saving
	if m.field.Text == "" {
		text = muted.Render(text)
		if editing {
			text = cursor + text
		}
	} else if editing {
		text += cursor
	}
	title := row(key.Render("TermKit"), label.Render("Spinner Playground"), inner)
	count := fmt.Sprintf("%d/%d", utf8.RuneCountInString(m.field.Text), m.field.Limit)
	heading := muted.Render(spinnerFields[messageField].name)
	if editing {
		heading = label.Foreground(cyan).Render(spinnerFields[messageField].name)
	}
	field := text
	if full {
		border := lipgloss.Color("#56617D")
		if editing {
			border = cyan
		}
		field = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(0, 1).Width(inner).Render(text)
	}
	style := animations[m.style]
	color := spinnerColors[m.color]
	swatch := accent.Render("■ " + color.name)
	if inner >= 36 {
		swatch += " " + muted.Render(color.value)
	}
	speed := fmt.Sprintf("%d ms", m.preview.Speed.Milliseconds())
	if inner >= 36 {
		f := spinnerFields[speedField]
		steps := (int(m.preview.Speed.Milliseconds()) - f.low) * 12 / (f.high - f.low)
		speed = key.Render(strings.Repeat("━", steps)+"◆") + muted.Render(strings.Repeat("─", 12-steps)) + "  " + speed
	}
	symbols := []rune(style.value)
	settings := []string{
		m.setting(styleField, spinnerFields[styleField].name, style.name+"  "+string(symbols[:min(3, len(symbols))]), inner),
		m.setting(colorField, spinnerFields[colorField].name, swatch, inner),
		m.setting(speedField, spinnerFields[speedField].name, speed, inner),
	}
	save := key.Render("Ctrl+S") + " Export Go"
	if m.focus == exportField {
		save = key.Render("› Enter  Export Go")
	}
	help := muted.Render("Tab Move   ← → Adjust   Esc Quit")
	if inner >= 50 {
		help = muted.Render("Tab Move   ← → Adjust   Ctrl+U Clear   Esc Quit")
	}
	status := label.Foreground(mint).Render(m.notice)
	if m.failed {
		status = label.Foreground(lipgloss.Color("#FF91AA")).Render(m.notice)
	}
	lines := []string{title, "", row(heading, muted.Render(count), inner), field, ""}
	if m.saving {
		lines = append(lines, key.Render("Export Go source"), "ui/"+tail(m.folder.Text, inner-17)+cursor+"/component.go", muted.Render("Relative to the current directory"))
		help = muted.Render("Enter Save   Ctrl+U Clear   Esc Back")
		save = muted.Render("Existing edits are protected")
	} else {
		lines = append(lines, settings...)
	}
	lines = append(lines, "", accent.Render("Live preview"), "  "+preview, "", save, help)
	if m.notice != "" {
		lines[len(lines)-3] = status
	}
	if !full {
		if m.saving {
			lines = []string{key.Render("Export Go source"), tail("ui/"+m.folder.Text+cursor, inner), "/component.go", status, "Enter Save   Esc Back", "Ctrl+U Clear", preview}
		} else {
			controls := []string{heading + " " + text, settings[0], settings[1], settings[2], save}
			if m.height < 10 || inner < 26 {
				active := controls[m.focus]
				if m.focus == messageField {
					active = text
				}
				lines = []string{active, preview, status, "Tab Move  ← → Adjust", "Ctrl+S Export  Esc Quit"}
			} else {
				lines = append(controls, "", preview, status, "Tab Move   ← → Adjust", "Ctrl+S Export   Esc Quit")
			}
		}
		lines = lines[:min(len(lines), max(1, m.height))]
	}
	for i, s := range lines {
		if !strings.Contains(s, "\n") {
			lines[i] = ansi.Truncate(s, inner, "…")
		}
	}
	body := strings.Join(lines, "\n")
	if m.fromCatalog {
		body = strings.ReplaceAll(body, "Esc Quit", "Esc Back")
	}
	if full {
		body = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(violet).Padding(1, 2).Width(width).Render(body)
	}
	return tea.NewView(body)
}
