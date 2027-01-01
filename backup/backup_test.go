package backup

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"docklog/config"
	"docklog/db"
	"docklog/secrets"
)

func TestEncryption(t *testing.T) {
	for _, size := range []int{0, 1, pieceSize, pieceSize + 1, 3 * pieceSize} {
		data := bytes.Repeat([]byte("x"), size)
		var file bytes.Buffer
		e, err := newEncrypter(&file, "right password")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = e.Write(data)
		if err := e.Close(); err != nil {
			t.Fatal(err)
		}
		read := func(file []byte, password string) ([]byte, error) {
			d, err := newDecrypter(bytes.NewReader(file), password)
			if err != nil {
				return nil, err
			}
			var out bytes.Buffer
			_, err = out.ReadFrom(d)
			return out.Bytes(), err
		}
		if got, err := read(file.Bytes(), "right password"); err != nil || !bytes.Equal(got, data) {
			t.Errorf("size %d: got %d bytes, %v", size, len(got), err)
		}
		if _, err := read(file.Bytes(), "wrong password"); !errors.Is(err, ErrPassword) {
			t.Errorf("size %d, wrong password: %v", size, err)
		}
		if size > pieceSize {
			cut := len(magic) + saltSize + pieceSize + 16
			if _, err := read(file.Bytes()[:cut], "right password"); !errors.Is(err, ErrPassword) {
				t.Errorf("size %d, cut off: %v", size, err)
			}
		}
	}
}

func TestBackupMovesToAnotherDockLog(t *testing.T) {
	oldKey := config.SecretKey
	t.Cleanup(func() { config.SecretKey = oldKey })
	place := func() Places {
		dir := t.TempDir()
		return Places{Database: filepath.Join(dir, "docklog.db"), Settings: filepath.Join(dir, "settings"), Stacks: filepath.Join(dir, "stacks")}
	}
	open := func(p Places, key string) {
		config.SecretKey = []byte(key)
		if db.DB != nil {
			db.DB.Close()
		}
		if err := db.InitDB(p.Database); err != nil {
			t.Fatal(err)
		}
	}
	run := func(query string, args ...any) {
		t.Helper()
		if _, err := db.DB.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	seal := func(secret, owner string) string {
		sealed, err := secrets.Seal([]byte(secret), owner)
		if err != nil {
			t.Fatal(err)
		}
		return sealed
	}

	first := place()
	open(first, "first key")
	run("INSERT INTO users (username, password, is_admin) VALUES ('ada', 'x', 1)")
	run("INSERT INTO hosts (name, url, secret) VALUES ('nas', 'http://nas', ?)", seal("host secret", "nas"))
	run("INSERT INTO registries VALUES ('ghcr.io', 'me', ?)", seal("token", "registry ghcr.io"))
	run("INSERT INTO notification_channels (channel_type, name, enabled, config) VALUES ('ntfy', 'n', 1, ?)", `{"topic":"ops","access_token":"sealed:`+seal("tk", "channel access_token")+`"}`)
	_ = os.MkdirAll(filepath.Join(first.Stacks, "shop", "data"), 0o755)
	_ = os.WriteFile(filepath.Join(first.Stacks, "shop", "docker-compose.yml"), []byte("services: {}"), 0o600)
	_ = os.WriteFile(filepath.Join(first.Stacks, "shop", "data", "large"), []byte("not part of it"), 0o600)
	var file bytes.Buffer
	if err := Write(context.Background(), &file, "right password", "1.3.0", first); err != nil {
		t.Fatal(err)
	}

	second := place()
	open(second, "second key")
	run("INSERT INTO users (username, password, is_admin) VALUES ('temporary', 'x', 1)")
	if _, err := Prepare(bytes.NewReader(file.Bytes()), "wrong password", second); !errors.Is(err, ErrPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	if _, err := Prepare(bytes.NewReader([]byte("PK something else, long enough to be a file")), "x", second); !errors.Is(err, ErrNotBackup) {
		t.Fatalf("another file: %v", err)
	}
	manifest, err := Prepare(bytes.NewReader(file.Bytes()), "right password", second)
	if err != nil || manifest.Version != "1.3.0" {
		t.Fatalf("got %+v, %v", manifest, err)
	}
	db.DB.Close()
	if err := ApplyPending(second.Database); err != nil {
		t.Fatal(err)
	}
	open(second, "second key")
	t.Cleanup(func() { db.DB.Close() })

	var name, host, registry, channel string
	var version int
	if err := db.DB.QueryRow("SELECT username, password_version FROM users").Scan(&name, &version); err != nil || name != "ada" || version < 1000 {
		t.Errorf("user %q version %d, %v", name, version, err)
	}
	_ = db.DB.QueryRow("SELECT secret FROM hosts").Scan(&host)
	_ = db.DB.QueryRow("SELECT password FROM registries").Scan(&registry)
	_ = db.DB.QueryRow("SELECT substr(json_extract(config, '$.access_token'), 8) FROM notification_channels").Scan(&channel)
	for owner, sealed := range map[string]string{"nas": host, "registry ghcr.io": registry, "channel access_token": channel} {
		if _, err := secrets.Open(sealed, owner); err != nil {
			t.Errorf("%s: %v", owner, err)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(second.Stacks, "shop", "docker-compose.yml")); string(data) != "services: {}" {
		t.Errorf("stack file: %q", data)
	}
	if _, err := os.Stat(filepath.Join(second.Stacks, "shop", "data")); err == nil {
		t.Error("the data of a stack does not belong in the backup")
	}
	if _, err := os.Stat(second.Database + keptSuffix); err != nil {
		t.Errorf("the old database is gone: %v", err)
	}
}
