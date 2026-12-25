package playground

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	registry "termkit.local/gallery"
	"termkit.local/gallery/components/input"
	"termkit.local/gallery/internal/personalize"
	"termkit.local/gallery/internal/remote"
)

type browser struct {
	designer  *personalize.Designer
	items     []registry.Item
	query     input.Input
	cursor    int
	size      tea.WindowSizeMsg
	editor    *Model
	session   int
	downloads map[string]remote.Item
}

func Open(id string) (tea.Model, error) {
	items, err := registry.Catalog()
	if err != nil {
		return nil, err
	}
	downloads := map[string]remote.Item{}
	_, idx, loadErr := remote.Load()
	if loadErr != nil && id != "" && registry.Models[id] == nil {
		return nil, loadErr
	}
	if loadErr == nil {
		for _, entry := range idx.Items {
			if registry.Models[entry.ID] != nil {
				continue
			}
			downloads[entry.ID] = entry
			items = append(items, registry.Item{ID: entry.ID, Name: entry.Name, Category: entry.Category, Description: entry.Description})
		}
	}
	if id == "" {
		return browser{items: items, downloads: downloads, query: input.Input{Limit: 40}, size: tea.WindowSizeMsg{Width: 64, Height: 24}}, nil
	}
	for _, item := range items {
		if item.ID == id {
			return editorFor(item, downloads)
		}
	}
	return nil, fmt.Errorf("unknown component %q. Run termkit list for IDs", id)
}

func editorFor(item registry.Item, downloads map[string]remote.Item) (Model, error) {
	m := New()
	m.id, m.title, m.folder.Text = item.ID, item.Name, item.ID
	if entry, ok := downloads[item.ID]; ok {
		m.download = &entry
		return m, nil
	}
	if item.ID != "spinner" {
		m.fields = fieldsFor(item.ID)
		if len(m.fields) == 0 {
			return Model{}, fmt.Errorf("no editor for %s", item.ID)
		}
	}
	return m, nil
}

func (b browser) matches() []registry.Item {
	q := strings.ToLower(strings.TrimSpace(b.query.Text))
	var result []registry.Item
	for _, item := range b.items {
		if strings.Contains(strings.ToLower(item.Name+" "+item.ID+" "+item.Category), q) {
			result = append(result, item)
		}
	}
	return result
}
func (browser) Init() tea.Cmd { return nil }

// Do not pass an old spinner tick to a newly opened editor.
type editorEvent struct {
	session int
	msg     tea.Msg
}

func (b browser) wrap(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg { return editorEvent{b.session, cmd()} }
}

func (b browser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if event, ok := msg.(editorEvent); ok {
		if b.editor == nil || event.session != b.session {
			return b, nil
		}
		msg = event.msg
	}
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		b.size = size
	}
	k := ""
	if event, ok := msg.(tea.KeyPressMsg); ok {
		k = event.String()
	}
	if k == "ctrl+c" {
		return b, tea.Quit
	}
	if b.designer != nil {
		if (k == "esc" || k == "q") && !b.designer.Managing() {
			b.designer = nil
			return b, nil
		}
		next, cmd := b.designer.Update(msg)
		d := next.(personalize.Designer)
		b.designer = &d
		return b, cmd
	}
	if b.editor != nil {
		if k == "esc" && !b.editor.saving {
			b.editor = nil
			return b, nil
		}
		next, cmd := b.editor.Update(msg)
		editor := next.(Model)
		b.editor = &editor
		return b, b.wrap(cmd)
	}
	found := b.matches()
	switch k {
	case "f2":
		next, _ := personalize.New().Update(b.size)
		d := next.(personalize.Designer)
		b.designer = &d
		return b, nil
	case "esc":
		return b, tea.Quit
	case "up", "shift+tab":
		if len(found) > 0 {
			b.cursor = (b.cursor + len(found) - 1) % len(found)
		}
	case "down", "tab":
		if len(found) > 0 {
			b.cursor = (b.cursor + 1) % len(found)
		}
	case "enter":
		if len(found) == 0 {
			return b, nil
		}
		editor, err := editorFor(found[b.cursor], b.downloads)
		if err != nil {
			return b, nil
		}
		editor.width, editor.height = b.size.Width, b.size.Height
		editor.fromCatalog = true
		b.editor = &editor
		b.session++
		return b, b.wrap(editor.Init())
	case "ctrl+u":
		b.query.Text = ""
		b.cursor = 0
	default:
		switch msg.(type) {
		case tea.KeyPressMsg, tea.PasteMsg:
			next, _ := b.query.Update(msg)
			b.query = next.(input.Input)
			b.cursor = 0
		}
	}
	return b, nil
}

func (b browser) View() tea.View {
	if b.designer != nil {
		return b.designer.View()
	}
	if b.editor != nil {
		return b.editor.View()
	}
	w, h := max(1, min(b.size.Width, 68)), max(1, b.size.Height)
	frame := w >= 42 && h >= 15
	if frame {
		w -= 6
		h -= 4
	}
	found := b.matches()
	query := tail(b.query.Text, max(1, w-10)) + key.Render("▏")
	if b.query.Text == "" {
		query += muted.Render("Name, ID or category")
	}
	lines := []string{row(key.Render("TermKit"), label.Render(fmt.Sprintf("Components  %d/%d", len(found), len(b.items))), w), key.Render("F2") + " Personalize my terminal", label.Foreground(cyan).Render("Search  ") + query, ""}
	if h < 10 {
		lines = lines[2:3]
	}
	count := min(len(found), max(1, h-len(lines)-4))
	start := max(0, min(b.cursor-count/2, len(found)-count))
	if count == 0 {
		lines = append(lines, muted.Render("No matches. Ctrl+U clears search."))
	}
	for i := start; i < start+count; i++ {
		item := found[i]
		name, id := "  "+item.Name, muted.Render(item.ID)
		if i == b.cursor {
			name = label.Foreground(mint).Render("› " + item.Name)
			id = key.Render(item.ID)
		}
		if _, ok := b.downloads[item.ID]; ok {
			id = muted.Render("source  ") + id
		}
		lines = append(lines, row(name, id, w))
	}
	if count > 0 && h >= 10 {
		lines = append(lines, "", muted.Render(found[b.cursor].Description))
	}
	action := "Customize"
	if count > 0 {
		if _, ok := b.downloads[found[b.cursor].ID]; ok {
			action = "View source details"
		}
	}
	lines = append(lines, "", key.Render("↑ ↓")+" Move    "+key.Render("Enter")+" "+action+"    "+key.Render("Esc")+" Quit")
	return panel(lines, w, h, frame)
}

func (m Model) downloadView() tea.View {
	r := m.download
	w, h := min(76, max(1, m.width)), max(1, m.height)
	frame := w >= 44 && h >= 16
	if frame {
		w -= 6
		h -= 4
	}
	title := row(key.Render("TermKit"), label.Render("Registry source"), w)
	lines := []string{title, "", label.Foreground(mint).Render(r.Name + "  v" + r.Version), r.Description, muted.Render("By " + r.Author + "   /   package " + r.Package), "", muted.Render("SHA-256"), r.SHA256[:32], r.SHA256[32:], "", "Review the exported Go file before running it.", "No live editor in this CLI version."}
	action := "Enter Export source   Esc Back"
	if !m.fromCatalog {
		action = "Enter Export source   Esc Quit"
	}
	if m.saving {
		lines = []string{title, "", "Export " + r.Name, "ui/" + tail(m.folder.Text, max(1, w-17)) + "▏/component.go", "Ctrl+U Clear folder"}
		action = "Enter Save   Esc Cancel"
	}
	if len(lines)+2 > h && h > 2 {
		lines = lines[2:min(len(lines), h)]
	}
	status := label.Foreground(mint).Render(m.notice)
	if m.failed {
		status = key.Render(m.notice)
	}
	return panel(append(lines, status, action), w, h, frame)
}
