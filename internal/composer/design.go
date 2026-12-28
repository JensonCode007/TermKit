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
	Root    *layout.Split `json:",omitempty"`
	Version int
	Grid    bool
	Gap     int
	Accent  string
	Blocks  []block
}
type block struct {
	ID         string
	Properties map[string]string
}

func (e editor) save(root string) (string, error) {
	d := design{Version: 1, Grid: e.app.Grid, Gap: e.app.Gap, Accent: e.app.Accent}
	if e.app.Root != nil {
		d.Version = 2
		d.Root = e.app.Root
	}
	for _, b := range e.app.Blocks {
		d.Blocks = append(d.Blocks, block{b.Name, e.props[b.Name].Values()})
	}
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
	index := slices.Index(colors, d.Accent)
	if dec.Decode(new(any)) != io.EOF || !(d.Version == 1 && d.Root == nil || d.Version == 2 && d.Root != nil && len(d.Blocks) <= len(ids) && d.Root.Valid(len(d.Blocks))) || index < 0 || d.Gap < 0 || d.Gap > 2 || len(d.Blocks) == 0 {
		return nil, invalid
	}
	e := New().(editor)
	e.app.Blocks = nil
	clear(e.props)
	e.palette, e.app.Grid, e.app.Gap = index, d.Grid, d.Gap
	for _, b := range d.Blocks {
		if _, exists := e.props[b.ID]; exists || !slices.Contains(ids, b.ID) {
			return nil, invalid
		}
		e.add(b.ID)
		p := e.props[b.ID]
		if err = p.Restore(b.Properties); err != nil {
			return nil, err
		}
		e.props[b.ID] = p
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
			s.Frame = e.clock.Frame
			e.clock = s
			model = s
		}
		e.app.Blocks[i].Model = model
	}
}
