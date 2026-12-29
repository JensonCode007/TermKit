# TermKit

Build terminal interfaces with editable Go components, design a shell prompt, or assemble a working Bubble Tea application in the terminal. Exported apps use Bubble Tea and Lip Gloss without a TermKit runtime.

[Component gallery](https://termkit-five.vercel.app/) · [Install TermKit](docs/install.md) · [Composer guide](docs/compose.md)

## Visual composer

The composer is available on `main`. The v0.5.0 downloads cover component editing and terminal personalization. To try the composer, install Go 1.27.5 or later and run these commands in a new directory.

```sh
git clone https://github.com/JensonCode007/TermKit.git
cd TermKit
go run ./cmd/termkit compose
```

Press **H** then **2** to place progress beside the spinner. Press **V** then **5** to add status below progress. Drag a divider to resize, drag one panel onto another to swap them, or double-click to edit properties. Keyboard controls are available throughout.

| From the canvas | Action |
| --- | --- |
| Tab, then P | Focus a panel and edit its properties |
| Enter, then Esc | Try the components and return to editing |
| Ctrl+D | Save a JSON snapshot. Reopen it with `go run ./cmd/termkit compose design.json` |
| Ctrl+S | Export a standalone Go project. In the generated directory, run `go run .` |

Press **D** to duplicate a panel and edit each copy independently. Preview interactions are temporary. You supply the application logic in the exported project.

## Phase 2 roadmap

Press **T** to choose a [starter template](docs/compose.md#starter-templates), or run `go run ./cmd/termkit compose --template deploy`. Use **Z** to undo and **Y** to redo. In the source build, press **2**, **D**, then **P** to edit a second progress bar. Press **E** to [connect component events](docs/compose.md#connect-components) and export the behavior as Go code. Run `go run ./cmd/termkit export design.json` to [generate a standalone project](docs/compose.md#export-a-go-project) without opening the composer.

| Feature | Priority | Source build |
| --- | --- | --- |
| Starter application templates | High | Five templates |
| Component event connections | High | Available |
| Advanced Go application export | High | Available |
| Multiple instances of the same component | High | Available |
| Community components inside the composer | High | Reviewed Confirmation panel (6) |
| Undo and redo | Medium | 64 changes per session |
| Additional layout and styling controls | Medium | Titles, borders, padding and alignment |
| Larger component library | High | Planned |

## Choose your workflow

### Terminal customization

Press **F2** in the component picker or run `termkit personalize` to preview prompt colors, layout, directory and clock. On Windows, apply the PowerShell prompt and Windows Terminal theme separately. [Customization guide](docs/terminal-customization.md)

| Terminal designer | PowerShell prompt |
| --- | --- |
| ![Lagoon palette with a two-line prompt and live preview](docs/screenshots/terminal-designer.png) | ![PowerShell showing the clock and current directory](docs/screenshots/powershell-prompt.png) |

### Build a Go application

**Website** • Browse the gallery, open Source and copy the code into the displayed path in your Go module. Add the Bubble Tea and Lip Gloss dependencies below. The website uses captured Go views and simulated interactions. The copied code is the real Go component.

**Terminal** • [Download a binary](docs/install.md) or build from source. From a Windows checkout, run `.\install.ps1` in PowerShell. It builds the CLI into your user profile and adds its bin directory to your user PATH. Run it again after changing the CLI or components. On other platforms run `go install ./cmd/termkit` with Go 1.27.5 and put your Go bin directory on PATH.

In a new terminal, change to the project that will receive the files. Run `termkit` and type a name, ID or category. Arrows select a result. Enter opens the live editor. Esc returns to search. Ctrl+S opens the export prompt and Enter saves the file. Use Ctrl+U to clear a text field. To save a second variant, change the export folder.

| Component picker | Progress bar editor |
| --- | --- |
| ![Searchable list of six components with Progress Bar selected](docs/screenshots/component-picker.png) | ![Mint progress bar preview at 70 percent with adjustable settings](docs/screenshots/progress-editor.png) |

| Direct command | Settings |
| --- | --- |
| `termkit customize spinner` | Message, frames, color and delay |
| `termkit customize progress` | Percentage, width, step, bar style and color |
| `termkit customize select` | Title, comma-separated options, marker and color |
| `termkit customize input` | Label, initial text, length limit, prompt and color |
| `termkit customize status` | Service labels, worker state, border and color |

Use `termkit list` for IDs, `termkit preview ID` to interact with a built-in component, or `termkit add ID` for its editable source.

## Sync a registry

The five built-in models have native editors. A registry can deliver extra source packages such as Confirmation without reinstalling the CLI. Open the website's Docs for its sync URL. With the local gallery running on port 4173, try the following from a Go module.

```powershell
termkit sync http://127.0.0.1:4173/registry/v1/index.json
termkit registry
termkit list --remote
termkit add confirm --dry-run
termkit add confirm
```

Run `termkit sync` again to refresh the last URL. Browsing and installing then work offline. Items marked **source** open a detail view. Enter opens their export prompt. A new interactive editor requires a reviewed CLI release. For a built-in ID, `add` prefers the bundled source. Select the cached version explicitly with `termkit add spinner --remote`. Existing edits are protected. Sync only updates the cache.

Use trusted HTTPS endpoints. To verify a specific snapshot, pass `--sha256 DIGEST` to that sync using a digest obtained independently. The pin applies to that request only. Inspect generated files before building. See [Distribution](DISTRIBUTION.md) for release and hosting instructions.

## Spinner playground

Run `termkit customize spinner` from the folder where you want the Go source. Type to replace the sample message. Backspace removes a character and Ctrl+U clears the active text field.

| Keys | Action |
| --- | --- |
| Tab / Shift+Tab or Up / Down | Move between message, style, color, delay and export |
| Left / Right | Cycle styles and colors or change the frame delay in 10 ms increments. A shorter delay animates faster. |
| Ctrl+S | Open the export prompt. Edit the folder name or leave it as spinner. |
| Enter in the prompt | Save to `ui/<folder>/component.go` under the current directory |
| Esc | Cancel the prompt or quit the playground |

Export puts the current message, frames, hex color and delay in the Go file's `defaults`. Existing files with edits are protected. To save a second version, press Ctrl+U in the prompt and type another folder name. The package name stays `spinner`. Import the exported folder under your own module path and call `spinner.New()`. The dependency commands below apply to exports too. No settings file or TermKit runtime is needed.

In Go, override just the values you need with a configuration struct.

```go
s := spinner.NewWithConfig(spinner.Config{
    Message: "Building project...",
    Speed: 120 * time.Millisecond,
    Frames: "↑→↓←",
    Color: "#AF93FF",
})
```

To run directly from source, use `go run ./cmd/termkit customize spinner`.

Follow the event flow in [the playground](internal/playground/spinner.go). The parent model routes keys to the input, copies its text into the spinner's Message field and passes timer ticks to the spinner. View draws both components. Think of Update as the place where a Java Swing listener would handle an event.

## First lesson • follow one spinner tick

From the repository root, run the interactive lesson.

```powershell
go run ./examples/spinner
```

Press **Right** once. The **Model** row shows the current frame index. **Update** shows how the last tick changed the index. **View** shows the actual component output. Keep stepping until you reach frame 9. Predict the next number, then press Right again.

Press **Space** to play or pause, **r** to reset and **Esc** to quit. The lesson uses the same [spinner](components/spinner/component.go) as the CLI. Its [parent model](examples/spinner/main.go) decides when to run the next timer. Pausing only affects the animation. The example never installs packages.

After changing the Go source, run `go run ./examples/spinner` to see your edits.

## Make the spinner yours

From the repository root in PowerShell, build the CLI.

```powershell
go build -o termkit.exe ./cmd/termkit
.\termkit.exe list
.\termkit.exe preview spinner
```

Press Esc. Open [component.go](components/spinner/component.go) and follow one frame.

1. The model stores the current frame number. The zero value starts at frame 0.
2. Init schedules a tick after 90 milliseconds.
3. Update receives that tick, increments the frame number and schedules another tick. The remainder operator % wraps the last frame back to zero.
4. View reads that number and renders the corresponding symbol next to the message.

Change the message to “Starting TermKit...” and 90 to 180. Predict the effect before rebuilding the CLI and rerunning the preview. You should see the new text and half the original speed. Then change the frames string to four arrows. Keep at least one symbol.

Run the tests with `go test ./...`. Try the progress example next. Change the default Step to 10 and try the arrow keys.

## Install into your own Go module

From a folder containing go.mod, use PowerShell. The first two commands are optional.

```powershell
termkit init
termkit add spinner --dry-run
termkit add spinner
```

The installer writes ui/spinner/component.go. Identical files stay untouched and conflicting files are refused. The optional termkit.json records the current default directory. The CLI leaves go.mod alone. To add dependencies to a new module, run the following after reviewing versions.

```powershell
go get charm.land/bubbletea/v2@v2.4.1 charm.land/lipgloss/v2@v2.1.1
```

In a module named example.com/demo, this main.go runs the installed component. Change the import to match your module. Use Ctrl+C to quit.

```go
package main

import (
    "log"
    tea "charm.land/bubbletea/v2"
    "example.com/demo/ui/spinner"
)

type app struct{ tea.Model }

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "ctrl+c" {
        return a, tea.Quit
    }
    child, cmd := a.Model.Update(msg)
    return app{child}, cmd
}

func main() {
    if _, err := tea.NewProgram(app{spinner.New()}).Run(); err != nil {
        log.Fatal(err)
    }
}
```

Run go run . in that module. For multiple components the parent app decides which model receives keys. The select folder uses the package name selectmenu because select is a Go keyword.

## Explore the site

On a fresh checkout install Node 22 and Go 1.27.5. Run `npm ci` once, then `npm run dev`. Open the address printed by Next.js.

[page.tsx](app/page.tsx) reads each component's metadata and source at build time. [gallery.tsx](app/gallery.tsx) simulates the interactions in React. Browser behavior must be updated separately when Go behavior changes. Refresh after editing Go files to see changes in the source panel.

Run `npm run build` to export the site to out/. Serve that folder over HTTP. To publish on Vercel use the repository root, the build command above and the out directory.

[Install TermKit](docs/install.md) · [Contribute](CONTRIBUTING.md) · [MIT license](LICENSE)
