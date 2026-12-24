package remote

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func fixture() Index {
	code := "package widget\nfunc New() int {return 1}"
	item := Item{ID: "widget", Name: "Widget", Author: "Contributor", Description: "Example", Category: "Demo", Version: "0.1.0", Package: "widget", Source: code, SHA256: Hash([]byte(code))}
	return Index{1, "bubbletea/v2", []Item{item}}
}

func TestValidation(t *testing.T) {
	for _, change := range []func(*Item){
		func(i *Item) { i.ID = "../escape" }, func(i *Item) { i.Name = "bad\x1b[0m" }, func(i *Item) { i.Source += " " }, func(i *Item) { i.Package = "other" }, func(i *Item) { i.Version = "latest" },
	} {
		idx := fixture()
		change(&idx.Items[0])
		data, _ := json.Marshal(idx)
		if _, err := Parse(data); err == nil {
			t.Fatal("accepted invalid registry")
		}
	}
	for _, raw := range []string{"http://example.org/index.json", "file:///tmp/index.json", "https://a:b@example.org/file", "https://host/file?token=x"} {
		if endpoint(raw) == nil {
			t.Fatal(raw)
		}
	}
}
func TestSyncFailurePreservesOfflineCopy(t *testing.T) {
	t.Setenv("TERMKIT_HOME", t.TempDir())
	data, _ := json.Marshal(fixture())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad":
			w.Write([]byte("{}"))
		case "/redirect":
			http.Redirect(w, r, "/", 302)
		default:
			w.Write(data)
		}
	}))
	if _, _, err := Sync(srv.URL, Hash(data)); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/bad", "/redirect"} {
		if _, _, err := Sync(srv.URL+p, ""); err == nil {
			t.Fatal(p)
		}
	}
	if _, _, err := Sync(srv.URL, Hash(nil)); err == nil {
		t.Fatal("wrong pin")
	}
	srv.Close()
	s, idx, err := Load()
	if err != nil || s.URL != srv.URL || idx.Items[0].ID != "widget" {
		t.Fatal(s, err)
	}
}
func TestPublishedIndex(t *testing.T) {
	file := "../../public/registry/v1/index.json"
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		t.Skip("run npm run registry before integration checks")
	}
	if err != nil {
		t.Fatal(err)
	}
	idx, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Find(idx, "confirm"); !ok {
		t.Fatal("missing source-only component")
	}
}
