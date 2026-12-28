package composer

import (
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	registry "termkit.local/gallery"
	"termkit.local/gallery/internal/layout"
	"termkit.local/gallery/internal/playground"
)

// Export the design, leaving transient preview input out of the generated source.
func export(root string, a layout.App) (string, error) {
	files := map[string][]byte{}
	for _, name := range []string{"go.mod", "go.sum", "LICENSE", "internal/layout/layout.go"} {
		b, err := registry.PreviewSources.ReadFile(name)
		if err != nil {
			return "", err
		}
		files[name] = b
	}
	files["go.mod"] = []byte(strings.Replace(string(files["go.mod"]), "module termkit.local/gallery", "module example.com/dashboard", 1))
	var src strings.Builder
	src.WriteString(`package main
import (
 "log"
 tea "charm.land/bubbletea/v2"
 "example.com/dashboard/internal/layout"
`)
	for i, b := range a.Blocks {
		code, err := playground.ComponentSource(b.Name, b.Model)
		if err != nil {
			return "", err
		}
		files["components/"+b.Name+"/component.go"] = code
		fmt.Fprintf(&src, "widget%d \"example.com/dashboard/components/%s\"\n", i, b.Name)
	}
	fmt.Fprintf(&src, ")\nfunc main(){\n const accent = %q\n", a.Accent)
	for i := range a.Blocks {
		fmt.Fprintf(&src, "item%d:=widget%d.New()\n", i, i)
	}
	fmt.Fprintf(&src, "app:=layout.App{Root:%s,Width:80, Grid:%t, Gap:%d, Accent:accent, Blocks:[]layout.Block{\n", literal(a.Root), a.Grid, a.Gap)
	for i, b := range a.Blocks {
		fmt.Fprintf(&src, "{Name:%q,Model:item%d},\n", b.Name, i)
	}
	src.WriteString("}}\nif _,err:=tea.NewProgram(app).Run();err!=nil{log.Fatal(err)}\n}")
	code, err := format.Source([]byte(src.String()))
	if err != nil {
		return "", err
	}
	files["main.go"] = code
	dir := filepath.Join(root, "dashboard")
	for n := 2; ; n++ {
		err = os.Mkdir(dir, 0755)
		if !errors.Is(err, os.ErrExist) {
			break
		}
		dir = filepath.Join(root, fmt.Sprintf("dashboard-%d", n))
	}
	if err != nil {
		return "", err
	}
	for name, data := range files {
		path := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return "", err
		}
		if err = os.WriteFile(path, data, 0644); err != nil {
			return "", err
		}
	}
	return dir, nil
}
