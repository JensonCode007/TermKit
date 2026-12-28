package policy

import (
	"os"
	"path/filepath"
	"termkit.local/gallery/internal/manifest"
	"testing"
)

func TestSource(t *testing.T) {
	for _, bad := range []string{
		"import \"os\"", "import _ \"fmt\"", "import . \"time\"", "func init(){}", "var x = setup()", "//go:generate ignored", "//line example:1", "// \u202e", "import \"testing\"",
	} {
		if _, err := Source([]byte("package demo\n"+bad+"\nfunc New() int{return 1}"), false); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := Source([]byte("package demo\nfunc TestMain(m *testing.M){}"), true); err == nil {
		t.Fatal("accepted TestMain")
	}
}
func TestDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := manifest.Create("demo"); err != nil {
		t.Fatal(err)
	}
	if err := Directory("demo"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"extra.go", "component_test.go"} {
		path := filepath.Join("demo", name)
		if err := os.WriteFile(path, []byte("package demo\nimport \"os\"\nfunc TestExample(t *testing.T){}"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := Directory("demo"); err == nil {
			t.Fatal(name)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}
