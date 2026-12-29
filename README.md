# TermKit

Build terminal interfaces in Go. Pick a component, edit it in a live preview, or arrange several panels into a working app. You own the exported Bubble Tea and Lip Gloss source. Your app runs without TermKit.

[Browse components](https://termkit-five.vercel.app/) · [Install TermKit](docs/install.md) · [Composer guide](docs/compose.md)

<img src="docs/screenshots/deployment-preview.png" width="760" alt="Deployment dashboard with Staging selected, a running spinner, 50 percent progress and service status">

## Get started

The [v0.5.0 download](https://github.com/JensonCode007/TermKit/releases/tag/v0.5.0) includes the component picker and terminal designer. For the composer and all examples below, install from source with Go 1.27.5 or later.

```sh
git clone https://github.com/JensonCode007/TermKit.git
cd TermKit
go install ./cmd/termkit
```

Make sure your [Go bin directory is on PATH](docs/install.md).

## Find a component

Run `termkit` and search by name, ID or category. Press **Enter** to open the selected component. You can also copy Go code directly from the [web gallery](https://termkit-five.vercel.app/#components).

<img src="docs/screenshots/component-picker.png" width="660" alt="Component picker with Progress Bar selected">

## Edit and export a component

Run `termkit customize progress`. Press **Tab** to move between settings and use the arrow keys to change the width, style or color. Press **Ctrl+S** to export an editable Go package into your project.

<img src="docs/screenshots/progress-editor.png" width="620" alt="Progress bar editor showing a mint block style at 70 percent">

## Create your own component

Generate a starter component, check its files and preview the controls defined in `component.json`.

```sh
termkit create greeting
termkit validate greeting
termkit configure greeting
```

<img src="docs/screenshots/create-greeting.png" width="600" alt="Greeting configuration form showing the message field and its JSON value">

Edit `greeting/component.go` to change how it works. The form preview is temporary. Follow the [contributor guide](docs/contributor-sdk.md) to add controls and test your code.

## Build a layout

Run `termkit compose` and press **T** to choose a starter. The examples use sample data. Drag a divider to resize panels, press **P** to style one, or **D** to duplicate it. Use **Z** to undo and **Y** to redo.

<img src="docs/screenshots/starter-layouts.png" width="540" alt="Five starter templates with Deployment dashboard highlighted">

## Connect components

Press **E** to choose what happens when someone interacts with a panel. In the deployment example, confirming an environment sets progress to 50%. Press **Enter** to save the connection and **Enter** again to try it.

<img src="docs/screenshots/connect-panels.png" width="490" alt="Connection from menu confirmation to a 50 percent progress update">

## Save and run your app

Press **Ctrl+D** to save a design or **Ctrl+S** to export a standalone Go project. Open the folder shown in the confirmation and run `go run .`. Add your own application behavior in `logic.go`.

<img src="docs/screenshots/export-project.png" width="760" alt="Composer showing the exported dashboard folder and run command">

## Personalize your terminal

Run `termkit personalize` or press **F2** in the picker. Choose a palette, prompt symbol, directory format and clock. Press **Enter** to try the prompt in a temporary shell. Type `exit` to return.

<img src="docs/screenshots/terminal-designer.png" width="680" alt="Terminal designer previewing a two-line PowerShell prompt in the Lagoon palette">

[Apply or restore a terminal setup](docs/terminal-customization.md)

## Phase 2 roadmap

The composer supports five templates, duplicate panels, event connections, Go export, undo, redo and panel styling. The reviewed Confirmation panel is available with **6**. Expanding the component library is next.

[Development guide](docs/development.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)
