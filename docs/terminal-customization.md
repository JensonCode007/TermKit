# Terminal customization

Once TermKit is on your PATH, run `termkit personalize` or press **F2** in the component picker. No Go installation is needed when using a prebuilt binary.

![Terminal designer with the Lagoon palette and a two-line PowerShell prompt](screenshots/terminal-designer.png)

## Preview and export

1. Move up and down to select a setting. Left and right change the palette, shell, layout, directory display, prompt symbol or clock.
2. Press **Enter** to try the prompt in a real child shell. The prompt uses your actual working directory. Commands run normally and can change files. Type `exit` to return to the designer.
3. Press **S** to remember the design. Next time, `termkit shell` opens that design directly. Press **R** to preview the defaults, then **S** to save them. Esc leaves the designer.
4. Press **E** to export to a new folder such as `termkit-midnight/` in the current directory. The export includes PowerShell, Bash and Zsh prompt files, a Windows Terminal scheme and instructions. Existing folders are preserved.

## Make a design permanent on Windows

Run `termkit personalize` from the PowerShell edition you normally use. Pick **PowerShell** as the shell, choose a design, then press **A**. Use the arrow keys to select **Apply PowerShell prompt** and press **Enter**. Open a new tab in that edition to see your prompt automatically. The profile contains the generated prompt function, so no background process or recurring command is needed.

![PowerShell prompt showing the time and current directory](screenshots/powershell-prompt.png)

For the background, foreground, cursor and palette, choose **Apply Windows Terminal theme** separately. This adds a managed scheme and selects it for Windows Terminal's default profile. The terminal may reformat its settings. Profile-specific color overrides can take precedence. Use either Restore option in the same menu to undo that change.

## Command reference

| Command | Effect |
| --- | --- |
| `termkit apply` | Install the saved PowerShell prompt, using defaults if nothing is saved |
| `termkit apply theme` | Apply the saved palette to Windows Terminal |
| `termkit restore prompt` | Remove the managed prompt in the same PowerShell edition |
| `termkit restore theme` | Restore the previous color scheme |
| `termkit restore all` or `termkit uninstall` | Remove both integrations and keep the CLI and saved design |
| `termkit reset` | Save designer defaults without modifying active integrations |

## Settings and backups

**Save** only writes `prompt.json`. **Apply** in the designer also saves the selected design. Reapply each integration you want to update. PowerShell must load its current-user console profile at startup. TermKit supports unsigned UTF-8 profiles and leaves execution policy alone. Use **Export** for Bash and Zsh.

TermKit stores the design under `%APPDATA%\termkit` on Windows. During use, `managed\prompt.json` and `managed\theme.json` hold separate backups containing full file contents. Keep them private. If you set `TERMKIT_HOME`, use the same private directory for apply and restore. TermKit preserves unrelated edits and stops if the managed section has conflicting edits. Restore before switching PowerShell editions or deleting the CLI.

The selected shell must be installed for a trial. On Windows, use PowerShell or Git Bash. For WSL, run a Linux build inside your distribution. Use a UTF-8 terminal with true color support for the closest match.
