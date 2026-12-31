package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultPathUsesTheImageVolume(t *testing.T) {
	t.Setenv("DB_PATH", "")
	t.Chdir(t.TempDir())
	previous := imageDataDir
	t.Cleanup(func() { imageDataDir = previous })

	imageDataDir = filepath.Join(t.TempDir(), "missing")
	if got := ServerPath(false); got != "docklog.db" {
		t.Errorf("outside the image: %q", got)
	}
	imageDataDir = t.TempDir()
	if got, want := ServerPath(false), filepath.Join(imageDataDir, "docklog.db"); got != want {
		t.Errorf("in the image: %q, want %q", got, want)
	}
	if got := ServerPath(true); got != ":memory:" {
		t.Errorf("without login: %q", got)
	}
	if err := os.WriteFile("docklog.db", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ServerPath(false); got != "docklog.db" {
		t.Errorf("an existing database must stay in use: %q", got)
	}
}
