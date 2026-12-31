package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var ErrDBNotFound = errors.New("database file not found")

const fileName = "docklog.db"

// imageDataDir is the volume declared in the Dockerfile. A variable for tests.
var imageDataDir = "/app/data"

func DefaultPath() string {
	if path := strings.TrimSpace(os.Getenv("DB_PATH")); path != "" {
		return path
	}
	// An existing file in the working directory wins, so older installs keep their data.
	if _, err := os.Stat(fileName); err == nil {
		return fileName
	}
	if info, err := os.Stat(imageDataDir); err == nil && info.IsDir() {
		return filepath.Join(imageDataDir, fileName)
	}
	return fileName
}

func ServerPath(authDisabled bool) string {
	if path := strings.TrimSpace(os.Getenv("DB_PATH")); path != "" {
		return path
	}
	if authDisabled {
		return ":memory:"
	}
	return DefaultPath()
}

// OpenExisting opens the database without creating a new file on disk.
func OpenExisting(path string) error {
	if path == ":memory:" {
		return InitDB(path)
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrDBNotFound, path)
		}
		return err
	}
	return InitDB(path)
}
