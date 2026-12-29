package composer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/internal/layout"
	"termkit.local/gallery/internal/playground"
)

type design struct {
	Connections []layout.Connection `json:",omitempty"`
	Root        *layout.Split       `json:",omitempty"`
	Version     int
	Grid        bool
	Gap         int
	Accent      string
	Blocks      []block
}
type block struct {
	ID         string
	Properties map[string]string
}

func (e editor) snapshot() design {
	d := design{Version: 5, Grid: e.app.Grid, Gap: e.app.Gap, Accent: e.app.Accent, Root: e.app.Root, Connections: e.app.Connections}
	for _, b := range e.app.Blocks {
		d.Blocks = append(d.Blocks, block{b.Name, e.props[b.Name].Values()})
	}
	return d
}
func (e editor) save(root string) (string, error) {
	d := e.snapshot()
	name := "design.json"
	var f *os.File
	var err error
	for i := 2; ; i++ {
		f, err = os.OpenFile(filepath.Join(root, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if !errors.Is(err, os.ErrExist) {
			break
		}
		name = fmt.Sprintf("design-%d.json", i)
	}
	if err != nil {
		return "", err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(d)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func Open(path string) (tea.Model, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	invalid := errors.New("invalid or unsupported TermKit design")
	if !info.Mode().IsRegular() || info.Size() > 65536 {
		return nil, invalid
	}
	dec := json.NewDecoder(io.LimitReader(f, 65537))
	dec.DisallowUnknownFields()
	var d design
	if err = dec.Decode(&d); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, invalid
	}
	return restore(d)
}
func restore(d design) (tea.Model, error) {
	invalid := errors.New("invalid or unsupported TermKit design")
	index := slices.Index(colors, d.Accent)
	if len(d.Blocks) > maxPanels || d.Version < 1 || d.Version > 5 || d.Version < 4 && len(d.Connections) > 0 || d.Version == 1 && d.Root != nil || d.Version == 2 && d.Root == nil || d.Root != nil && !d.Root.Valid(len(d.Blocks)) {
		return nil, invalid
	}
	if index < 0 || d.Gap < 0 || d.Gap > 2 || len(d.Blocks) == 0 {
		return nil, invalid
	}
	e := New().(editor)
	e.app.Blocks = nil
	clear(e.props)
	e.palette, e.app.Grid, e.app.Gap = index, d.Grid, d.Gap
	for _, b := range d.Blocks {
		if _, exists := e.props[b.ID]; exists || !validName(b.ID) || d.Version < 3 && kind(b.ID) != b.ID {
			return nil, invalid
		}
		e.add(b.ID)
		p := e.props[b.ID]
		if d.Version < 5 {
			defaults := p.Values()
			for _, k := range []string{"Panel title", "Frame", "Padding", "Align"} {
				if _, ok := b.Properties[k]; !ok && b.Properties != nil {
					b.Properties[k] = defaults[k]
				}
			}
		}
		if err := p.Restore(b.Properties); err != nil {
			return nil, err
		}
		e.props[b.ID] = p
	}
	e.app.Connections = d.Connections
	if !validConnections(e.app) {
		return nil, invalid
	}
	e.app.Root = d.Root
	e.app.Focus = 0
	e.paint()
	return e, nil
}

func (e *editor) edit(msg tea.Msg) {
	id := e.app.Blocks[e.app.Focus].Name
	e.draft = e.draft.Edit(msg)
	e.render(id, e.draft)
}
func (e *editor) render(id string, p playground.Properties) {
	for i, b := range e.app.Blocks {
		if b.Name != id {
			continue
		}
		model := p.Component(e.app.Accent)
		if s, ok := model.(spinner.Spinner); ok {
			if prev, ok := b.Model.(spinner.Spinner); ok {
				s.Frame = prev.Frame
			}
			model = s
		}
		e.app.Blocks[i].Model = model
		e.app.Blocks[i].Style = p.Style()
	}
}
