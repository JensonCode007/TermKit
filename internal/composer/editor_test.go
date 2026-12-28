package composer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"termkit.local/gallery/components/progress"
)

func key(e editor, code rune) editor {
	next, _ := e.Update(tea.KeyPressMsg{Code: code})
	return next.(editor)
}

func TestCompose(t *testing.T) {
	e := New().(editor)
	e = key(key(e, '2'), tea.KeyUp)
	if len(e.app.Blocks) != 2 || e.app.Blocks[0].Name != "progress" {
		t.Fatal("reorder or duplicate")
	}
	e = key(key(e, 'c'), 's')
	before := e.app.Blocks[0].Model.(progress.Progress)
	e = key(key(e, tea.KeyEnter), tea.KeyRight)
	after := e.app.Blocks[0].Model.(progress.Progress)
	if after.Percent != before.Percent+before.Step || after.Color != colors[1] || e.app.Gap != 1 {
		t.Fatal(after)
	}
	e = key(key(key(e, tea.KeyEsc), tea.KeyDelete), tea.KeyDelete)
	if len(e.app.Blocks) != 1 || e.preview {
		t.Fatal("empty layout")
	}
}

func TestStandalone(t *testing.T) {
	e := New().(editor)
	for _, r := range "345csh2v3" {
		e = key(e, r)
	}
	e.app.Width = 40
	if w := lg.Width(e.View().Content); w > 40 {
		t.Fatalf("narrow layout width %d", w)
	}
	root := t.TempDir()
	dir, err := export(root, e.app)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "main.go")
	src, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(src), colors[1]) || strings.Contains(string(src), "termkit.local") {
		t.Fatal(err, string(src))
	}
	other, err := export(root, New().(editor).app)
	if err != nil || dir == other {
		t.Fatal("export collision", err)
	}
	if _, err = os.Stat(filepath.Join(other, "components", "input")); !os.IsNotExist(err) {
		t.Fatal("unused component")
	}
	if testing.Short() {
		return
	}
	cmd := exec.Command("go", "build", "-mod=readonly", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestDesignRoundTrip(t *testing.T) {
	e := New().(editor)
	for _, r := range "345gsc1p" {
		e = key(e, r)
	}
	if !strings.Contains(e.View().Content, "Properties") {
		t.Fatal("missing panel")
	}
	next, _ := e.Update(tea.PasteMsg{Content: " Demo"})
	e = next.(editor)
	e = key(key(key(key(e, tea.KeyTab), tea.KeyRight), tea.KeyTab), tea.KeyRight)
	e = key(e, tea.KeyEnter)
	e = key(e, 'c')
	e = key(key(key(key(e, '2'), 'p'), tea.KeyRight), tea.KeyEnter)
	e = key(key(key(e, 'p'), tea.KeyRight), tea.KeyEsc)
	e = key(key(key(e, tea.KeyEnter), tea.KeyRight), tea.KeyEsc)
	if got := e.app.Blocks[1].Model.(progress.Progress).Percent; got != 75 {
		t.Fatal(got)
	}
	e = key(e, tea.KeyUp)
	root := t.TempDir()
	file, err := e.save(root)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	other := loaded.(editor)
	if other.app.Grid || other.app.Gap != 1 || other.palette != 2 || other.app.Blocks[0].Name != "progress" {
		t.Fatal("layout lost")
	}
	for i, b := range other.app.Blocks {
		if b.Model.View().Content != e.app.Blocks[i].Model.View().Content {
			t.Fatal(b.Name)
		}
	}
	dir, err := export(root, other.app)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{"spinner": " Demo", "progress": "Percent: 75"} {
		data, err := os.ReadFile(filepath.Join(dir, "components", id, "component.go"))
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatalf("%s: %v missing %s", id, err, want)
		}
	}
	data, _ := os.ReadFile(file)
	if err = os.WriteFile(file, []byte(strings.Replace(string(data), "75", "999", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(file); err == nil {
		t.Fatal("accepted invalid percent")
	}
}

func TestNested(t *testing.T) {
	e := New().(editor)
	for _, k := range "h2v5" {
		e = key(e, k)
	}
	e = key(e, tea.KeyRight)
	e = key(key(e, 'b'), tea.KeyLeft)
	a := &e.app
	if !a.Root.Valid(3) || !a.Root.Across || a.Root.Percent != 45 || a.Root.Second.Percent != 55 {
		t.Fatal(literal(a.Root))
	}
	a.Width, a.Height = 100, 36
	canvas := a.Canvas(0)
	if lg.Width(canvas) != 100 || lg.Height(canvas) != 36 {
		t.Fatalf("dimensions %dx%d", lg.Width(canvas), lg.Height(canvas))
	}
	lines := strings.Split(canvas, "\n")
	if !strings.Contains(lines[1], "progress") || !strings.Contains(lines[20], "status") {
		t.Fatal(canvas)
	}
	a.Width = 40
	if lg.Width(a.Canvas(0)) > 40 || strings.Contains(strings.Split(a.Canvas(0), "\n")[1], "progress") {
		t.Fatal("narrow fallback")
	}
	root := t.TempDir()
	file, err := e.save(root)
	if err != nil {
		t.Fatal(err)
	}
	model, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	restored := model.(editor)
	if literal(restored.app.Root) != literal(a.Root) {
		t.Fatal("lost split")
	}
	e = key(e, tea.KeyDelete)
	if !e.app.Root.Valid(2) {
		t.Fatal("collapse")
	}
	e = key(e, 'r')
	if e.app.Root.Across {
		t.Fatal("rotation")
	}
	e = key(e, 'g')
	if e.app.Root != nil {
		t.Fatal("reset")
	}
}
