package composer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/components/progress"
	"termkit.local/gallery/internal/layout"
)

func TestConnections(t *testing.T) {
	e := New().(editor)
	for _, k := range "3e" {
		e = key(e, k)
	}
	if !strings.Contains(e.View().Content, "Confirm") {
		t.Fatal("no menu event")
	}
	e = key(e, tea.KeyEnter) // pause spinner
	e = key(key(key(key(e, 'e'), tea.KeyTab), tea.KeyRight), tea.KeyEnter)
	if len(e.app.Connections) != 2 {
		t.Fatal(e.app.Connections)
	}
	e = key(key(e, tea.KeyEnter), tea.KeyEnter)
	if !e.app.Blocks[0].Paused || e.app.Blocks[1].Model.(progress.Progress).Percent != 50 {
		t.Fatal("preview failed")
	}
	e = key(e, tea.KeyEsc)
	if e.app.Blocks[0].Paused || e.app.Blocks[1].Model.(progress.Progress).Percent != 70 {
		t.Fatal("preview leaked")
	}
	root := t.TempDir()
	path, err := e.save(root)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	e = loaded.(editor)
	if len(e.app.Connections) != 2 {
		t.Fatal("lost connections")
	}
	dir, err := e.export(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ExportFile(filepath.Join(dir, "design.json"), root)
	if err != nil || second == dir {
		t.Fatal("re-export", err)
	}
	for _, name := range []string{"main.go", "logic.go", "app.go", "events.go", "design.json", "app_test.go", "README.md"} {
		original, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || len(original) == 0 {
			t.Fatal(name, err)
		}
		copyData, err := os.ReadFile(filepath.Join(second, name))
		if err != nil || string(original) != string(copyData) {
			t.Fatal("snapshot mismatch", name, err)
		}
	}
	e = key(key(e, '3'), tea.KeyDelete)
	if len(e.app.Connections) != 0 {
		t.Fatal("dangling links")
	}
	if testing.Short() {
		return
	}
	test := `package main
import("testing";tea "charm.land/bubbletea/v2";"example.com/dashboard/components/progress";"example.com/dashboard/internal/layout")
func TestExport(t *testing.T){
 a:=newApp()
 a.Focus=2
 updated,_:=a.Update(tea.KeyPressMsg{Code:tea.KeyEnter})
 b:=updated.(layout.App).Blocks
 if !b[0].Paused||b[1].Model.(progress.Progress).Percent!=50{t.Fatal("exported actions failed")}
}`
	if err = os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(test), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-mod=readonly", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestRejectInvalidRules(t *testing.T) {
	a := New().(editor).app
	for _, r := range []layout.Connection{
		{Source: "progress", Event: "Reach 100%", Target: "spinner", Action: "Execute", Value: 0},
		{Source: "progress", Event: "Reach 100%", Target: "spinner-2", Action: "Pause", Value: 0},
		{Source: "progress", Event: "Reach 100%", Target: "progress", Action: "Set percent", Value: 50},
	} {
		a.Connections = []layout.Connection{r}
		if validConnections(a) {
			t.Fatal(r)
		}
	}
}
