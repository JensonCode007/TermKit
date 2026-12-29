# Dashboard

Run `go run .` with Go 1.27.5 or later. The first run may download dependencies.
Use Tab and Shift+Tab to move between panels, and Esc to exit.
Run `go test ./...` to check navigation and `go build .` to build the executable.

## Edit the app

- `main.go` starts the Bubble Tea event loop.
- `app.go` builds the layout and initializes components.
- `events.go` contains visual connections and their handlers.
- `logic.go` is where you can add your own keyboard shortcuts and application logic.
- `components/` contains one editable Go package per panel.
- `internal/layout/` handles rendering, navigation and event dispatch.

The app runs independently of TermKit. The module path is example.com/dashboard.
If you change it, update the imports as well.

## Reopen the design

With a compatible TermKit CLI, run `termkit compose design.json` to edit the snapshot.
You can also run `termkit export design.json` to create a fresh project.
Edits made directly to Go files stay in this folder. Copy them across if you export again.
The snapshot and component defaults contain the initial text you configured in plain text.
