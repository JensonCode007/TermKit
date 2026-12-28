package main

import (
	"os"
	"os/exec"
	"strings"
	"termkit.local/gallery/internal/manifest"
	"testing"
)

func TestExplicitTrust(t *testing.T) {
	for _, args := range [][]string{{"live"}, {"live", "unknown"}, {"live", "unknown", "yes"}} {
		if err := run(args); err == nil || !strings.Contains(err.Error(), "--trust") {
			t.Fatal(err)
		}
	}
}
func TestBuildGeneratedWidget(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err = manifest.Create("fixture"); err != nil {
		t.Fatal(err)
	}
	spec, err := manifest.Read("fixture")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("fixture/component.go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = buildLive(t.TempDir(), goBin, spec, data); err != nil {
		t.Fatal(err)
	}
}
