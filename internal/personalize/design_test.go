package personalize

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestDesigner(t *testing.T) {
	t.Setenv("TERMKIT_HOME", t.TempDir())
	m := New()
	press := func(code rune) { next, _ := m.Update(tea.KeyPressMsg{Code: code}); m = next.(Designer) }
	press(tea.KeyRight)
	if m.design.Theme != "Lagoon" {
		t.Fatal(m.design)
	}
	for range 5 {
		press(tea.KeyDown)
	}
	press(tea.KeyRight)
	if !m.design.Clock {
		t.Fatal("clock unchanged")
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("TERMKIT_HOME"), "prompt.json")); !os.IsNotExist(err) {
		t.Fatal("preview wrote to disk")
	}
	press('s')
	d, err := Load()
	if err != nil || d != m.design {
		t.Fatal(d, err)
	}
	t.Log("\n" + ansi.Strip(m.View().Content))
	for _, size := range []tea.WindowSizeMsg{{Width: 70, Height: 24}, {Width: 48, Height: 22}, {Width: 24, Height: 12}, {Width: 17, Height: 6}} {
		next, _ := m.Update(size)
		view := next.View().Content
		if lipgloss.Width(view) > size.Width || lipgloss.Height(view) > size.Height {
			t.Fatalf("overflow %+v\n%s", size, view)
		}
	}
}

func TestExport(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, p := range palettes {
		d := Default()
		d.Theme = p.Name
		dir, err := d.export()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "windows-terminal.json"))
		var scheme map[string]string
		if err != nil || json.Unmarshal(data, &scheme) != nil || len(scheme) != 20 || scheme["background"] != p.Background {
			t.Fatal(scheme, err)
		}
		for _, name := range []string{"prompt.ps1", "prompt.bash", "prompt.zsh", "README.txt"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err = d.export(); err == nil {
			t.Fatal("overwriting an existing directory")
		}
	}
}

func TestOnlyKnownChoices(t *testing.T) {
	d := Default()
	d.Symbol = "bad' input"
	if _, _, err := d.command(); err == nil {
		t.Fatal("unexpected symbol allowed")
	}
	if _, err := d.export(); err == nil {
		t.Fatal("invalid setting exported")
	}
}

func TestScripts(t *testing.T) {
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			path, err := shellPath(shell)
			if err != nil {
				t.Skip(err)
			}
			var script strings.Builder
			d := Default()
			d.Shell = shell
			d.Clock = true
			for _, layout := range layouts {
				d.Layout = layout
				script.WriteString(d.script(shell))
				switch shell {
				case "PowerShell":
					script.WriteString("prompt\n")
				case "Bash":
					script.WriteString("printf '%s' \"$PS1\"\n")
				case "Zsh":
					script.WriteString("print -P \"$PROMPT\"\n")
				}
			}
			var cmd *exec.Cmd
			switch shell {
			case "PowerShell":
				cmd = exec.Command(path, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script.String())
			case "Bash":
				cmd = exec.Command(path, "--noprofile", "--norc", "-c", script.String())
			case "Zsh":
				cmd = exec.Command(path, "-f", "-c", script.String())
			}
			data, err := cmd.CombinedOutput()
			if err != nil || len(data) == 0 || !strings.Contains(string(data), "❯") {
				t.Fatalf("%v: %s", err, data)
			}
			t.Log(string(data))
		})
	}
}
