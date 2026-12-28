package policy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"termkit.local/gallery/internal/manifest"
)

func Directory(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	for _, e := range entries {
		name := e.Name()
		switch name {
		case "component.go", "component_test.go", "component.json", "README.md", "LICENSE":
		default:
			return fmt.Errorf("unexpected component file %q", name)
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > MaxBytes {
			return fmt.Errorf("expected regular file under 256 KiB: %s", name)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		files[name] = data
	}
	var meta struct {
		SchemaVersion                                            json.RawMessage
		Slug, Name, Category, Description, Author, Keys, Version string
	}
	if err = json.Unmarshal(files["component.json"], &meta); err != nil {
		return fmt.Errorf("component.json: %w", err)
	}
	path, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if meta.Slug != filepath.Base(path) {
		return fmt.Errorf("slug must match component directory")
	}
	for _, value := range []string{meta.Name, meta.Category, meta.Description, meta.Author, meta.Keys, meta.Version} {
		if strings.TrimSpace(value) == "" || len(value) > 256 {
			return fmt.Errorf("missing or oversized manifest metadata")
		}
	}
	if meta.SchemaVersion != nil {
		if _, err = manifest.Parse(files["component.json"]); err != nil {
			return err
		}
	}
	pkg, err := Source(files["component.go"], false)
	if err != nil {
		return fmt.Errorf("component.go: %w", err)
	}
	tests, err := Source(files["component_test.go"], true)
	if err != nil {
		return fmt.Errorf("component_test.go: %w", err)
	}
	if tests != pkg && tests != pkg+"_test" {
		return fmt.Errorf("test package does not match component")
	}
	return nil
}
