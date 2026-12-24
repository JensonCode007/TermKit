package source

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

var folder = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]*$")

// Write constrains both CLIs and interactive exports to ui/<name>/component.go.
func Write(root *os.Root, name string, data []byte, dry bool) (string, error) {
	if !folder.MatchString(name) || !filepath.IsLocal(name) {
		return "", errors.New("use a folder name with letters, numbers, _ or -")
	}
	dir := filepath.Join("ui", name)
	for _, path := range []string{"ui", dir} {
		info, err := root.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			if !dry {
				if err := root.Mkdir(path, 0755); err != nil {
					return "", err
				}
			}
		} else if err != nil {
			return "", err
		} else if !info.IsDir() {
			return "", fmt.Errorf("expected a real directory at %s", path)
		}
	}
	return Create(root, filepath.Join(dir, "component.go"), data, dry)
}

// Exclusive creation protects edits even if another process creates the file first.
func Create(root *os.Root, path string, data []byte, dry bool) (string, error) {
	info, err := root.Lstat(path)
	if err == nil {
		if info.Mode().IsRegular() {
			current, err := root.ReadFile(path)
			if err == nil && bytes.Equal(current, data) {
				return "Unchanged " + path, nil
			}
		}
		return "", fmt.Errorf("refusing to overwrite %s", path)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if dry {
		return "Would create " + path, nil
	}
	file, err := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", err
	}
	return "Created " + path, nil
}
