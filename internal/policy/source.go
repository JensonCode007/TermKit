// Package policy applies TermKit's source submission rules without executing Go code.
// A passing scan is not proof of safe behavior.
package policy

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxBytes = 256 << 10

func Source(data []byte, test bool) (string, error) {
	if len(data) > MaxBytes || !utf8.Valid(data) || strings.IndexFunc(string(data), func(r rune) bool {
		return unicode.Is(unicode.Cf, r) && r != '\ufeff' || unicode.IsControl(r) && !strings.ContainsRune("\n\r\t", r)
	}) >= 0 {
		return "", fmt.Errorf("expected UTF-8 Go source up to 256 KiB without hidden control characters")
	}
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, "component.go", data, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	reject := func(n ast.Node, why string) (string, error) {
		return "", fmt.Errorf("line %d: %s", set.PositionFor(n.Pos(), false).Line, why)
	}
	if f.Name.Name == "main" {
		return reject(f, "executable packages are not allowed")
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "//line ") || strings.HasPrefix(c.Text, "/*line ") || strings.HasPrefix(c.Text, "// +build") {
				return reject(c, "compiler and build directives are not allowed")
			}
		}
	}
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || imp.Name != nil && (imp.Name.Name == "_" || imp.Name.Name == ".") {
			return reject(imp, "invalid, blank or dot import")
		}
		switch path {
		case "charm.land/bubbletea/v2", "charm.land/lipgloss/v2", "fmt", "strings", "time", "unicode", "unicode/utf8", "strconv", "math", "slices", "sort", "errors":
		case "testing":
			if !test {
				return reject(imp, "testing is only allowed in component_test.go")
			}
		default:
			return reject(imp, fmt.Sprintf("import %q is outside the component allowlist", path))
		}
	}
	constructor, behavior := false, false
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil {
				continue
			}
			switch d.Name.Name {
			case "init", "TestMain":
				return reject(d, "startup hooks are not allowed")
			case "New":
				constructor = d.Type.Params.NumFields() == 0 && d.Type.Results.NumFields() == 1
			}
			if strings.HasPrefix(d.Name.Name, "Test") && d.Type.Params.NumFields() == 1 && d.Body != nil {
				behavior = true
			}
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			var bad ast.Node
			ast.Inspect(d, func(n ast.Node) bool {
				switch n.(type) {
				case *ast.CallExpr, *ast.FuncLit:
					bad = n
				}
				return bad == nil
			})
			if bad != nil {
				return reject(bad, "package variables must not contain function calls or closures")
			}
		}
	}
	if test && !behavior {
		return "", fmt.Errorf("expected a Test function")
	}
	if !test && !constructor {
		return "", fmt.Errorf("expected New() with one result")
	}
	return f.Name.Name, nil
}
