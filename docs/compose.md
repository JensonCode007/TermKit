# Compose a terminal app

From the repository root, run `go run ./cmd/termkit compose`. Alternatively, run `termkit compose` from a development build in the folder where you want your new app. The composer starts with a spinner and progress bar.

1. Press **3** to add a select menu. Press **↑** to move it before the progress bar.
2. Press **C** to cycle the accent color, **S** for spacing and **G** for grid or stack. The grid stacks automatically below 78 columns.
3. Press **Enter** to try the app. Use **Tab** or **Shift+Tab** to change focus. Try the arrow keys on progress or menu, Space on status, or type into input. Press **Esc** to return to the editor.
4. Press **Ctrl+S** in the editor. Open the folder shown in the confirmation and run `go run .` with Go installed. The first run may download dependencies.

Keys **1–6** add or focus spinner, progress, select, input, status and confirmation respectively. Press **D** to duplicate the focused panel. **Delete** removes the focused component. **Esc** leaves the editor and discards the session.

Each export creates a new folder (`dashboard`, then `dashboard-2`, etc.). It includes the selected Go components, layout code, entry point, MIT license and Go module files. Edit `app.go` to set initial values. Preview interactions such as typed text are temporary. The exported app uses Bubble Tea and Lip Gloss and runs independently of TermKit.

## Reuse a component

Press **2**, then **D**, then **P**. Increase the second progress bar with **Right** and apply with **Enter**. The original stays at 70%. Press **H** then **D** to duplicate to the right, or **V** then **D** to duplicate below.

Copies inherit applied settings and get their own names, such as `progress-2`. Use Tab or click to focus a copy. Number shortcuts target the base component. The composer supports up to 32 panels. Each instance exports into its own Go package folder.

## Edit a component

Press **Tab** to focus a component, then **P** to open its properties. The canvas previews changes as you type. Use **Tab** or **Shift+Tab** to move between fields, **Ctrl+U** to clear text and the arrow keys to adjust choices and numbers. **Enter** applies the changes and **Esc** cancels them.

Choose **Theme** for a color that follows the canvas accent, or select a specific color to keep it fixed. Separate menu options with commas. Text entered in the Initial text field is saved in plain text. Keep secrets out of designs.

## Save and resume

From the canvas, press **Ctrl+D** to save an editable snapshot in the current folder. Each save uses a new filename such as `design.json` or `design-2.json`. Reopen the file shown in the confirmation with:

```powershell
go run ./cmd/termkit compose ./design.json
```

**Ctrl+S** exports Go source with the applied properties. Changes made while testing in live preview reset when you return to the editor.

## Split and resize panels

Start with the default spinner and progress bar. Press **H**, then **2** to put progress to the right of the spinner. Press **V**, then **5** to put status below progress. The spinner now occupies the full left column.

- **H** or **V** starts a split. Choose **1–6** to add a component or move an existing one with its settings intact. **Esc** cancels the choice.
- **Left / Right** decreases or increases the first panel’s share by five percentage points. The header shows the requested ratio, from 10:90 to 90:10.
- **B** cycles from the nearest divider to its parents. In the example, press **B** while status is focused to resize the full left column. **Tab** focuses the next panel and returns to its nearest divider.
- **R** switches the chosen divider between side-by-side and stacked panels. **Delete** removes the focused panel and closes its gap.
- **G** discards the split structure and returns to a regular grid or stack. Component settings remain intact. Save a snapshot first to preserve the arrangement.

Side-by-side panels need at least 24 columns each plus the gap. Narrower panels stack automatically. Content height takes priority over the requested ratio. Increasing the terminal size gives panels more room to resize.

Designs with numbered copies use version 3. The composer still opens version 1 grids and stacks and version 2 nested layouts.

## Mouse controls

In a mouse-capable terminal, click a panel to focus it or double-click its interior to edit properties. Drag the interior onto another panel to swap their positions. The destination turns amber and shows an arrow. Release outside the panels to cancel a swap.

Drag a shared border or the gap between panels to resize. The first resize converts a regular grid or stack into a nested layout that fills the canvas. Press **Esc** before releasing to cancel a drag.

Mouse editing is active on the design canvas. Use the keyboard while editing properties or testing the live preview. The exported application keeps its own keyboard controls.

## Connect components

Start with a fresh canvas. Press **3** to add a select menu, then **E** to open Connections. The selected component determines the event.

1. Press **Tab** to reach Target. Press **Right** to change spinner to progress.
2. Leave Set percent at 50 or move to Value and adjust it with the arrows.
3. Press **Enter** to save. Press **Enter** again to preview, then **Enter** to confirm the menu. Progress changes to the configured percentage.
4. Press **Esc** to return to editing. Preview changes reset. **Ctrl+D** saves the design with its connections and **Ctrl+S** exports the rules and editable handlers in events.go.

| Source | Event |
| --- | --- |
| Select menu | Confirm a choice |
| Confirmation | Answer yes |
| Text input | Submit text with Enter |
| Progress | Reach 100% from a lower value |
| Status | Toggle the worker with Space |

Targets support setting progress in five-point increments, setting the worker online or offline, toggling its state, or pausing and resuming a spinner. A paused spinner stays visible. Only direct user interactions trigger rules. An action cannot start another rule.

Use **Tab** to move between fields and **Left/Right** to cycle choices. The editor lists saved rules for the current source. Choose an existing source and target to update their rule with **Enter** or remove it with **Delete**. Use **Esc** to cancel. You can connect one source to several targets, with one rule per pair and up to 64 rules per design. Deleting a panel removes its connections. Duplicating a panel copies its settings only.

New designs use version 5. Versions 1 through 4 still open.

## Export a Go project

Press **Ctrl+S** on the canvas or run `termkit export design.json` from the directory where you want the new project. Each export creates a fresh dashboard folder. The CLI prints its name. From that folder, run `go test ./...`, then `go run .`.

| File | Purpose |
| --- | --- |
| main.go | Starts Bubble Tea and routes updates |
| app.go | Creates the layout and initializes each panel |
| events.go | Defines the connections, triggers and actions |
| logic.go | Provides a handleUpdate function for your own behavior |
| app_test.go | Checks the initial view and keyboard navigation |
| design.json | Reopens the layout, component properties and connections |
| README.md | Explains how to run, build and modify the project |

The generated package uses the module path `example.com/dashboard`. If you change it, update the imports as well. To add custom behavior, try enabling the Ctrl+R example in logic.go. The hook runs after each Bubble Tea update. Return a tea.Cmd for long-running work.

To make another version, reopen the snapshot with `termkit compose dashboard/design.json`. Direct Go edits stay in the original project. The snapshot contains only settings from the composer, including any initial text in plain text.

## Starter templates

Press **T**, choose with the arrow keys or **1–5**, and press **Enter** to replace the canvas. **Esc** cancels. **Z** restores your previous layout. To start directly from source, run `go run ./cmd/termkit compose --template deploy` at the repository root.

| Template ID | Try in preview after pressing Enter |
| --- | --- |
| monitor | Press Space to toggle the worker and update the sample CPU gauge. |
| deploy | Confirm an environment, Tab twice, then advance progress to 100% to bring the worker online. |
| installer | Press Y, Tab twice, then Right to advance installation. |
| project | Submit a name, Tab to the menu and confirm a framework. |
| system | Raise disk usage to 100% to take the sample storage worker offline. |

These are interactive examples with simulated data. They perform no actual deployments, installations or monitoring. Implement your integration in the exported logic.go file.

## Community panels

Press **6** to add the reviewed Confirmation component from community/confirm. Edit its question with **P** and connect its positive answer with **E**. In preview, press **Y** or **N** and reset with **Backspace**. This component ships with the composer. Downloaded registry packages remain source-only until integrated and reviewed.

## Styling and history

Press **P** on any panel. Tab to Panel title, Frame, Padding or Align. Use the arrow keys to pick a border, spacing or alignment. **Enter** applies the group of edits. **Esc** discards it. Titles do not change the IDs used by connections.

On the canvas, **Z** undoes and **Y** redoes up to 64 changes in this session. Each drag, template replacement or applied property form counts as one change. New edits discard redo history. Preview input and navigation do not count. Save a snapshot with **Ctrl+D** to keep your design after exit.
