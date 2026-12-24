package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"termkit.local/gallery/internal/playground"
	"termkit.local/gallery/internal/remote"
	"testing"
)

func TestSyncInstall(t *testing.T) {
	t.Setenv("TERMKIT_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	code := "package demo\nfunc New() string{return \"demo\"}"
	item := remote.Item{ID: "demo", Name: "Demo", Author: "Contributor", Description: "Example", Category: "Demo", Version: "0.1.0", Package: "demo", Source: code, SHA256: remote.Hash([]byte(code))}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(remote.Index{Schema: 1, Framework: "bubbletea/v2", Items: []remote.Item{item}})
	}))
	defer srv.Close()
	must := func(args ...string) {
		t.Helper()
		if err := run(args); err != nil {
			t.Fatal(err)
		}
	}
	must("sync", srv.URL)
	must("sync")
	srv.Close()
	must("list", "--remote")
	model, err := playground.Open("demo")
	if err != nil || !strings.Contains(model.View().Content, "Registry source") {
		t.Fatal("no source detail view", err)
	}
	if err := os.WriteFile("go.mod", []byte("module example.com/demo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	must("add", "demo", "--dry-run")
	if _, err := os.Stat("ui"); !os.IsNotExist(err) {
		t.Fatal("dry run wrote files")
	}
	must("add", "demo")
	path := filepath.Join("ui", "demo", "component.go")
	if data, err := os.ReadFile(path); err != nil || string(data) != code {
		t.Fatal("source mismatch")
	}
	if err := os.WriteFile(path, []byte("user edits"), 0644); err != nil {
		t.Fatal(err)
	}
	if run([]string{"add", "demo"}) == nil {
		t.Fatal("lost local edits")
	}
	if run([]string{"preview", "demo"}) == nil {
		t.Fatal("remote preview allowed")
	}
}
