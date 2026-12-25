package personalize

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Each renderer receives the same layout. Shell-native tokens refresh the time
// and current directory on every prompt, with no TermKit process per command.
func (d Design) compose(path, clock, accent, secondary, reset, newline string) string {
	start, join := "", " "
	switch d.Layout {
	case "Two lines":
		start = "╭─ "
		join = newline + secondary + "╰─ " + reset
	case "Inline":
		start = "[ "
		join = secondary + " ] " + reset
	}
	line := secondary + start
	if d.Clock {
		line += clock + "  "
	}
	return line + accent + path + reset + join + accent + d.Symbol + reset + " "
}

func rgb(hex string) string {
	v, _ := strconv.ParseUint(hex[1:], 16, 24)
	return fmt.Sprintf("38;2;%d;%d;%dm", v>>16, v>>8&255, v&255)
}

func (d Design) script(shell string) string {
	p := d.palette()
	short := d.Directory == "Folder"
	switch shell {
	case "PowerShell":
		path := "$PWD.Path"
		if short {
			path = "(Split-Path -Leaf $PWD.Path)"
		}
		// Use [char]27 for both Windows PowerShell 5.1 and PowerShell 7.
		color := func(c string) string { return "' + $esc + '[" + rgb(c) }
		body := d.compose("' + $folder + '", "' + (Get-Date -Format HH:mm) + '", color(p.Accent), color(p.Secondary), "' + $esc + '[0m", "' + [Environment]::NewLine + '")
		return "function global:prompt {\n    $esc = [char]27\n    $folder = " + path + "\n    if (!$folder) { $folder = $PWD.Path }\n    return '" + body + "'\n}\n"
	case "Bash":
		path := `\w`
		if short {
			path = `\W`
		}
		color := func(c string) string { return `\[\e[` + rgb(c) + `\]` }
		body := d.compose(path, `\A`, color(p.Accent), color(p.Secondary), `\[\e[0m\]`, `\n`)
		return "PS1='" + body + "'\n"
	case "Zsh":
		path := "%~"
		if short {
			path = "%1~"
		}
		color := func(hex string) string { return "%F{" + hex + "}" }
		return "setopt promptpercent\nPROMPT='" + d.compose(path, "%D{%H:%M}", color(p.Accent), color(p.Secondary), "%f", "\n") + "'\n"
	}
	return ""
}

func shellPath(shell string) (string, error) {
	// Windows' System32 bash.exe launches WSL and cannot read a Windows rc path.
	if runtime.GOOS == "windows" && shell == "Bash" {
		if path, err := exec.LookPath("bash"); err == nil && !strings.Contains(strings.ToLower(path), `\system32\`) {
			return path, nil
		}
		if home := os.Getenv("ProgramFiles"); filepath.IsAbs(home) {
			if path, err := exec.LookPath(filepath.Join(home, "Git", "bin", "bash.exe")); err == nil {
				return path, nil
			}
		}
		return "", fmt.Errorf("use Git Bash or run TermKit inside Linux")
	}
	names := map[string][]string{"PowerShell": {"pwsh", "powershell"}, "Bash": {"bash"}, "Zsh": {"zsh"}}
	for _, name := range names[shell] {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s was not found on PATH", shell)
}

// A disposable child shell keeps the caller's prompt and profiles untouched.
func (d Design) command() (*exec.Cmd, func(), error) {
	if err := d.validate(); err != nil {
		return nil, nil, err
	}
	path, err := shellPath(d.Shell)
	if err != nil {
		return nil, nil, err
	}
	script := d.script(d.Shell)
	if d.Shell == "PowerShell" {
		script += "if (Get-Command Set-PSReadLineOption -ErrorAction SilentlyContinue) { Set-PSReadLineOption -HistorySaveStyle SaveNothing }\n"
		return exec.Command(path, "-NoLogo", "-NoProfile", "-NoExit", "-Command", script+"Write-Host 'TermKit session. Type exit to return.'"), func() {}, nil
	}
	dir, err := os.MkdirTemp("", "termkit-session-*")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	rc := filepath.Join(dir, ".zshrc")
	if d.Shell == "Bash" {
		rc = filepath.Join(dir, "prompt.bash")
	}
	script += "printf '%s\\n' 'TermKit session. Type exit to return.'\n"
	if err = os.WriteFile(rc, []byte(script), 0600); err != nil {
		cleanup()
		return nil, nil, err
	}
	var cmd *exec.Cmd
	if d.Shell == "Bash" {
		cmd = exec.Command(path, "--noprofile", "--rcfile", filepath.ToSlash(rc), "-i")
	} else {
		cmd = exec.Command(path, "-d", "-i")
	}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if name != "ZDOTDIR" && name != "PROMPT_COMMAND" && name != "HISTFILE" {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "HISTFILE=/dev/null")
	if d.Shell == "Zsh" {
		cmd.Env = append(cmd.Env, "ZDOTDIR="+dir)
	}
	return cmd, cleanup, nil
}

func RunSaved() error {
	d, err := Load()
	if err != nil {
		return err
	}
	cmd, cleanup, err := d.command()
	if err != nil {
		return err
	}
	defer cleanup()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
