package composer

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	registry "termkit.local/gallery"
	"termkit.local/gallery/community/confirm"
	"termkit.local/gallery/internal/layout"
	"termkit.local/gallery/internal/playground"
)

//go:embed templates/*.txt
var templates embed.FS

// ExportFile builds a standalone project without opening the terminal editor.
func ExportFile(path, root string) (string, error) {
	model, err := Open(path)
	if err != nil {
		return "", err
	}
	return model.(editor).export(root)
}

func (e editor) export(root string) (string, error) {
	a := e.app
	files := map[string][]byte{}
	for _, name := range []string{"go.mod", "go.sum", "LICENSE", "internal/layout/layout.go"} {
		b, err := registry.PreviewSources.ReadFile(name)
		if err != nil {
			return "", err
		}
		files[name] = b
	}
	files["go.mod"] = []byte(strings.Replace(string(files["go.mod"]), "module termkit.local/gallery", "module example.com/dashboard", 1))
	for _, name := range []string{"main.go", "logic.go", "app_test.go", "README.md"} {
		data, err := templates.ReadFile("templates/" + name + ".txt")
		if err != nil {
			return "", err
		}
		files[name] = data
	}
	snapshot, err := json.MarshalIndent(e.snapshot(), "", "  ")
	if err != nil {
		return "", err
	}
	files["design.json"] = append(snapshot, 10)
	var src strings.Builder
	src.WriteString(`package main
import (
 "example.com/dashboard/internal/layout"
`)
	for i, b := range a.Blocks {
		var code []byte
		if kind(b.Name) == "confirm" {
			code, err = registry.PreviewSources.ReadFile("community/confirm/component.go")
		} else {
			code, err = playground.ComponentSource(kind(b.Name), b.Model)
		}
		if err != nil {
			return "", err
		}
		files["components/"+b.Name+"/component.go"] = code
		fmt.Fprintf(&src, "widget%d \"example.com/dashboard/components/%s\"\n", i, b.Name)
	}
	fmt.Fprintf(&src, ")\nfunc newApp()layout.App{\n const accent = %q\n", a.Accent)
	for i := range a.Blocks {
		fmt.Fprintf(&src, "item%d:=widget%d.New()\n", i, i)
		if m, ok := a.Blocks[i].Model.(confirm.Prompt); ok {
			fmt.Fprintf(&src, "item%d.Question=%q\n", i, m.Question)
		}
	}
	fmt.Fprintf(&src, "app:=layout.App{Root:%s,Width:80, Grid:%t, Gap:%d, Accent:accent, Blocks:[]layout.Block{\n", literal(a.Root), a.Grid, a.Gap)
	for i, b := range a.Blocks {
		fmt.Fprintf(&src, "{Name:%q,Model:item%d,Style:%#v},\n", b.Name, i, b.Style)
	}
	src.WriteString("}}\n")
	src.WriteString("wire(&app)\nreturn app\n}\n")
	files["app.go"] = []byte(src.String())
	var events strings.Builder
	events.WriteString("package main\nimport (\n\"example.com/dashboard/internal/layout\"\n")
	if len(a.Connections) > 0 {
		events.WriteString("tea \"charm.land/bubbletea/v2\"\n")
		for i, b := range a.Blocks {
			fmt.Fprintf(&events, "widget%d \"example.com/dashboard/components/%s\"\n", i, b.Name)
		}
	}
	events.WriteString(")\nfunc wire(app *layout.App){\n")
	if len(a.Connections) > 0 {
		writeConnections(&events, a)
	} else {
		events.WriteString("// Add connections here or use E in the composer.\n")
	}
	events.WriteString("}\n")
	files["events.go"] = []byte(events.String())
	for name, data := range files {
		if strings.HasSuffix(name, ".go") {
			code, err := format.Source(data)
			if err != nil {
				return "", fmt.Errorf("%s: %w", name, err)
			}
			files[name] = code
		}
	}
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

// Each exported widget is a distinct Go package, including numbered copies.
func writeConnections(src *strings.Builder, a layout.App) {
	src.WriteString("app.Connections=[]layout.Connection{\n")
	for _, r := range a.Connections {
		fmt.Fprintf(src, "{Source:%q,Event:%q,Target:%q,Action:%q,Value:%d},\n", r.Source, r.Event, r.Target, r.Action, r.Value)
	}
	src.WriteString("}\napp.Fired=func(before,after tea.Model)string{switch m:=after.(type){\n")
	for i, b := range a.Blocks {
		id := kind(b.Name)
		typ := map[string]string{"confirm": "Prompt", "select": "Menu", "input": "Input", "progress": "Progress", "status": "Status"}[id]
		if typ == "" {
			continue
		}
		condition := map[string]string{"confirm": `m.Answer=="Yes"&&old.Answer!="Yes"`, "select": "m.Confirmed&&!old.Confirmed", "input": "m.Locked&&!old.Locked", "progress": "m.Percent==100&&old.Percent<100", "status": "m.Offline!=old.Offline"}[id]
		fmt.Fprintf(src, "case widget%d.%s: old:=before.(widget%d.%s);if %s{return %q}\n", i, typ, i, typ, condition, triggers[id])
	}
	src.WriteString("};return \"\"}\napp.Apply=func(b *layout.Block,r layout.Connection){switch m:=b.Model.(type){\n")
	for i, b := range a.Blocks {
		switch kind(b.Name) {
		case "progress":
			fmt.Fprintf(src, "case widget%d.Progress:m.Percent=r.Value;b.Model=m\n", i)
		case "status":
			fmt.Fprintf(src, "case widget%d.Status:if r.Action==\"Toggle\"{m.Offline=!m.Offline}else{m.Offline=r.Action==\"Offline\"};b.Model=m\n", i)
		case "spinner":
			fmt.Fprintf(src, "case widget%d.Spinner:_=m;b.Paused=r.Action==\"Pause\"\n", i)
		}
	}
	src.WriteString("}}\n")
}
