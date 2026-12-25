package personalize

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func testFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

const sampleSettings = "{\n// retain this\n" + `"defaultProfile":"id","profiles":{"list":[{"guid":"id","colorScheme":{"light":"Day","dark":"Night"}},{"guid":"other","colorScheme":"Blue"}]},"schemes":[],}`

func TestReversible(t *testing.T) {
	for kind, original := range map[string]string{"prompt": "# existing profile", "theme": sampleSettings} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			path, bak := filepath.Join(dir, "target"), filepath.Join(dir, "backup")
			d := Default()
			d.Shell = "PowerShell"
			for scenario := range 3 {
				drift := scenario != 0
				put(t, path, original)
				for _, p := range palettes {
					d.Theme = p.Name
					if err := change(kind, path, bak, &d); err != nil {
						t.Fatal(err)
					}
					installed := testFile(t, path)
					if kind == "theme" {
						_, s, err := parseSettings([]byte(installed))
						if err != nil || len(s.Schemes) != 1 || s.Schemes[0]["background"] != p.Background || s.Profiles.List[0].ColorScheme != managedScheme || s.Profiles.List[1].ColorScheme != "Blue" || !strings.Contains(installed, "retain this") {
							t.Fatal(err, installed)
						}
					} else if strings.Count(installed, start) != 1 || !strings.Contains(installed, original) {
						t.Fatal(installed)
					}
				}
				if drift {
					extra := "\r\n# later"
					if kind == "theme" {
						extra = "\n// later\n"
					}
					put(t, path, testFile(t, path)+extra)
					if scenario == 2 {
						d.Theme = "Midnight"
						if err := change(kind, path, bak, &d); err != nil {
							t.Fatal(err)
						}
					}
				}
				if err := change(kind, path, bak, nil); err != nil {
					t.Fatal(err)
				}
				got := testFile(t, path)
				if !drift && got != original {
					t.Fatal(got)
				}
				if drift && (!strings.Contains(got, "later") || strings.Contains(got, "TermKit") || kind == "theme" && !strings.Contains(got, "Night")) {
					t.Fatal(got)
				}
				if _, err := os.Stat(bak); !os.IsNotExist(err) {
					t.Fatal("backup still active")
				}
			}
		})
	}
}

func TestNewProfile(t *testing.T) {
	dir := t.TempDir()
	path, bak := filepath.Join(dir, "profile.ps1"), filepath.Join(dir, "backup")
	d := Default()
	d.Shell = "PowerShell"
	if err := change("prompt", path, bak, &d); err != nil {
		t.Fatal(err)
	}
	for _, shell := range []string{"powershell", "pwsh"} {
		if exe, err := exec.LookPath(shell); err == nil {
			cmd := exec.Command(exe, "-NoProfile", "-NonInteractive", "-Command", ". $env:TEST_PROFILE; if (!(prompt).Contains([char]27)) {exit 1}")
			cmd.Env = append(os.Environ(), "TEST_PROFILE="+path)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatal(shell, string(b), err)
			}
		}
	}
	if err := change("prompt", path, bak, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("left profile behind")
	}
}

func TestConflict(t *testing.T) {
	for kind, original := range map[string]string{"theme": sampleSettings, "prompt": "# hello"} {
		dir := t.TempDir()
		path, bak := filepath.Join(dir, "target"), filepath.Join(dir, "backup")
		put(t, path, original)
		d := Default()
		d.Shell = "PowerShell"
		if err := change(kind, path, bak, &d); err != nil {
			t.Fatal(err)
		}
		edited := strings.ReplaceAll(testFile(t, path), "TermKit", "Edited")
		put(t, path, edited)
		if err := change(kind, path, bak, nil); !errors.Is(err, conflict) || testFile(t, path) != edited {
			t.Fatal(err)
		}
	}
	if _, err := promptEdit([]byte{0xff, 0xfe}, snapshot{}, nil); err == nil {
		t.Fatal("accepted UTF16")
	}
	if _, err := themeEdit(bytes.ReplaceAll([]byte(sampleSettings), []byte("[]"), []byte("[{\"name\":\"TermKit (managed)\"}]")), snapshot{}, nil); !errors.Is(err, conflict) {
		t.Fatal(err)
	}
}

func TestManageMenu(t *testing.T) {
	t.Setenv("TERMKIT_HOME", t.TempDir())
	m := New()
	for _, k := range []rune{'a', tea.KeyDown, tea.KeyEsc} {
		next, _ := m.Update(tea.KeyPressMsg{Code: k})
		m = next.(Designer)
		if k == tea.KeyDown && (!m.Managing() || m.action != 1 || !strings.Contains(m.View().Content, "Windows Terminal")) {
			t.Fatal(m)
		}
	}
	if m.Managing() {
		t.Fatal("menu stayed open")
	}
}
