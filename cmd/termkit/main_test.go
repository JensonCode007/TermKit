package main

import (
	tea "charm.land/bubbletea/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	registry "termkit.local/gallery"
	"testing"
)

func TestInstall(t *testing.T) {
	t.Chdir(t.TempDir())
	if run([]string{"add", "spinner"}) == nil {
		t.Fatal("missing module accepted")
	}
	if err := os.WriteFile("go.mod", []byte("module example.com/test\n"), 0644); err != nil {
		t.Fatal(err)
	}
	must := func(args ...string) {
		t.Helper()
		if err := run(args); err != nil {
			t.Fatal(err)
		}
	}
	must("add", "spinner", "--dry-run")
	if _, err := os.Stat("ui"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("dry run changed filesystem")
	}
	must("init")
	for name, model := range registry.Models {
		must("add", name)
		must("add", name)
		path := filepath.Join("ui", name, "component.go")
		if err := os.WriteFile(path, []byte("edited"), 0644); err != nil {
			t.Fatal(err)
		}
		if run([]string{"add", name}) == nil {
			t.Fatal("accepted existing edit")
		}
		if data, _ := os.ReadFile(path); string(data) != "edited" {
			t.Fatal("lost edit")
		}
		_, cmd := (preview{model}).Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		if cmd == nil {
			t.Fatal("preview should quit")
		}
	}
	if run([]string{"add", "../other"}) == nil {
		t.Fatal("invalid name accepted")
	}
}
