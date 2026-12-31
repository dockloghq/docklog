package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"docklog/logarchive"
)

func TestSavedLogsFollowTheUsersScope(t *testing.T) {
	env := newPermissionEnv(t)
	dir := t.TempDir()
	for id, name := range map[string]string{"aaaaaaaaaaaa": "web", "bbbbbbbbbbbb": "secret-db"} {
		if err := os.Mkdir(filepath.Join(dir, id), 0o700); err != nil {
			t.Fatal(err)
		}
		for file, content := range map[string]string{
			"meta.json":   `{"id":"` + id + `","name":"` + name + `","removed_at":"2026-01-01T00:00:00Z"}`,
			"current.log": "2026-01-01T00:00:00Z started\n2026-01-01T00:00:01Z crashed: out of memory\n",
		} {
			if err := os.WriteFile(filepath.Join(dir, id, file), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	store, err := logarchive.NewStore(dir, time.Hour, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	env.server.registerLogArchiveRoutes(env.api)
	user := env.addUser("dev", false, false, false, "web")

	if rec := env.do(user, "GET", "/api/log-archive", "", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"enabled":false`) {
		t.Errorf("turned off: %d %s", rec.Code, rec.Body)
	}
	env.server.logArchive = store

	list := env.do(user, "GET", "/api/log-archive", "", "").Body.String()
	if !strings.Contains(list, `"web"`) || strings.Contains(list, "secret-db") {
		t.Errorf("list = %s", list)
	}
	for path, want := range map[string]string{
		"/logs/search":           `"matched":2`,
		"/logs/search?q=CRASHED": `"matched":1`,
		"/logs/download":         "out of memory",
	} {
		if rec := env.do(user, "GET", "/api/log-archive/aaaaaaaaaaaa"+path, "", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("own %s: %d %s", path, rec.Code, rec.Body)
		}
		if rec := env.do(user, "GET", "/api/log-archive/bbbbbbbbbbbb"+path, "", ""); rec.Code != http.StatusForbidden {
			t.Errorf("other %s: %d", path, rec.Code)
		}
	}
}
