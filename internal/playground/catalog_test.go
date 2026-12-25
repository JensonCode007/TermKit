package playground

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	registry "termkit.local/gallery"
)

func TestPersonalizeShortcut(t *testing.T) {
	t.Setenv("TERMKIT_HOME", t.TempDir())
	app, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	app, _ = app.Update(tea.PasteMsg{Content: "status"})
	app, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	if app.(browser).designer == nil {
		t.Fatal("F2 did not open designer")
	}
	app, _ = app.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if b := app.(browser); b.designer != nil || b.query.Text != "status" {
		t.Fatal("catalog search was lost")
	}
}

func TestPicker(t *testing.T) {
	app, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	press := func(code rune) { app, _ = app.Update(tea.KeyPressMsg{Code: code}) }
	app, _ = app.Update(tea.PasteMsg{Content: "progress"})
	press(tea.KeyEnter)
	if app.(browser).editor.id != "progress" {
		t.Fatal("wrong search match")
	}
	app, _ = app.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	press(tea.KeyEsc)
	if app.(browser).editor == nil {
		t.Fatal("cancel left editor")
	}
	press(tea.KeyEsc)
	if b := app.(browser); b.editor != nil || b.query.Text != "progress" {
		t.Fatal("lost catalog selection")
	}
	if _, err := Open("missing"); err == nil {
		t.Fatal("accepted unknown ID")
	}
}

func TestExportCatalog(t *testing.T) {
	items, err := registry.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != len(registry.Models) {
		t.Fatal("registry drift")
	}
	tmp := t.TempDir()
	for _, file := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join("..", "..", file))
		if err != nil {
			t.Fatal(err)
		}
		data = []byte(strings.Replace(string(data), "termkit.local/gallery", "example.com/consumer", 1))
		if err := os.WriteFile(filepath.Join(tmp, file), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(tmp)
	for _, item := range items {
		app, err := Open(item.ID)
		if err != nil {
			t.Fatal(err)
		}
		m := app.(Model)
		if item.ID == "spinner" || item.ID == "progress" {
			m = send(m, tea.KeyPressMsg{Code: tea.KeyRight})
		} else {
			m = send(m, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
			m = send(m, tea.PasteMsg{Content: "My \"custom\" 界"})
		}
		if item.ID == "spinner" {
			m = send(m, tea.PasteMsg{Content: "Build"})
		}
		m = send(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
		m = send(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.failed || m.saving {
			t.Fatal(item.ID, m.notice)
		}
		data, err := os.ReadFile(filepath.Join("ui", item.ID, "component.go"))
		if err != nil || strings.Contains(string(data), "termkit.local") {
			t.Fatal("invalid export", item.ID, err)
		}
		var expected string
		if item.ID == "spinner" {
			expected = m.preview.View().Content
		} else {
			expected = m.component().View().Content
		}
		check := fmt.Sprintf("package consumer\nimport (\"testing\"; c \"example.com/consumer/ui/%s\")\nfunc TestView(t *testing.T){if c.New().View().Content!=%q{t.Fatal(\"preview mismatch\")}}", item.ID, expected)
		dir := filepath.Join("verify", item.ID)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "view_test.go"), []byte(check), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "-mod=readonly", "./...")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
