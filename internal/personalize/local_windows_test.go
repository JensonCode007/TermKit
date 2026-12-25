package personalize

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalCopy(t *testing.T) {
	if os.Getenv("TERMKIT_TEST_LOCAL_COPY") != "1" {
		t.Skip()
	}
	profile, err := targetPath("prompt")
	if err != nil || !strings.EqualFold(profile, os.Getenv("TERMKIT_TEST_PROFILE")) {
		t.Fatal(profile, err)
	}
	settingsPath, err := targetPath("theme")
	if err != nil {
		t.Fatal(err)
	}
	original := testFile(t, settingsPath)
	dir := t.TempDir()
	path, bak := filepath.Join(dir, "settings.json"), filepath.Join(dir, "backup")
	put(t, path, original)
	d := Default()
	if err := change("theme", path, bak, &d); err != nil {
		t.Fatal(err)
	}
	if err := change("theme", path, bak, nil); err != nil {
		t.Fatal(err)
	}
	if testFile(t, path) != original {
		t.Fatal("restore mismatch")
	}
}
