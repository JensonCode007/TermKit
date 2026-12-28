package playground

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"reflect"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/components/input"
	"termkit.local/gallery/internal/manifest"
	"termkit.local/gallery/internal/source"
)

type liveState struct {
	model       tea.Model
	makeModel   func(map[string]any) tea.Model
	export      func(map[string]any) ([]byte, error)
	generation  int
	interacting bool
}

type binding struct {
	id, name string
	index    int
	duration bool
}

// Live is instantiated by the temporary runner with the contributor's Config type.
func Live[T any](spec manifest.Manifest, data []byte, makeModel func(T) tea.Model) (tea.Model, error) {
	typ := reflect.TypeFor[T]()
	if typ.Kind() != reflect.Struct {
		return nil, fmt.Errorf("Config must be a struct")
	}
	var bindings []binding
	used := map[int]bool{}
	for _, p := range spec.Properties {
		idx := -1
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "" {
				name = f.Name
			}
			if f.IsExported() && strings.EqualFold(name, p.ID) {
				if idx >= 0 {
					return nil, fmt.Errorf("ambiguous Config field for %s", p.ID)
				}
				idx = i
			}
		}
		if idx < 0 || used[idx] {
			return nil, fmt.Errorf("expected a unique exported Config field for %q", p.ID)
		}
		used[idx] = true
		f := typ.Field(idx)
		duration := f.Type == reflect.TypeFor[time.Duration]() && p.Type == "number"
		if !duration && f.Type != reflect.TypeOf(p.Default) {
			return nil, fmt.Errorf("Config.%s must have type %T", f.Name, p.Default)
		}
		bindings = append(bindings, binding{p.ID, f.Name, idx, duration})
	}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "component.go", data, 0)
	if err != nil {
		return nil, err
	}
	var body *ast.BlockStmt
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "New" {
			body = fn.Body
		}
	}
	if body == nil {
		return nil, fmt.Errorf("missing New() body")
	}
	a, b := set.Position(body.Pos()).Offset, set.Position(body.End()).Offset
	state := &liveState{}
	state.makeModel = func(values map[string]any) tea.Model {
		var cfg T
		v := reflect.ValueOf(&cfg).Elem()
		for _, field := range bindings {
			val := values[field.id]
			if field.duration {
				val = time.Duration(val.(int)) * time.Millisecond
			}
			v.Field(field.index).Set(reflect.ValueOf(val))
		}
		return makeModel(cfg)
	}
	state.export = func(values map[string]any) ([]byte, error) {
		var out strings.Builder
		out.Write(data[:a])
		out.WriteString("{return NewWithConfig(Config{\n")
		for _, field := range bindings {
			val := values[field.id]
			if field.duration {
				fmt.Fprintf(&out, "%s: %d * 1000000, // milliseconds\n", field.name, val)
			} else {
				fmt.Fprintf(&out, "%s: %#v,\n", field.name, val)
			}
		}
		out.WriteString("})}")
		out.Write(data[b:])
		return format.Source([]byte(out.String()))
	}
	c := Configure(spec).(configuration)
	c.live = state
	c.editor.folder = input.Input{Text: spec.Slug, Limit: 48}
	state.model = state.makeModel(c.values())
	return c, nil
}

type liveEvent struct {
	generation int
	msg        tea.Msg
}

func (s liveState) wrap(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg { return liveEvent{s.generation, cmd()} }
}
func (c configuration) updateLive(msg tea.Msg) (tea.Model, tea.Cmd) {
	s := *c.live
	c.live = &s
	m := &c.editor
	key := ""
	if k, ok := msg.(tea.KeyPressMsg); ok {
		key = k.String()
	}
	if key == "ctrl+c" {
		return c, tea.Quit
	}
	if e, ok := msg.(liveEvent); ok {
		if e.generation != s.generation {
			return c, nil
		}
		if batch, ok := e.msg.(tea.BatchMsg); ok {
			cmds := make([]tea.Cmd, 0, len(batch))
			for _, cmd := range batch {
				cmds = append(cmds, s.wrap(cmd))
			}
			return c, tea.Batch(cmds...)
		}
		if e.msg == nil {
			return c, nil
		}
		var cmd tea.Cmd
		s.model, cmd = s.model.Update(e.msg)
		return c, s.wrap(cmd)
	}
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
		var cmd tea.Cmd
		s.model, cmd = s.model.Update(msg)
		return c, s.wrap(cmd)
	}
	if m.saving {
		switch key {
		case "esc":
			m.saving = false
			m.notice = ""
		case "enter":
			result, err := c.saveLive()
			if err != nil {
				m.notice = err.Error()
			} else {
				m.notice = result
				m.saving = false
			}
		case "ctrl+u":
			m.folder.Text = ""
		default:
			*m = m.edit(msg)
		}
		return c, nil
	}
	switch key {
	case "ctrl+s":
		m.saving = true
		m.notice = ""
		return c, nil
	case "f2":
		s.interacting = !s.interacting
		return c, nil
	case "esc":
		if s.interacting {
			s.interacting = false
			return c, nil
		}
		return c, tea.Quit
	}
	if s.interacting {
		var cmd tea.Cmd
		s.model, cmd = s.model.Update(msg)
		return c, s.wrap(cmd)
	}
	before := c.values()
	next, _ := c.editControls(msg)
	c = next.(configuration)
	if values := c.values(); !maps.Equal(before, values) {
		c.editor.notice = ""
		s.generation++
		s.model = s.makeModel(values)
		return c, c.Init()
	}
	return c, nil
}

func (c configuration) saveLive() (string, error) {
	b, err := c.live.export(c.values())
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return "", err
	}
	defer root.Close()
	return source.Write(root, c.editor.folder.Text, b, false)
}

func (c configuration) liveView(lines []string, w, h int, frame bool) tea.View {
	m := c.editor
	help := "Tab Move   ← → Adjust   F2 Interact   Ctrl+S Export   Esc Exit"
	if c.live.interacting {
		help = "Component active   F2 Edit   Ctrl+S Export   Esc Back"
	}
	if m.saving {
		lines = []string{key.Render("Export Go source"), "ui/" + tail(m.folder.Text, max(1, w-17)) + "▏/component.go"}
		help = "Enter Save   Ctrl+U Clear folder   Esc Back"
	}
	lines = append(lines, "", label.Foreground(mint).Render("Live preview"))
	preview := strings.Split(c.live.model.View().Content, "\n")
	lines = append(lines, preview[:min(len(preview), max(1, h-len(lines)-3))]...)
	lines = append(lines, "", m.notice, muted.Render(help))
	return panel(lines, w, h, frame)
}
