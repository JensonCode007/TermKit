// Package manifest describes editable controls without loading contributor code.
package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type Manifest struct {
	SchemaVersion                                            int
	Slug, Name, Category, Description, Keys, Author, Version string
	Properties                                               []Property
}
type Property struct {
	ID, Type, Label       string
	Default               any
	Min, Max, Step, Limit int
	Options               []Option
}
type Option struct{ Label, Value string }

var slug = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var hex = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func clean(s string) bool {
	return strings.TrimSpace(s) != "" && strings.IndexFunc(s, unicode.IsControl) < 0
}
func validID(s string) bool {
	return slug.MatchString(s) && filepath.IsLocal(s) && !regexp.MustCompile("^(con|prn|aux|nul|com[1-9]|lpt[1-9])$").MatchString(s)
}

func Parse(data []byte) (Manifest, error) {
	var m Manifest
	bad := func(reason string) (Manifest, error) { return Manifest{}, fmt.Errorf("component.json: %s", reason) }
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if !json.Valid(data) {
		return bad("invalid JSON")
	}
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, err
	}
	if m.SchemaVersion != 2 || !validID(m.Slug) || !regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$").MatchString(m.Version) {
		return bad("expected schemaVersion 2, valid slug and x.y.z version")
	}
	for key, s := range map[string]string{"name": m.Name, "category": m.Category, "description": m.Description, "keys": m.Keys, "author": m.Author} {
		if !clean(s) {
			return bad("invalid " + key)
		}
	}
	if len(m.Properties) < 1 || len(m.Properties) > 32 {
		return bad("expected 1 to 32 properties")
	}
	seen := map[string]bool{}
	for i := range m.Properties {
		p := &m.Properties[i]
		if !regexp.MustCompile("^[a-z][a-zA-Z0-9]{0,47}$").MatchString(p.ID) || seen[p.ID] || !clean(p.Label) {
			return bad("duplicate or invalid property " + p.ID)
		}
		seen[p.ID] = true
		s, isString := p.Default.(string)
		valid := false
		switch p.Type {
		case "text":
			if p.Limit == 0 {
				p.Limit = 128
			}
			valid = isString && strings.IndexFunc(s, unicode.IsControl) < 0 && p.Limit > 0 && p.Limit <= 1024 && len([]rune(s)) <= p.Limit
		case "boolean":
			_, valid = p.Default.(bool)
		case "number":
			if p.Step == 0 {
				p.Step = 1
			}
			n, ok := p.Default.(float64)
			valid = ok && p.Min >= -1000000 && p.Max <= 1000000 && p.Min < p.Max && p.Step > 0 && p.Step <= p.Max-p.Min && n == float64(int(n)) && int(n) >= p.Min && int(n) <= p.Max && (int(n)-p.Min)%p.Step == 0 && (p.Max-p.Min)%p.Step == 0
			p.Default = int(n)
		case "color", "select":
			if p.Type == "color" && len(p.Options) == 0 {
				p.Options = []Option{{s, s}, {"White", "#FFFFFF"}, {"Black", "#000000"}}
				if s == "#FFFFFF" || s == "#000000" {
					p.Options = p.Options[1:]
				}
			}
			values := map[string]bool{}
			for _, o := range p.Options {
				if !clean(o.Label) || !clean(o.Value) || values[o.Value] || p.Type == "color" && !hex.MatchString(o.Value) {
					return bad("invalid option for " + p.ID)
				}
				values[o.Value] = true
			}
			valid = values[s]
		}
		if !valid {
			return bad("invalid type, range or default for " + p.ID)
		}
	}
	return m, nil
}

func Read(dir string) (Manifest, error) {
	path, err := filepath.Abs(dir)
	if err != nil {
		return Manifest{}, err
	}
	b, err := os.ReadFile(filepath.Join(path, "component.json"))
	if err != nil {
		return Manifest{}, err
	}
	m, err := Parse(b)
	if err != nil {
		return Manifest{}, err
	}
	if m.Slug != filepath.Base(path) {
		return Manifest{}, fmt.Errorf("folder must match slug %q", m.Slug)
	}
	pkg := ""
	for _, file := range []string{"component.go", "component_test.go"} {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(path, file), nil, 0)
		if err != nil {
			return Manifest{}, err
		}
		if pkg == "" {
			pkg = f.Name.Name
		}
		if pkg == "main" || !regexp.MustCompile("^[a-z][a-z0-9_]*$").MatchString(pkg) || f.Name.Name != pkg && f.Name.Name != pkg+"_test" {
			return Manifest{}, fmt.Errorf("invalid package in %s", file)
		}
		found := false
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			if file == "component.go" {
				if fn.Name.Name == "init" {
					return Manifest{}, fmt.Errorf("remove init from component.go")
				}
				found = found || fn.Name.Name == "New" && fn.Type.Params.NumFields() == 0 && fn.Type.Results.NumFields() == 1
			} else {
				found = found || strings.HasPrefix(fn.Name.Name, "Test") && fn.Type.Params.NumFields() == 1
			}
		}
		if !found {
			return Manifest{}, fmt.Errorf("%s needs New() in the component or a Test function in tests", file)
		}
	}
	return m, nil
}
