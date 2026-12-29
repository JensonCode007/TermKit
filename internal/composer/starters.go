package composer

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"fmt"
	"strings"
	"termkit.local/gallery/internal/layout"
	"termkit.local/gallery/internal/playground"
)

type starter struct {
	id, title, hint string
	panels          []block
	rules           []layout.Connection
}

func panel(id, title string, pairs ...string) block {
	values := playground.NewProperties(kind(id)).Values()
	values["Panel title"] = title
	for i := 0; i < len(pairs); i += 2 {
		values[pairs[i]] = pairs[i+1]
	}
	return block{ID: id, Properties: values}
}
func connect(source, target, action string, value int) layout.Connection {
	return layout.Connection{Source: source, Event: triggers[kind(source)], Target: target, Action: action, Value: value}
}
func starters() []starter {
	return []starter{
		{"monitor", "Server monitor", "Space toggles the worker and refreshes the load indicator.", []block{
			panel("status", "Services", "Service", "Gateway", "Worker", "Jobs", "Frame", "Double"),
			panel("progress", "CPU", "Percent", "35"),
			panel("progress-2", "Memory", "Percent", "65", "Color", "Violet"),
			panel("spinner", "Health check", "Message", "Polling services..."),
		}, []layout.Connection{connect("status", "progress", "Set percent", 50)}},
		{"deploy", "Deployment dashboard", "Confirm an environment, then advance progress to 100%.", []block{
			panel("select", "Release", "Title", "Choose environment"),
			panel("spinner", "Build", "Message", "Building release...", "Align", "Center"),
			panel("progress", "Deployment", "Percent", "0"),
			panel("status", "Cluster", "Worker state", "Offline"),
		}, []layout.Connection{connect("select", "progress", "Set percent", 50), connect("progress", "status", "Online", 0), connect("progress", "spinner", "Pause", 0)}},
		{"installer", "CLI installer", "Press Y, then Tab twice to progress. Use Right to finish.", []block{
			panel("confirm", "Installation", "Question", "Install CLI tools?"),
			panel("select", "Package", "Title", "Choose edition", "Options", "Minimal, Standard, Full"),
			panel("progress", "Installing", "Percent", "0", "Step", "10"),
			panel("spinner", "Packages", "Message", "Checking files..."),
		}, []layout.Connection{connect("confirm", "progress", "Set percent", 25), connect("progress", "spinner", "Pause", 0)}},
		{"project", "Project initializer", "Submit a name and confirm a framework to finish setup.", []block{
			panel("input", "New project", "Label", "Project name"),
			panel("select", "Framework", "Title", "Choose a framework", "Options", "Bubble Tea, tview, Plain Go"),
			panel("progress", "Setup", "Percent", "0"),
		}, []layout.Connection{connect("input", "progress", "Set percent", 50), connect("select", "progress", "Set percent", 100)}},
		{"system", "System dashboard", "Adjust the disk gauge to 100% to trigger a storage warning.", []block{
			panel("progress", "Disk", "Percent", "85", "Color", "Amber", "Frame", "Square"),
			panel("status", "Storage", "Service", "Cache", "Worker", "Writes"),
			panel("progress-2", "Network", "Percent", "30", "Color", "Cyan"),
			panel("status-2", "Network services", "Service", "DNS", "Worker", "Proxy"),
		}, []layout.Connection{connect("progress", "status", "Offline", 0)}},
	}
}
func Starter(id string) (tea.Model, error) {
	for i, s := range starters() {
		if s.id == id {
			d := design{Version: 5, Grid: true, Gap: 1, Accent: colors[i%len(colors)], Blocks: s.panels, Connections: s.rules}
			switch id {
			case "monitor":
				d.Root = &layout.Split{Across: true, Percent: 42, Second: &layout.Split{Percent: 65, First: &layout.Split{Percent: 50}}}
			case "deploy":
				d.Root = &layout.Split{Across: true, Percent: 40, Second: &layout.Split{Percent: 55, First: &layout.Split{Percent: 50}}}
			case "project":
				d.Root = &layout.Split{Percent: 65, First: &layout.Split{Across: true, Percent: 50}}
			case "installer":
				d.Grid = false
			}
			return restore(d)
		}
	}
	return nil, fmt.Errorf("unknown template %q. Choose monitor, deploy, installer, project or system", id)
}
func (e editor) pickerView() tea.View {
	lines := []string{highlight("TermKit / Starter templates", e.app.Accent), "Sample data • no system actions", ""}
	for i, s := range starters() {
		line := fmt.Sprintf("%d  %s", i+1, s.title)
		if i == e.picker-1 {
			line = highlight("› "+line, e.app.Accent)
		} else {
			line = "  " + line
		}
		lines = append(lines, line)
	}
	lines = append(lines, "", starters()[e.picker-1].hint, "", "↑ ↓ choose   Enter replace canvas   Esc cancel", "Z restores the previous design.")
	v := tea.NewView(lg.NewStyle().Width(max(12, e.app.Width)).Render(strings.Join(lines, "\n")))
	v.AltScreen = true
	return v
}
