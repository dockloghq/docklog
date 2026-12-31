package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const secretKeyFile = ".docklog_secret_key"

// Values published in DockLog's compose file and README. Anyone can sign a
// token with them, so they are never used as the key.
const (
	defaultSecretKey = "secret-key-change-this"
	readmeSecretKey  = "your-secure-key-here"
)

// InitSecretKey loads the JWT signing key. Without a private SECRET_KEY it
// generates one and keeps it next to the database, so sessions survive restarts.
func InitSecretKey(dbPath string) {
	key := strings.TrimSpace(os.Getenv("SECRET_KEY"))
	if key != "" && key != defaultSecretKey && key != readmeSecretKey {
		SecretKey = []byte(os.Getenv("SECRET_KEY"))
		return
	}
	if !AuthDisabled && key != readmeSecretKey && (os.Getenv("ENV") == "production" || os.Getenv("GO_ENV") == "production") {
		log.Fatalf("SECRET_KEY must be set in production")
	}
	if AuthDisabled || dbPath == ":memory:" {
		SecretKey = []byte(newSecretKey())
		return
	}

	path := filepath.Join(filepath.Dir(dbPath), secretKeyFile)
	stored, err := loadOrCreateSecretKey(path)
	if err != nil {
		log.Printf("WARNING: Could not store a generated SECRET_KEY (%v). Users must log in again after every restart. Set SECRET_KEY to avoid this.", err)
		SecretKey = []byte(newSecretKey())
		return
	}
	log.Printf("SECRET_KEY is not set to a private value; using the generated key in %s", path)
	SecretKey = []byte(stored)
}

func loadOrCreateSecretKey(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		key := strings.TrimSpace(string(data))
		if len(key) < 32 {
			return "", fmt.Errorf("%s does not contain a valid key", path)
		}
		return key, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	key := newSecretKey()
	if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
		return "", err
	}
	return key, nil
}

func newSecretKey() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatalf("Could not generate a secret key: %v", err)
	}
	return hex.EncodeToString(buf)
}
