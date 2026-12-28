// Package registry bundles reviewed source at build time. Installed files never import it.
package registry

import (
	tea "charm.land/bubbletea/v2"
	"embed"
	"encoding/json"
	"fmt"
	"sort"
	"termkit.local/gallery/components/input"
	"termkit.local/gallery/components/progress"
	"termkit.local/gallery/components/select"
	"termkit.local/gallery/components/spinner"
	"termkit.local/gallery/components/status"
)

//go:embed components/*/component.go components/*/component.json
var files embed.FS

func SpinnerManifest() []byte {
	data, err := files.ReadFile("components/spinner/component.json")
	if err != nil {
		panic(err)
	}
	return data
}

var Models = map[string]tea.Model{
	"spinner": spinner.New(), "progress": progress.New(), "select": selectmenu.New(),
	"input": input.New(), "status": status.New(),
}

func Source(name string) ([]byte, error) {
	if _, ok := Models[name]; !ok {
		return nil, fmt.Errorf("unknown component %q", name)
	}
	return files.ReadFile("components/" + name + "/component.go")
}

type Item struct {
	ID                          string `json:"slug"`
	Name, Description, Category string
}

// Catalog reads the same manifests as the website, without a network request.
func Catalog() ([]Item, error) {
	entries, err := files.ReadDir("components")
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, entry := range entries {
		id := entry.Name()
		b, err := files.ReadFile("components/" + id + "/component.json")
		if err != nil {
			return nil, err
		}
		var item Item
		if json.Unmarshal(b, &item) != nil || item.ID != id || item.Name == "" || Models[id] == nil {
			return nil, fmt.Errorf("invalid or unregistered component %q", id)
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}
