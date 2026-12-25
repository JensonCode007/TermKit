// Package personalize previews, exports and optionally installs terminal designs.
package personalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type Palette struct {
	Name, Background, Foreground, Accent, Secondary string
}

var palettes = []Palette{
	{"Midnight", "#090B0C", "#E8F4EF", "#78F3AD", "#AF93FF"},
	{"Lagoon", "#061C29", "#DEF6FF", "#4BE5F4", "#FFA275"},
	{"Ember", "#241519", "#FFEFE5", "#FFAE65", "#FF7A96"},
	{"Iris", "#19162C", "#F2EDFF", "#C2A7FF", "#70DFE9"},
	{"Paper", "#F6F4EF", "#292D39", "#007260", "#6941A5"},
}
var shells = []string{"PowerShell", "Bash", "Zsh"}
var layouts = []string{"Two lines", "Inline", "Minimal"}
var paths = []string{"Folder", "Full path"}
var symbols = []string{"❯", ">", "$", "→"}

type Design struct {
	Shell     string `json:"shell"`
	Theme     string `json:"theme"`
	Layout    string `json:"layout"`
	Directory string `json:"directory"`
	Symbol    string `json:"symbol"`
	Clock     bool   `json:"clock"`
}

func Default() Design {
	shell := "Bash"
	if runtime.GOOS == "windows" {
		shell = "PowerShell"
	} else if filepath.Base(os.Getenv("SHELL")) == "zsh" || runtime.GOOS == "darwin" && os.Getenv("SHELL") == "" {
		shell = "Zsh"
	}
	return Design{Shell: shell, Theme: palettes[0].Name, Layout: layouts[0], Directory: paths[0], Symbol: symbols[0]}
}

func (d Design) palette() Palette {
	for _, p := range palettes {
		if p.Name == d.Theme {
			return p
		}
	}
	return Palette{}
}

// Only built-in choices may reach the shell renderers. Never treat a setting as code.
func (d Design) validate() error {
	if d.palette().Name == "" || !slices.Contains(shells, d.Shell) || !slices.Contains(layouts, d.Layout) || !slices.Contains(paths, d.Directory) || !slices.Contains(symbols, d.Symbol) {
		return errors.New("unrecognized prompt setting")
	}
	return nil
}

func configFile() (string, error) {
	dir := os.Getenv("TERMKIT_HOME")
	if dir == "" {
		home, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, "termkit")
	}
	return filepath.Join(dir, "prompt.json"), nil
}

func Load() (Design, error) {
	file, err := configFile()
	if err != nil {
		return Default(), err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Default(), err
	}
	var d Design
	if json.Unmarshal(data, &d) != nil || d.validate() != nil {
		return Default(), errors.New("invalid saved design, showing defaults")
	}
	return d, nil
}

func (d Design) save() error {
	if err := d.validate(); err != nil {
		return err
	}
	file, err := configFile()
	if err != nil {
		return err
	}
	dir := filepath.Dir(file)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".prompt-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = errors.Join(enc.Encode(d), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}

func (p Palette) scheme() map[string]string {
	return map[string]string{
		"name": "TermKit " + p.Name, "foreground": p.Foreground, "background": p.Background, "cursorColor": p.Accent,
		"black": "#18202D", "red": "#D65369", "green": "#24AD85", "yellow": "#DAA64F", "blue": "#508CDF", "purple": "#986ADE", "cyan": "#289FAF", "white": "#CDD5DF",
		"brightBlack": "#718197", "brightRed": "#FF8295", "brightGreen": p.Accent, "brightYellow": "#FFD48A", "brightBlue": "#83BBFF", "brightPurple": p.Secondary, "brightCyan": "#6AE2F0", "brightWhite": "#FFFFFF",
	}
}

func (d Design) export() (string, error) {
	if err := d.validate(); err != nil {
		return "", err
	}
	dir := "termkit-" + strings.ToLower(d.Theme)
	if err := os.Mkdir(dir, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("%s already exists. Choose another folder", dir)
		}
		return "", err
	}
	scheme, _ := json.MarshalIndent(d.palette().scheme(), "", "  ")
	files := map[string]string{
		"windows-terminal.json": string(scheme) + "\n",
		"prompt.ps1":            "\uFEFF" + d.script("PowerShell"),
		"prompt.bash":           d.script("Bash"),
		"prompt.zsh":            d.script("Zsh"),
		"README.txt":            instructions,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			return "", err
		}
	}
	return dir, nil
}

const instructions = `Open this folder in your terminal. Inspect the matching prompt file before use.
To try it in the current session, run one of these commands.

PowerShell    . .\prompt.ps1
Bash          source ./prompt.bash
Zsh           source ./prompt.zsh

Opening a fresh shell restores your usual prompt. For an isolated session use
termkit shell after saving the design in TermKit. No profile edits are required.

Windows Terminal users can add the object in windows-terminal.json to the
schemes array in settings.json. Back up settings first, keep existing schemes,
and select the new color scheme under the profile's Appearance settings.
The file is a single scheme, not a replacement settings.json.
`
