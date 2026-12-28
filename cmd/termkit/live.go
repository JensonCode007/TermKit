package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	registry "termkit.local/gallery"
	"termkit.local/gallery/internal/manifest"
	"time"
)

// Optional absolute toolchain path for local development builds.
var localGo string

func live(args []string) error {
	if len(args) != 2 || args[1] != "--trust" {
		return errors.New("usage: termkit live DIR --trust\nReview component.go first. This compiles and runs local code with your account permissions. For a form only, use termkit configure DIR")
	}
	src := args[0]
	spec, err := manifest.Read(src)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(src, "component.go"))
	if err != nil {
		return err
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		if !filepath.IsAbs(localGo) {
			return errors.New("install Go 1.27.5 or later on PATH for live previews")
		}
		goBin = localGo
	}
	dir, err := os.MkdirTemp("", "termkit-live-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	fmt.Fprintln(os.Stderr, "Building trusted local component", spec.Slug)
	exe, err := buildLive(dir, goBin, spec, data)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func buildLive(dir, goBin string, spec manifest.Manifest, data []byte) (string, error) {
	write := func(name string, b []byte) error {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		return os.WriteFile(path, b, 0600)
	}
	err := fs.WalkDir(registry.PreviewSources, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(name, "_test.go") {
			return err
		}
		b, err := registry.PreviewSources.ReadFile(name)
		if err != nil {
			return err
		}
		return write(name, b)
	})
	if err != nil {
		return "", err
	}
	if err = write("widget/component.go", data); err != nil {
		return "", err
	}
	// Use a typed literal to preserve integer defaults from manifest validation.
	runner := fmt.Sprintf(`package main
import(
 "os"
 "fmt"
 tea "charm.land/bubbletea/v2"
 "termkit.local/gallery/internal/manifest"
 "termkit.local/gallery/internal/playground"
 widget "termkit.local/gallery/widget"
)
func main(){
 spec:=%#v
 model,err:=playground.Live(spec,[]byte(%s),func(cfg widget.Config)tea.Model{return widget.NewWithConfig(cfg)})
 if err==nil{_,err=tea.NewProgram(model).Run()}
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
`, spec, strconv.Quote(string(data)))
	if err = write("runner/main.go", []byte(runner)); err != nil {
		return "", err
	}
	exe := filepath.Join(dir, "preview.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, goBin, "build", "-mod=readonly", "-buildvcs=false", "-o", exe, "./runner")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("live build failed: %w\n%s", err, out)
	}
	return exe, nil
}
