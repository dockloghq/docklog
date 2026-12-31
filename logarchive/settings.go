package logarchive

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// FromEnv opens the store that LOG_ARCHIVE turns on, or returns nil when it is off.
func FromEnv(dataDir string) (*Store, error) {
	if os.Getenv("LOG_ARCHIVE") != "true" {
		return nil, nil
	}
	return NewStore(filepath.Join(dataDir, "log-archive"),
		time.Duration(positive("LOG_ARCHIVE_DAYS", 14))*24*time.Hour,
		int64(positive("LOG_ARCHIVE_MAX_MB", 1024))<<20)
}

func positive(name string, fallback int) int {
	if value, err := strconv.Atoi(os.Getenv(name)); err == nil && value > 0 {
		return value
	}
	return fallback
}

// Limits returns the age in days and the size in megabytes.
func (s *Store) Limits() (days, megabytes int64) {
	return int64(s.maxAge / (24 * time.Hour)), s.maxBytes >> 20
}
