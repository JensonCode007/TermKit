package manifest

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
)

func Create(id string) error {
	if !validID(id) {
		return fmt.Errorf("use a lowercase component ID starting with a letter, up to 48 letters, digits or hyphens")
	}
	if err := os.Mkdir(id, 0755); err != nil {
		return err
	}
	pkg := "widget_" + strings.ReplaceAll(id, "-", "_")
	for name, body := range map[string]string{
		"component.json": `{
  "schemaVersion": 2,
  "slug": "` + id + `",
  "name": "` + id + `",
  "category": "Feedback",
  "author": "Your name",
  "description": "Display a message.",
  "keys": "Esc closes the preview.",
  "version": "0.1.0",
  "properties": [
    {"id":"message","type":"text","label":"Message","default":"Hello","limit":64}
  ]
}
`,
		"component.go": "package " + pkg + `
import tea "charm.land/bubbletea/v2"
type Config struct { Message string }
type Model struct { Config }
func New() Model{return NewWithConfig(Config{Message:"Hello"})}
func NewWithConfig(c Config) Model{return Model{c}}
func(Model) Init()tea.Cmd{return nil}
func(m Model) Update(tea.Msg)(tea.Model,tea.Cmd){return m,nil}
func(m Model) View()tea.View{return tea.NewView(m.Message)}
`,
		"component_test.go": "package " + pkg + `
import "testing"
func TestMessage(t *testing.T){
 if New().View().Content!="Hello"||NewWithConfig(Config{Message:"Ready"}).View().Content!="Ready"{t.Fatal("unexpected message")}
}
`,
		"README.md": "# " + id + "\n\nImport this package as " + pkg + ". Call New() or NewWithConfig(Config{Message: \"Ready\"}).\n\nUpdate the author and description in component.json. Run termkit validate and termkit configure here. Run go test . inside the TermKit module.\n",
	} {
		data := []byte(body)
		if strings.HasSuffix(name, ".go") {
			var err error
			data, err = format.Source(data)
			if err != nil {
				return err
			}
		}
		if err := os.WriteFile(filepath.Join(id, name), data, 0644); err != nil {
			return err
		}
	}
	return nil
}
