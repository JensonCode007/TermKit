package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	registry "termkit.local/gallery"
	"termkit.local/gallery/internal/composer"
	"termkit.local/gallery/internal/manifest"
	"termkit.local/gallery/internal/personalize"
	"termkit.local/gallery/internal/playground"
	"termkit.local/gallery/internal/policy"
	"termkit.local/gallery/internal/remote"
	"termkit.local/gallery/internal/source"
)

var version = "dev"
var defaultRegistry string

const usage = "termkit create ID | audit DIR | origin ID | validate [DIR] | configure [DIR] | live DIR --trust\ntermkit [browse] | compose [design.json | --template ID] | export design.json | personalize | shell | list [--remote] | init | preview ID | customize [ID] | add ID [--remote] [--dry-run]\ntermkit sync [URL] [--sha256 DIGEST] | registry | version\ntermkit apply [prompt|theme] | restore [prompt|theme|all] | reset | uninstall (integrations only)"
const deps = "go get charm.land/bubbletea/v2@v2.4.1 charm.land/lipgloss/v2@v2.1.1"
const config = "{\"schemaVersion\":1,\"directory\":\"ui\"}\n"

// The host owns the event loop, including quit keys.
type preview struct{ tea.Model }

func (p preview) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && (k.String() == "esc" || k.String() == "ctrl+c") {
		return p, tea.Quit
	}
	child, cmd := p.Model.Update(msg)
	return preview{child}, cmd
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		args = []string{"browse"}
	}
	if args[0] == "help" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	switch args[0] {
	case "export":
		if len(args) != 2 {
			return errors.New("usage: termkit export design.json")
		}
		dir, err := composer.ExportFile(args[1], ".")
		if err != nil {
			return err
		}
		fmt.Println("Exported", dir)
		return nil
	case "compose":
		if len(args) == 3 && args[1] == "--template" {
			app, err := composer.Starter(args[2])
			if err != nil {
				return err
			}
			_, err = tea.NewProgram(app).Run()
			return err
		}
		if len(args) > 2 {
			return errors.New("usage: termkit compose [design.json | --template ID]")
		}
		app := composer.New()
		if len(args) == 2 {
			loaded, err := composer.Open(args[1])
			if err != nil {
				return err
			}
			app = loaded
		}
		_, err := tea.NewProgram(app).Run()
		return err
	case "audit":
		if len(args) != 2 {
			return errors.New("usage: termkit audit DIR")
		}
		if err := policy.Directory(args[1]); err != nil {
			return err
		}
		fmt.Println("Source policy passed. Review code before running it.")
		return nil
	case "origin":
		if len(args) != 2 {
			return errors.New("usage: termkit origin ID")
		}
		snap, idx, err := remote.Load()
		if err != nil {
			return err
		}
		item, ok := remote.Find(idx, args[1])
		if !ok {
			return errors.New("component missing from synced registry")
		}
		fmt.Printf("%s v%s by %s\nRegistry %s\nSnapshot SHA-256 %s\nSource SHA-256 %s\n", item.ID, item.Version, item.Author, snap.URL, snap.Hash, item.SHA256)
		if item.Origin == nil {
			fmt.Println("No source origin recorded")
		} else {
			fmt.Println("Reported origin", item.Origin)
		}
		return nil
	case "live":
		return live(args[1:])
	case "create":
		if len(args) != 2 {
			return errors.New("usage: termkit create ID")
		}
		if err := manifest.Create(args[1]); err != nil {
			return err
		}
		fmt.Println("Created", args[1])
		return nil
	case "validate", "configure":
		if len(args) > 2 {
			return errors.New("expected one component directory")
		}
		dir := "."
		if len(args) == 2 {
			dir = args[1]
		}
		spec, err := manifest.Read(dir)
		if err != nil {
			return err
		}
		if args[0] == "validate" {
			fmt.Println("Valid component structure:", spec.Slug)
			return nil
		}
		_, err = tea.NewProgram(playground.Configure(spec)).Run()
		return err
	case "apply", "restore", "reset", "uninstall":
		message, err := personalize.Manage(args)
		if message != "" {
			fmt.Println(message)
		}
		return err
	case "personalize", "shell":
		if len(args) != 1 {
			return errors.New(usage)
		}
		if args[0] == "shell" {
			return personalize.RunSaved()
		}
		_, err := tea.NewProgram(personalize.New()).Run()
		return err
	case "version", "--version":
		fmt.Println("termkit", version)
		return nil
	case "sync":
		return syncRegistry(args[1:])
	case "registry":
		return inspectRegistry()
	case "browse", "customize":
		if len(args) > 2 || args[0] == "browse" && len(args) > 1 {
			return errors.New(usage)
		}
		id := ""
		if len(args) == 2 {
			id = args[1]
		}
		app, err := playground.Open(id)
		if err != nil {
			return err
		}
		_, err = tea.NewProgram(app).Run()
		return err
	case "list":
		if len(args) > 2 || len(args) == 2 && args[1] != "--remote" {
			return errors.New(usage)
		}
		return list(len(args) == 2)
	case "preview":
		if len(args) != 2 {
			return errors.New(usage)
		}
		model, ok := registry.Models[args[1]]
		if !ok {
			return errors.New("unknown component")
		}
		_, err := tea.NewProgram(preview{model}).Run()
		return err
	case "init", "add":
		initOnly := args[0] == "init"
		dry, fromRegistry := false, false
		if initOnly && len(args) != 1 || !initOnly && len(args) < 2 {
			return errors.New(usage)
		}
		if !initOnly {
			for _, flag := range args[2:] {
				switch flag {
				case "--dry-run":
					dry = true
				case "--remote":
					fromRegistry = true
				default:
					return errors.New(usage)
				}
			}
		}
		root, err := os.OpenRoot(".")
		if err != nil {
			return err
		}
		defer root.Close()
		mod, err := root.ReadFile("go.mod")
		if err != nil || !validModule(string(mod)) {
			return errors.New("run in a Go module root with a module declaration in go.mod")
		}
		if initOnly {
			result, err := source.Create(root, "termkit.json", []byte(config), false)
			if err == nil {
				fmt.Println(result)
			}
			return err
		}
		return install(root, args[1], dry, fromRegistry)
	}
	return errors.New(usage)
}

func validModule(mod string) bool {
	for line := range strings.Lines(mod) {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" && !strings.HasPrefix(fields[1], "//") {
			return true
		}
	}
	return false
}

func install(root *os.Root, name string, dry, fromRegistry bool) error {
	var data []byte
	var err error
	if fromRegistry || registry.Models[name] == nil {
		snap, index, loadErr := remote.Load()
		if loadErr != nil {
			return loadErr
		}
		item, ok := remote.Find(index, name)
		if !ok {
			return fmt.Errorf("unknown component %q. Run termkit sync first", name)
		}
		data = []byte(item.Source)
		fmt.Printf("Registry %s\n%s v%s by %s\nSHA-256 %s\n", snap.URL, item.ID, item.Version, item.Author, item.SHA256)
		if item.Origin != nil {
			fmt.Println("Reported origin", item.Origin)
		}
	} else {
		data, err = registry.Source(name)
	}
	if err != nil {
		return err
	}
	cfg, err := root.ReadFile("termkit.json")
	var settings struct {
		SchemaVersion int
		Directory     string
	}
	if err == nil && (json.Unmarshal(cfg, &settings) != nil || settings.SchemaVersion != 1 || settings.Directory != "ui") {
		return errors.New("unsupported termkit.json, expected the default ui directory")
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	result, err := source.Write(root, name, data, dry)
	if err != nil {
		return err
	}
	fmt.Println(result)
	fmt.Println("Dependencies (run separately if needed):", deps)
	return nil
}

func syncRegistry(args []string) error {
	raw, pin := "", ""
	if len(args) > 0 && args[0] != "--sha256" {
		raw = args[0]
		args = args[1:]
	}
	if len(args) == 2 && args[0] == "--sha256" && args[1] != "" {
		pin = args[1]
	} else if len(args) != 0 {
		return errors.New(usage)
	}
	if raw == "" {
		snap, _, err := remote.Load()
		if err != nil {
			return err
		}
		raw = snap.URL
		if raw == "" {
			raw = defaultRegistry
		}
	}
	if raw == "" {
		return errors.New("first sync requires a trusted URL: termkit sync https://your-site/registry/v1/index.json")
	}
	index, hash, err := remote.Sync(raw, pin)
	if err != nil {
		return err
	}
	fmt.Printf("Synced %d components from %s\nSHA-256 %s\n", len(index.Items), raw, hash)
	return nil
}

func inspectRegistry() error {
	snap, index, err := remote.Load()
	if err != nil {
		return err
	}
	if snap.URL == "" {
		fmt.Println("Bundled components only. Use termkit sync URL to connect a registry.")
		return nil
	}
	fmt.Printf("%s\nSHA-256 %s\n%d cached components\n", snap.URL, snap.Hash, len(index.Items))
	return nil
}

func list(remoteOnly bool) error {
	_, idx, err := remote.Load()
	if err != nil && remoteOnly {
		return err
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	ids := map[string]bool{}
	if !remoteOnly {
		for id := range registry.Models {
			ids[id] = true
		}
	}
	for _, item := range idx.Items {
		ids[item.ID] = true
	}
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		if remoteOnly {
			item, _ := remote.Find(idx, id)
			fmt.Printf("%s\tv%s\t%s\n", id, item.Version, item.Name)
		} else {
			fmt.Println(id)
		}
	}
	return nil
}
