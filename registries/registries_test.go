package registries

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"docklog/config"
	"docklog/db"
)

func TestServerNames(t *testing.T) {
	for address, want := range map[string]string{
		"https://GHCR.io/": "ghcr.io", "registry.example.com:5000/v2": "registry.example.com:5000",
		"https://index.docker.io/v1/": "docker.io", "docker.io": "docker.io", "": "", "a b": "", "user@host": "",
	} {
		got, err := Server(address)
		if got != want || (err != nil) != (want == "") {
			t.Errorf("Server(%q) = %q, %v; want %q", address, got, err, want)
		}
	}
}

func TestSignInIsUsedOnlyForItsRegistry(t *testing.T) {
	old := config.SecretKey
	config.SecretKey = []byte("key")
	t.Cleanup(func() { config.SecretKey = old })
	if err := db.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB.Close() })

	if ConfigFile() != nil {
		t.Error("a config file without sign-ins")
	}
	for _, server := range []string{"ghcr.io", "docker.io"} {
		if err := Save(server, "me", "pass-"+server); err != nil {
			t.Fatal(err)
		}
	}
	auth := func(image string) string {
		data, _ := base64.URLEncoding.DecodeString(AuthFor(image))
		return string(data)
	}
	if got := auth("ghcr.io/me/app:1"); !strings.Contains(got, "pass-ghcr.io") {
		t.Errorf("ghcr.io: %q", got)
	}
	if got := auth("me/app"); !strings.Contains(got, "pass-docker.io") || !strings.Contains(got, dockerHubKey) {
		t.Errorf("docker hub: %q", got)
	}
	if got := auth("ghcr.io.evil.example/me/app"); got != "" {
		t.Errorf("another registry got %q", got)
	}

	var saved string
	if err := db.DB.QueryRow("SELECT password FROM registries WHERE server = 'ghcr.io'").Scan(&saved); err != nil || strings.Contains(saved, "pass") {
		t.Errorf("saved as %q, %v", saved, err)
	}
	config.SecretKey = []byte("other")
	if got := auth("ghcr.io/me/app"); got != "" {
		t.Errorf("with another key: %q", got)
	}
	if entries, err := List(); err != nil || len(entries) != 2 || entries[0].Problem == "" {
		t.Errorf("got %+v, %v", entries, err)
	}
}
