package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitSecretKeyReplacesPublicValues(t *testing.T) {
	for _, value := range []string{"", defaultSecretKey, readmeSecretKey} {
		dbPath := filepath.Join(t.TempDir(), "data", "docklog.db")
		t.Setenv("ENV", "")
		t.Setenv("GO_ENV", "")
		t.Setenv("SECRET_KEY", value)

		InitSecretKey(dbPath)
		first := string(SecretKey)
		if first == value || len(first) != 64 {
			t.Fatalf("SECRET_KEY=%q: expected a generated key, got %q", value, first)
		}
		info, err := os.Stat(filepath.Join(filepath.Dir(dbPath), secretKeyFile))
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("key file mode = %o, want 600", perm)
		}

		InitSecretKey(dbPath)
		if string(SecretKey) != first {
			t.Errorf("SECRET_KEY=%q: key changed after a restart", value)
		}
	}
}

func TestInitSecretKeyKeepsPrivateValue(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SECRET_KEY", "a-private-value")
	InitSecretKey(filepath.Join(dir, "docklog.db"))
	if string(SecretKey) != "a-private-value" {
		t.Fatalf("got %q", SecretKey)
	}
	if _, err := os.Stat(filepath.Join(dir, secretKeyFile)); !os.IsNotExist(err) {
		t.Error("no key file should be written when SECRET_KEY is private")
	}
}
