package playground

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"encoding/json"
	"slices"
	"strings"
	registry "termkit.local/gallery"
	"termkit.local/gallery/internal/manifest"
)

func controls(spec manifest.Manifest) []setting {
	var fields []setting
	for _, p := range spec.Properties {
		var f setting
		switch p.Type {
		case "text":
			f = textSetting(p.Label, p.Default.(string), p.Limit)
		case "number":
			f = number(p.Label, p.Default.(int), p.Min, p.Max, p.Step)
		case "boolean":
			f = pick(p.Label, "Off", "On")
			if p.Default.(bool) {
				f.value = 1
			}
		default:
			f = pick(p.Label)
			for i, o := range p.Options {
				f.options = append(f.options, o.Label)
				if p.Default == o.Value {
					f.value = i
				}
			}
		}
		fields = append(fields, f)
	}
	return fields
}

type configuration struct {
	editor Model
	spec   manifest.Manifest
	live   *liveState
}

func Configure(spec manifest.Manifest) tea.Model {
	return configuration{editor: Model{fields: controls(spec), width: 70, height: 24}, spec: spec}
}
func (c configuration) Init() tea.Cmd {
	if c.live != nil {
		return c.live.wrap(c.live.model.Init())
	}
	return nil
}
func (c configuration) values() map[string]any {
	values := map[string]any{}
	for i, p := range c.spec.Properties {
		f := c.editor.fields[i]
		switch p.Type {
		case "text":
			values[p.ID] = f.entry.Text
		case "number":
			values[p.ID] = f.value
		case "boolean":
			values[p.ID] = f.value == 1
		default:
			values[p.ID] = p.Options[f.value].Value
		}
	}
	return values
}
func (c configuration) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if c.live != nil {
		return c.updateLive(msg)
	}
	return c.editControls(msg)
}
func (c configuration) editControls(msg tea.Msg) (tea.Model, tea.Cmd) {
	m := &c.editor
	switch e := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = e.Width, e.Height
	case tea.KeyPressMsg:
		switch e.String() {
		case "esc", "ctrl+c":
			return c, tea.Quit
		case "up", "shift+tab":
			m.focus = (m.focus + len(m.fields) - 1) % len(m.fields)
		case "tab", "down", "enter":
			m.focus = (m.focus + 1) % len(m.fields)
		case "ctrl+s":
			return c, nil
		default:
			*m = m.change(msg)
		}
	case tea.PasteMsg:
		*m = m.change(msg)
	}
	return c, nil
}
func (c configuration) View() tea.View {
	m := c.editor
	w, h := max(1, min(m.width, 76)), max(1, m.height)
	frame := w >= 42 && h >= 15
	if frame {
		w -= 6
		h -= 4
	}
	lines := []string{key.Render(c.spec.Name) + "   Form preview", ""}
	values := c.values()
	count := max(1, h-7)
	if c.live != nil {
		lines[0] = key.Render(c.spec.Name) + "   Local Go preview"
		count = max(1, h-9)
	}
	first := max(0, m.focus-count+1)
	for i := first; i < min(len(m.fields), first+count); i++ {
		f, p := m.fields[i], c.spec.Properties[i]
		b, _ := json.Marshal(values[p.ID])
		value := string(b)
		if len(f.options) > 0 {
			value = f.selected()
		}
		if p.Type == "text" {
			value = f.entry.Text
			if m.focus == i {
				value += "▏"
			}
		}
		if p.Type == "color" {
			hex := values[p.ID].(string)
			value = lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render("■ " + value + " " + hex)
		}
		lines = append(lines, m.setting(i, f.name, tail(value, max(1, w-lipgloss.Width(f.name)-8)), w))
	}
	if c.live != nil {
		return c.liveView(lines, w, h, frame)
	}
	b, _ := json.Marshal(values)
	lines = append(lines, "", label.Foreground(mint).Render("Configuration"), string(b), "", "Tab Move   ← → Adjust   Ctrl+U Clear   Esc Exit")
	return panel(lines, w, h, frame)
}

var spinnerFields, animations, spinnerColors = spinnerControls()
var sample = spinnerFields[messageField].entry.Text

func spinnerControls() ([]setting, []choice, []choice) {
	spec, err := manifest.Parse(registry.SpinnerManifest())
	if err != nil {
		panic(err)
	}
	var ordered []manifest.Property
	for i, id := range []string{"message", "style", "color", "speed"} {
		j := slices.IndexFunc(spec.Properties, func(p manifest.Property) bool { return p.ID == id })
		if j < 0 || spec.Properties[j].Type != strings.Fields("text select color number")[i] {
			panic("invalid spinner control " + id)
		}
		ordered = append(ordered, spec.Properties[j])
	}
	spec.Properties = ordered
	choices := func(p manifest.Property) []choice {
		var out []choice
		for _, o := range p.Options {
			out = append(out, choice{o.Label, o.Value})
		}
		return out
	}
	return controls(spec), choices(ordered[1]), choices(ordered[2])
}
