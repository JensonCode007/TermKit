package playground

import (
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"time"

	registry "termkit.local/gallery"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/internal/source"
)

// Replace only the defaults literal in the bundled component. Quoting each
// string keeps user text (including quotes and backslashes) inside Go strings.

func configuredSource(id string, settings any) ([]byte, error) {
	data, err := registry.Source(id)
	if err != nil {
		return nil, err
	}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "component.go", data, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}
		for _, spec := range group.Specs {
			value := spec.(*ast.ValueSpec)
			if len(value.Names) != 1 || value.Names[0].Name != "defaults" || len(value.Values) != 1 {
				continue
			}
			expr := value.Values[0]
			start, end := set.Position(expr.Pos()).Offset, set.Position(expr.End()).Offset
			// Go syntax formatting quotes strings and slices. Remove only the leading package qualifier.
			_, literal, found := strings.Cut(fmt.Sprintf("%#v", settings), ".")
			if !found {
				return nil, errors.New("invalid component settings")
			}
			if c, ok := settings.(spinner.Config); ok {
				literal = fmt.Sprintf("Config{\nMessage: %q,\nSpeed: %d * time.Millisecond,\nColor: %q,\nFrames: %q,\n}", c.Message, c.Speed/time.Millisecond, c.Color, c.Frames)
			}
			return format.Source([]byte(string(data[:start]) + literal + string(data[end:])))
		}
	}
	return nil, errors.New("missing component defaults")
}

func (m Model) exportSource() (string, error) {
	name := m.folder.Text
	var data []byte
	var err error
	if m.download != nil {
		data = []byte(m.download.Source)
	} else {
		data, err = configuredSource(m.id, m.settings())
	}
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return "", err
	}
	defer root.Close()
	return source.Write(root, name, data, false)
}
