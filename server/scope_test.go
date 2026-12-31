package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"docklog/config"
)

// Every route for one container or service must refuse a user whose pattern does
// not cover it. The list comes from the router, so a new route is tested too.
func TestEveryResourceRouteChecksTheUsersScope(t *testing.T) {
	setActionFlags(t, true)
	oldStop, oldRestart, oldShell := config.CanStop, config.CanRestart, config.AllowShell
	config.CanStop, config.CanRestart, config.AllowShell = true, true, true
	t.Cleanup(func() { config.CanStop, config.CanRestart, config.AllowShell = oldStop, oldRestart, oldShell })

	env := newPermissionEnv(t)
	outsider := env.addUser("outsider", false, true, true, "web")
	if _, err := dbExec("UPDATE users SET can_stop = 1, can_restart = 1, can_shell = 1"); err != nil {
		t.Fatal(err)
	}

	checked := 0
	for _, route := range env.server.echo.Routes() {
		if !regexp.MustCompile(`/(containers|services|logs|shell)/:id`).MatchString(route.Path) {
			continue
		}
		checked++
		path := strings.Replace(route.Path, ":id", "secret-db", 1)
		contentType, body := "application/json", `{"replicas":2}`
		if strings.HasSuffix(path, "/action") {
			contentType, body = "application/x-www-form-urlencoded", "action=start"
		}
		rec := env.do(outsider, route.Method, path, contentType, body)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: got %d, want 403: %s", route.Method, route.Path, rec.Code, rec.Body)
		}
	}
	if checked < 20 {
		t.Fatalf("only %d routes were checked", checked)
	}
	if len(env.mutations) != 0 {
		t.Errorf("Docker was changed: %v", env.mutations)
	}
}

// Patterns are read in one file only, so no route can carry its own copy of the check.
func TestPatternsAreReadInOnePlace(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if file == "scope.go" || strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "GetAuthorizedPatterns") {
			t.Errorf("%s reads container patterns itself; use scopeOf", file)
		}
	}
}
