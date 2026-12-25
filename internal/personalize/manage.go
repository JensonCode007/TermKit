package personalize

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var conflict = errors.New("managed settings changed outside TermKit. Review the backup before continuing")
var bom = []byte{0xef, 0xbb, 0xbf}

const start = "# >>> TermKit prompt >>>"
const end = "# <<< TermKit prompt <<<"

type snapshot struct {
	Path     string
	Original []byte
	Baseline []byte
	Existed  bool
	Applied  []byte
}

func readTarget(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("expected regular file at %s", path)
	}
	b, err := os.ReadFile(path)
	return b, true, err
}

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".termkit-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func promptEdit(raw []byte, previous snapshot, d *Design) ([]byte, error) {
	if !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) {
		return nil, errors.New("PowerShell profile must be UTF-8")
	}
	body := string(raw)
	if strings.Contains(body, "# SIG # Begin signature block") {
		return nil, errors.New("cannot modify a signed PowerShell profile")
	}
	if previous.Applied != nil {
		old := string(previous.Applied)
		i := strings.Index(old, start)
		if i < 2 || strings.Count(body, start) != 1 || !strings.Contains(body, old[i-2:]) {
			return nil, conflict
		}
		body = strings.Replace(body, old[i-2:], "", 1)
		if !bytes.HasPrefix(previous.Original, bom) {
			body = strings.TrimPrefix(body, string(bom))
		}
	}
	if strings.Contains(body, start) || strings.Contains(body, end) {
		return nil, conflict
	}
	if d == nil {
		return []byte(body), nil
	}
	if !strings.HasPrefix(body, string(bom)) {
		body = string(bom) + body
	}
	return []byte(body + "\r\n" + start + "\r\n" + strings.ReplaceAll(d.script("PowerShell"), "\n", "\r\n") + end + "\r\n"), nil
}

// A nil design restores the integration. Keep the original across reapplications.
func change(kind, path, backup string, d *Design) error {
	saved, active, err := readTarget(backup)
	if err != nil {
		return err
	}
	var prev snapshot
	if active {
		if json.Unmarshal(saved, &prev) != nil || !strings.EqualFold(prev.Path, path) || len(prev.Applied) == 0 {
			return fmt.Errorf("invalid backup or different profile at %s", backup)
		}
	} else if d == nil {
		return nil
	}
	raw, exists, err := readTarget(path)
	if err != nil {
		return err
	}
	if d != nil {
		if err := d.validate(); err != nil {
			return err
		}
		if kind == "prompt" && d.Shell != "PowerShell" {
			return errors.New("choose PowerShell for permanent prompts")
		}
	}
	var next []byte
	switch {
	case active && d == nil && bytes.Equal(raw, prev.Applied):
		next = prev.Original
		if prev.Baseline != nil {
			next = prev.Baseline
		}
	case kind == "prompt":
		next, err = promptEdit(raw, prev, d)
	case kind == "theme":
		next, err = themeEdit(raw, prev, d)
	default:
		return errors.New("unknown integration")
	}
	if err != nil {
		return fmt.Errorf("%s (%s): %w", kind, backup, err)
	}
	if d != nil {
		if !active {
			prev = snapshot{Path: path, Original: raw, Existed: exists}
		} else if !bytes.Equal(raw, prev.Applied) {
			// Preserve unrelated edits made between two applications.
			if kind == "prompt" {
				prev.Baseline, err = promptEdit(raw, prev, nil)
			} else {
				prev.Baseline, err = themeEdit(raw, prev, nil)
			}
			if err != nil {
				return err
			}
		}
		prev.Applied = next
		data, err := json.Marshal(prev)
		if err != nil {
			return err
		}
		if err = atomicWrite(backup, data); err != nil {
			return err
		}
	}
	// Check for edits made while preparing the backup.
	current, present, err := readTarget(path)
	if err == nil {
		switch {
		case exists != present || !bytes.Equal(current, raw):
			err = conflict
		case d == nil && !prev.Existed && len(next) == 0:
			err = os.Remove(path)
		default:
			err = atomicWrite(path, next)
		}
	}
	if err != nil && d != nil {
		if active {
			return errors.Join(err, atomicWrite(backup, saved))
		}
		return errors.Join(err, os.Remove(backup))
	}
	if err == nil && d == nil {
		return os.Remove(backup)
	}
	return err
}

func manage(kind string, d *Design) (string, error) {
	if kind != "theme" && kind != "prompt" {
		return "", errors.New("choose prompt or theme")
	}
	config, err := configFile()
	if err != nil {
		return "", err
	}
	backup := filepath.Join(filepath.Dir(config), "managed", kind+".json")
	if d == nil {
		if _, err = os.Stat(backup); os.IsNotExist(err) {
			return "No managed " + kind + ".", nil
		}
	}
	path, err := targetPath(kind)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(filepath.Dir(backup), 0700); err != nil {
		return "", err
	}
	lock := backup + ".lock"
	if err = os.Mkdir(lock, 0700); err != nil {
		return "", fmt.Errorf("cannot lock %s settings: %w", kind, err)
	}
	defer os.Remove(lock)
	if err = change(kind, path, backup, d); err != nil {
		return "", err
	}
	if d == nil {
		return "Restored " + path + ". Open a new tab.", nil
	}
	return "Applied " + kind + " to " + path + ". Open a new tab.", nil
}

func Manage(args []string) (string, error) {
	action, kind := args[0], "prompt"
	if len(args) > 2 || len(args) > 1 && (action == "reset" || action == "uninstall") {
		return "", errors.New("unexpected arguments")
	}
	if len(args) == 2 {
		kind = args[1]
	}
	switch action {
	case "reset":
		if err := Default().save(); err != nil {
			return "", err
		}
		return "Saved designer defaults. Applied settings are unchanged.", nil
	case "apply":
		d, err := Load()
		if err != nil {
			return "", err
		}
		return manage(kind, &d)
	case "restore", "uninstall":
		if action == "uninstall" || kind == "all" {
			a, e := manage("prompt", nil)
			b, f := manage("theme", nil)
			return strings.TrimSpace(a + "\n" + b), errors.Join(e, f)
		}
		return manage(kind, nil)
	}
	return "", errors.New("unknown command")
}
