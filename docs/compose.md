# Compose a terminal app

From the repository root, run `go run ./cmd/termkit compose`. Alternatively, run `termkit compose` from a development build in the folder where you want your new app. The composer starts with a spinner and progress bar.

1. Press **3** to add a select menu. Press **↑** to move it before the progress bar.
2. Press **C** to cycle the accent color, **S** for spacing and **G** for grid or stack. The grid stacks automatically below 78 columns.
3. Press **Enter** to try the app. Use **Tab** or **Shift+Tab** to change focus. Try the arrow keys on progress or menu, Space on status, or type into input. Press **Esc** to return to the editor.
4. Press **Ctrl+S** in the editor. Open the folder shown in the confirmation and run `go run .` with Go installed. The first run may download dependencies.

Keys **1–5** add or focus spinner, progress, select, input and status respectively. Each can appear once. **Delete** removes the focused component. **Esc** leaves the editor and discards the session.

Each export creates a new folder (`dashboard`, then `dashboard-2`, etc.). It includes the selected Go components, layout code, entry point, MIT license and Go module files. Edit `main.go` to set initial values. Preview interactions such as typed text are temporary. The exported app uses Bubble Tea and Lip Gloss and runs independently of TermKit.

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

- **H** or **V** starts a split. Choose **1–5** to add a component or move an existing one with its settings intact. **Esc** cancels the choice.
- **Left / Right** decreases or increases the first panel’s share by five percentage points. The header shows the requested ratio, from 10:90 to 90:10.
- **B** cycles from the nearest divider to its parents. In the example, press **B** while status is focused to resize the full left column. **Tab** focuses the next panel and returns to its nearest divider.
- **R** switches the chosen divider between side-by-side and stacked panels. **Delete** removes the focused panel and closes its gap.
- **G** discards the split structure and returns to a regular grid or stack. Component settings remain intact. Save a snapshot first to preserve the arrangement.

Side-by-side panels need at least 24 columns each plus the gap. Narrower panels stack automatically. Content height takes priority over the requested ratio. Increasing the terminal size gives panels more room to resize.

Nested designs use version 2 of the design format. The composer still opens version 1 grids and stacks.

## Mouse controls

In a mouse-capable terminal, click a panel to focus it or double-click its interior to edit properties. Drag the interior onto another panel to swap their positions. The destination turns amber and shows an arrow. Release outside the panels to cancel a swap.

Drag a shared border or the gap between panels to resize. The first resize converts a regular grid or stack into a nested layout that fills the canvas. Press **Esc** before releasing to cancel a drag.

Mouse editing is active on the design canvas. Use the keyboard while editing properties or testing the live preview. The exported application keeps its own keyboard controls.
