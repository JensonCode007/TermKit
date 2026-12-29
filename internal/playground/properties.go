package playground

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"termkit.local/gallery/community/confirm"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/internal/layout"
)

// Properties shares the component editors' field definitions and key handling.
type Properties struct{ m Model }

func NewProperties(id string) Properties {
	fields := fieldsFor(id)
	if id == "confirm" {
		fields = []setting{textSetting("Question", confirm.New().Question, 64)}
	}
	if id == "spinner" {
		fields = slices.Clone(spinnerFields)
	}
	for i, f := range fields {
		if f.name == "Color" {
			fields[i].options = append(slices.Clone(f.options), "Theme")
			fields[i].value = len(f.options)
		}
	}
	fields = append(fields, textSetting("Panel title", "", 24), pick("Frame", "Rounded", "Square", "Double", "Thick"), pick("Padding", "Normal", "Compact", "Wide"), pick("Align", "Left", "Center", "Right"))
	return Properties{Model{id: id, fields: fields}}
}

func (p Properties) Edit(msg tea.Msg) Properties {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		n := len(p.m.fields)
		switch k.String() {
		case "tab", "down":
			p.m.focus = (p.m.focus + 1) % n
			return p
		case "shift+tab", "up":
			p.m.focus = (p.m.focus + n - 1) % n
			return p
		case "ctrl+s", "enter":
			return p
		}
	}
	p.m = p.m.change(msg)
	return p
}

func valueOf(f setting) string {
	if f.entry.Limit > 0 {
		return f.entry.Text
	}
	if len(f.options) > 0 {
		return f.selected()
	}
	return strconv.Itoa(f.value)
}

func (p Properties) Panel(width int) string {
	lines := []string{key.Render("Properties / " + p.m.id)}
	for i, f := range p.m.fields {
		v := valueOf(f)
		if f.entry.Limit > 0 && i == p.m.focus {
			v += "▏"
		}
		if f.name == "Delay" {
			v += " ms"
		}
		lines = append(lines, p.m.setting(i, f.name, tail(v, max(1, width-len(f.name)-9)), width))
	}
	return strings.Join(lines, "\n")
}

func (p Properties) Values() map[string]string {
	values := map[string]string{}
	for _, f := range p.m.fields {
		values[f.name] = valueOf(f)
	}
	return values
}

func (p *Properties) Restore(values map[string]string) error {
	if len(values) != len(p.m.fields) {
		return fmt.Errorf("unexpected fields for %s", p.m.id)
	}
	for i, f := range p.m.fields {
		v, ok := values[f.name]
		bad := fmt.Errorf("invalid %s property %s", p.m.id, f.name)
		if !ok {
			return bad
		}
		switch {
		case f.entry.Limit > 0:
			if len([]rune(v)) > f.entry.Limit || strings.IndexFunc(v, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
				return bad
			}
			f.entry.Text = v
		case len(f.options) > 0:
			f.value = slices.Index(f.options, v)
			if f.value < 0 {
				return bad
			}
		default:
			n, err := strconv.Atoi(v)
			if err != nil || n < f.low || n > f.high {
				return bad
			}
			f.value = n
		}
		p.m.fields[i] = f
	}
	return nil
}

func (p Properties) Style() layout.Style {
	f := p.m.fields[len(p.m.fields)-4:]
	return layout.Style{Title: f[0].entry.Text, Frame: f[1].selected(), Padding: f[2].selected(), Align: f[3].selected()}
}
func (p Properties) Component(accent string) tea.Model {
	f := p.m.fields[:len(p.m.fields)-4]
	p.m.fields = f
	if p.m.id == "confirm" {
		m := confirm.New()
		m.Question = f[0].text(m.Question)
		return m
	}
	if p.m.id == "spinner" {
		if c := f[colorField]; c.selected() != "Theme" {
			accent = spinnerColors[c.value].value
		}
		return spinner.NewWithConfig(spinner.Config{Message: f[messageField].text(sample), Frames: animations[f[styleField].value].value, Speed: time.Duration(f[speedField].value) * time.Millisecond, Color: accent})
	}
	if c := f[len(f)-1]; c.selected() != "Theme" {
		accent = colors[c.value].value
	}
	return p.m.componentWithColor(accent)
}

func ComponentSource(id string, model tea.Model) ([]byte, error) {

	if s, ok := model.(spinner.Spinner); ok {
		return configuredSource(id, s.Config)
	}
	return configuredSource(id, model)
}
