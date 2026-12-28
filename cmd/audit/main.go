// A standalone gate so reviewing submissions never imports any component.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"termkit.local/gallery/internal/policy"
	"termkit.local/gallery/internal/remote"
)

func main() {
	paths := map[string]string{}
	failed := false
	for _, root := range []string{"components", "community"} {
		entries, err := os.ReadDir(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, e := range entries {
			path := filepath.Join(root, e.Name())
			if !e.IsDir() {
				fmt.Fprintf(os.Stderr, "expected component directory %q\n", path)
				failed = true
				continue
			}
			if err := policy.Directory(path); err != nil {
				fmt.Fprintf(os.Stderr, "%q: %v\n", path, err)
				failed = true
				continue
			}
			fmt.Println("Checked", path)
			if paths[e.Name()] != "" {
				fmt.Fprintf(os.Stderr, "duplicate component %q\n", e.Name())
				failed = true
			}
			paths[e.Name()] = filepath.Join(path, "component.go")
		}
	}
	if failed {
		os.Exit(1)
	}
	if len(os.Args) > 1 {
		if err := snapshot(os.Args[1], paths); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func snapshot(path string, paths map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	idx, err := remote.Parse(data)
	if err != nil {
		return err
	}
	if len(idx.Items) != len(paths) {
		return fmt.Errorf("component count mismatch")
	}
	for _, item := range idx.Items {
		p := paths[item.ID]
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.ReplaceAll(string(raw), "\r\n", "\n") != item.Source {
			return fmt.Errorf("source mismatch for %s", item.ID)
		}
		if item.Origin != nil && item.Origin.Path != filepath.ToSlash(p) {
			return fmt.Errorf("origin path mismatch for %s", item.ID)
		}
	}
	fmt.Println("Registry matches checked sources")
	return nil
}
