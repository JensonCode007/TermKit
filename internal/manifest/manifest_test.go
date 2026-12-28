package manifest

import (
	"os"
	"strings"
	"testing"
)

func TestCreateValidate(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, id := range []string{"../demo", "COM1", "nul", "bad name", "Demo"} {
		if Create(id) == nil {
			t.Fatal(id)
		}
	}
	if err := Create("my-demo"); err != nil {
		t.Fatal(err)
	}
	if Create("my-demo") == nil {
		t.Fatal("overwrote existing folder")
	}
	if _, err := Read("my-demo"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("my-demo/component.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`{"id":"message","type":"text","label":"Message","default":"a","limit":-1}`,
		`{"id":"speed","type":"number","label":"Speed","default":3,"max":10,"step":2}`,
		`{"id":"color","type":"color","label":"Color","default":"red"}`,
		`{"id":"message","type":"boolean","label":"A","default":false}`,
		`{"id":"style","type":"select","label":"Style","default":"unknown"}`,
	} {
		data := strings.Replace(string(b), `"properties": [`, `"properties": [`+bad+",", 1)
		if _, err := Parse([]byte(data)); err == nil {
			t.Fatal(bad)
		}
	}
}
