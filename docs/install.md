# Install TermKit

Download a single file from [GitHub Releases](https://github.com/JensonCode007/TermKit/releases/latest). You can browse components and design a prompt without installing Go. Compiling Go projects and running `termkit live` require Go 1.27.5 or later.

| Computer | File ending |
| --- | --- |
| Windows on Intel or AMD | windows-amd64.exe |
| Windows on ARM | windows-arm64.exe |
| Mac with Apple silicon | darwin-arm64 |
| Mac with Intel | darwin-amd64 |
| Linux on Intel or AMD | linux-amd64 |
| Linux on ARM64 | linux-arm64 |

## Check your download

Use the release from JensonCode007/TermKit. Before running the file, compare its SHA-256 digest with its entry in SHA256SUMS. In the download folder use `Get-FileHash .\termkit-v0.5.0-windows-amd64.exe` on Windows, `shasum -a 256 FILE` on macOS or `sha256sum FILE` on Linux. Substitute the actual file name. For GitHub build provenance, run `gh attestation verify FILE --repo JensonCode007/TermKit` with the GitHub CLI. The executables have no Windows or Apple code signature. If a device policy blocks the download, use the source installation or contact your administrator.

## Windows

Open the downloaded executable. Press **F2** to design your terminal and **Esc** to return. To use TermKit from any PowerShell window, rename the file to `termkit.exe`, move it to a permanent folder and add that folder to your user Path. Open a new PowerShell window and run `termkit version`. If you prefer to run it from its current folder, use `.\termkit.exe personalize`.

## macOS and Linux

Open a terminal in the download folder. Replace FILE with the downloaded file name.

```sh
chmod +x ./FILE
./FILE personalize
```

For everyday use, rename the file to `termkit` and place it in a directory already on your PATH. Verify with `termkit version`.

## First steps

- Run `termkit` to browse the built-in components. Use **F2** for the [prompt designer](terminal-customization.md).
- Run `termkit sync` to refresh the local registry and `termkit list --remote` to browse cached source. Review downloaded code before running it.
- Run `termkit create my-widget` to start a [contribution](../CONTRIBUTING.md).

## Updating or removing

Close TermKit before replacing its executable. To remove a permanent Windows design, run `termkit restore all` from the same PowerShell edition before deleting the executable. `termkit uninstall` removes the managed integrations only. Remove any PATH entry you created specifically for TermKit.
