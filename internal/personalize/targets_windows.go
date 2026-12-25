package personalize

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func targetPath(kind string) (string, error) {
	if kind == "theme" {
		local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
		if err != nil {
			return "", err
		}
		for _, rel := range []string{
			"Packages/Microsoft.WindowsTerminal_8wekyb3d8bbwe/LocalState/settings.json",
			"Packages/Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe/LocalState/settings.json",
			"Microsoft/Windows Terminal/settings.json",
		} {
			path := filepath.Join(local, rel)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		return "", errors.New("open Windows Terminal once to create settings.json")
	}
	docs, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		return "", err
	}
	folder := "WindowsPowerShell"
	for _, entry := range filepath.SplitList(os.Getenv("PSModulePath")) {
		if strings.EqualFold(filepath.Base(filepath.Dir(entry)), "PowerShell") {
			folder = "PowerShell"
			break
		}
	}
	return filepath.Join(docs, folder, "Microsoft.PowerShell_profile.ps1"), nil
}
