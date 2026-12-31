package seed

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"docklog/db"

	"golang.org/x/crypto/bcrypt"
)

func openDB(t *testing.T) *bytes.Buffer {
	t.Helper()
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() {
		log.SetOutput(os.Stderr)
		db.DB.Close()
	})
	return &out
}

func adminAccepts(t *testing.T, password string) bool {
	t.Helper()
	var hash string
	var changed bool
	if err := db.DB.QueryRow("SELECT password, password_changed FROM users WHERE username = 'admin'").Scan(&hash, &changed); err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Error("the first password must be changed at login")
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func TestFirstAdminGetsARandomPassword(t *testing.T) {
	out := openDB(t)
	Admin()
	match := regexp.MustCompile(`Password: ([a-z2-7]{24}) `).FindStringSubmatch(out.String())
	if match == nil || !adminAccepts(t, match[1]) {
		t.Fatalf("the printed password does not work: %q", out)
	}
	if adminAccepts(t, legacyPassword) {
		t.Fatal("the public password still works")
	}

	out.Reset()
	Admin()
	if out.Len() != 0 || !adminAccepts(t, match[1]) {
		t.Fatalf("a restart must not touch the account: %q", out)
	}
}

func TestFirstAdminUsesAdminPassword(t *testing.T) {
	out := openDB(t)
	t.Setenv("ADMIN_PASSWORD", "chosen-by-owner")
	Admin()
	if !adminAccepts(t, "chosen-by-owner") || strings.Contains(out.String(), "chosen-by-owner") {
		t.Fatalf("log: %q", out)
	}
}

func TestShortAdminPasswordIsRefused(t *testing.T) {
	openDB(t)
	t.Setenv("ADMIN_PASSWORD", "short")
	if createFirstAdmin() == nil {
		t.Fatal("want an error")
	}
}

func TestLegacyPasswordIsReported(t *testing.T) {
	out := openDB(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte(legacyPassword), bcrypt.MinCost)
	if _, err := db.DB.Exec("INSERT INTO users (username, password, is_admin) VALUES ('admin', ?, 1)", string(hash)); err != nil {
		t.Fatal(err)
	}
	Admin()
	if !strings.Contains(out.String(), "WARNING") || !adminAccepts(t, legacyPassword) {
		t.Fatalf("existing accounts must keep working, with a warning: %q", out)
	}
}
