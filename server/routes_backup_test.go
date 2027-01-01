package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupIsForAdminsAndCanBeRestored(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	dir := t.TempDir()
	t.Setenv("DB_PATH", filepath.Join(dir, "docklog.db"))
	env.server.registerBackupRoutes(env.api)
	restarted := make(chan bool, 1)
	old := restartSelf
	restartSelf = func() { restarted <- true }
	t.Cleanup(func() { restartSelf = old })

	admin := env.addUser("admin", true, true, true, "")
	user := env.addUser("user", false, true, true, "")
	const form = "application/x-www-form-urlencoded"
	for _, path := range []string{"/api/admin/backup", "/api/admin/backup/restore"} {
		if rec := env.do(user, "POST", path, form, "password=long+enough+password"); rec.Code != http.StatusForbidden {
			t.Errorf("%s for a user: %d", path, rec.Code)
		}
	}
	if rec := env.do(admin, "POST", "/api/admin/backup", form, "password=short"); rec.Code != http.StatusBadRequest {
		t.Errorf("short password: %d", rec.Code)
	}
	rec := env.do(admin, "POST", "/api/admin/backup", form, "password=long+enough+password")
	if rec.Code != http.StatusOK || rec.Body.Len() < 1000 {
		t.Fatalf("backup: %d, %d bytes", rec.Code, rec.Body.Len())
	}

	restore := func(password string) int {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		_ = w.WriteField("password", password)
		part, _ := w.CreateFormFile("file", "x.dlbackup")
		_, _ = part.Write(rec.Body.Bytes())
		_ = w.Close()
		return env.do(admin, "POST", "/api/admin/backup/restore", w.FormDataContentType(), body.String()).Code
	}
	if code := restore("another password"); code != http.StatusBadRequest {
		t.Errorf("wrong password: %d", code)
	}
	if code := restore("long enough password"); code != http.StatusOK {
		t.Fatalf("restore: %d", code)
	}
	select {
	case <-restarted:
	case <-time.After(2 * time.Second):
		t.Error("no restart")
	}
	if _, err := os.Stat(filepath.Join(dir, "docklog.db.restore")); err != nil {
		t.Error(err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
