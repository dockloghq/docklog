package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"docklog/config"

	"github.com/moby/moby/api/types/container"
)

const composeYAML = "services:\n  web:\n    image: nginx\n    environment:\n      PASSWORD: hunter2\n"

// newComposeEnv runs scripts on this machine with a stand-in for docker, which
// writes its arguments to a log and fails when $DIR/fail names the command.
func newComposeEnv(t *testing.T) (*permissionEnv, string) {
	t.Helper()
	setActionFlags(t, true)
	oldStop, oldRestart, oldShell, oldCompose, oldInDocker := config.CanStop, config.CanRestart, config.AllowShell, config.AllowCompose, runsInDocker
	config.CanStop, config.CanRestart, config.AllowShell, config.AllowCompose = true, true, false, true
	runsInDocker = func() bool { return false }
	t.Cleanup(func() {
		config.CanStop, config.CanRestart, config.AllowShell, config.AllowCompose, runsInDocker = oldStop, oldRestart, oldShell, oldCompose, oldInDocker
	})

	dir := t.TempDir()
	t.Setenv("COMPOSE_STACKS_DIR", filepath.Join(dir, "stacks"))
	t.Setenv("SECRET_KEY", "do-not-leak")
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	fake := `#!/bin/sh
echo "$* secret=${SECRET_KEY:-}" >> "` + dir + `/log"
case "$*" in
  *"config -q") cat "` + dir + `/notes" >&2 2>/dev/null; [ ! -e "` + dir + `/bad" ] ;;
  *"up -d"*) echo "Container started"; [ ! -e "` + dir + `/down" ] ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	env := newPermissionEnv(t)
	env.containers = "[]"
	return env, dir
}

func composeAdmin(env *permissionEnv) string {
	token := env.addUser("boss", true, true, true, "")
	if _, err := dbExec("UPDATE users SET can_stop = 1, can_restart = 1"); err != nil {
		env.t.Fatal(err)
	}
	return token
}

func touch(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func composeBody(form composeForm) string {
	data, _ := json.Marshal(form)
	return string(data)
}

func TestComposeFilesAreForTrustedAdminsOnly(t *testing.T) {
	env, dir := newComposeEnv(t)
	admin := composeAdmin(env)
	staff := env.addUser("staff", false, true, true, "")
	limited := env.addUser("limited", true, false, true, "")
	if _, err := dbExec("UPDATE users SET can_stop = 1, can_restart = 1 WHERE username = 'staff'"); err != nil {
		t.Fatal(err)
	}
	body := composeBody(composeForm{YAML: composeYAML})

	refused := func(who, token string) {
		t.Helper()
		for _, method := range []string{"POST", "PUT", "DELETE"} {
			if rec := env.do(token, method, "/api/compose/shop", "application/json", body); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s: got %d %s", who, method, rec.Code, rec.Body)
			}
		}
		if rec := env.do(token, "GET", "/api/compose", "", ""); !strings.Contains(rec.Body.String(), `"can_edit":false`) {
			t.Errorf("%s: %s", who, rec.Body)
		}
	}
	refused("staff with every action", staff)
	refused("admin without actions", limited)
	config.AllowCompose = false
	refused("admin on a server without ALLOW_COMPOSE", admin)
	config.AllowCompose, config.CanStop = true, false
	refused("admin on a server without ALLOW_STOP", admin)
	config.CanStop = true
	if _, err := os.Stat(filepath.Join(dir, "log")); err == nil {
		t.Error("docker was called")
	}
	if rec := env.do(admin, "POST", "/api/compose/shop", "application/json", body); rec.Code != http.StatusOK {
		t.Errorf("admin: got %d %s", rec.Code, rec.Body)
	}
}

func TestStackIsCreatedChangedAndDeleted(t *testing.T) {
	env, dir := newComposeEnv(t)
	admin := composeAdmin(env)
	file := filepath.Join(dir, "stacks", "shop", composeFileName)
	send := func(method string, form composeForm) (int, string) {
		rec := env.do(admin, method, "/api/compose/shop", "application/json", composeBody(form))
		return rec.Code, rec.Body.String()
	}

	touch(t, filepath.Join(dir, "bad"), "")
	if code, _ := send("POST", composeForm{YAML: composeYAML}); code != http.StatusUnprocessableEntity || hasOwnStack("shop") {
		t.Fatalf("a refused file was kept: %d", code)
	}
	os.Remove(filepath.Join(dir, "bad"))
	if code, body := send("POST", composeForm{YAML: composeYAML, Deploy: true}); code != http.StatusOK || !strings.Contains(body, "Container started") {
		t.Fatalf("create: %d %s", code, body)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("file: %v %v", info, err)
	}
	if code, _ := send("POST", composeForm{YAML: composeYAML}); code != http.StatusConflict {
		t.Errorf("second create: %d", code)
	}

	var shown struct{ Content, Version, File string }
	rec := env.do(admin, "GET", "/api/compose/shop", "", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &shown); err != nil || shown.Content != composeYAML || shown.File != file {
		t.Fatalf("show: %s", rec.Body)
	}

	changed := strings.Replace(composeYAML, "nginx", "caddy", 1)
	unchanged := func(why string, form composeForm, want int) {
		t.Helper()
		code, body := send("PUT", form)
		data, _ := os.ReadFile(file)
		if code != want || string(data) != composeYAML {
			t.Errorf("%s: got %d %s, file:\n%s", why, code, body, data)
		}
	}
	unchanged("old version", composeForm{YAML: changed, File: file, Version: "x"}, http.StatusConflict)
	unchanged("other file", composeForm{YAML: changed, File: "/etc/passwd", Version: shown.Version}, http.StatusBadRequest)
	touch(t, filepath.Join(dir, "bad"), "")
	unchanged("refused by compose", composeForm{YAML: changed, File: file, Version: shown.Version}, http.StatusUnprocessableEntity)
	os.Remove(filepath.Join(dir, "bad"))
	touch(t, filepath.Join(dir, "notes"), `The "TAG" variable is not set. Defaulting to a blank string.`)
	unchanged("unknown variable", composeForm{YAML: changed, File: file, Version: shown.Version, Deploy: true}, http.StatusUnprocessableEntity)
	os.Remove(filepath.Join(dir, "notes"))

	touch(t, filepath.Join(dir, "down"), "")
	if code, body := send("PUT", composeForm{YAML: changed, File: file, Version: shown.Version, Deploy: true}); code != http.StatusUnprocessableEntity || !strings.Contains(body, `"saved":true`) {
		t.Errorf("failed deploy: %d %s", code, body)
	}
	if data, _ := os.ReadFile(file); string(data) != changed {
		t.Errorf("file after a failed deploy:\n%s", data)
	}

	touch(t, filepath.Join(dir, "stacks", "shop", "data.db"), "")
	if rec := env.do(admin, "DELETE", "/api/compose/shop", "", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kept_data":true`) {
		t.Errorf("delete: %d %s", rec.Code, rec.Body)
	}
	if hasOwnStack("shop") {
		t.Error("the file is still there")
	}

	calls, _ := os.ReadFile(filepath.Join(dir, "log"))
	if strings.Contains(string(calls), "do-not-leak") {
		t.Error("docker compose got DockLog's own secrets")
	}
	if all := strings.Join(env.audits, "\n"); strings.Contains(all, "hunter2") {
		t.Errorf("audit log: %s", all)
	}
}

func TestStackNamesCannotLeaveTheFolder(t *testing.T) {
	env, _ := newComposeEnv(t)
	admin := composeAdmin(env)
	for _, name := range []string{"..%2Fescape", "MyApp", "-dash", "a%2Fb", ".."} {
		rec := env.do(admin, "POST", "/api/compose/"+name, "application/json", composeBody(composeForm{YAML: composeYAML}))
		if rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
			t.Errorf("%s: got %d", name, rec.Code)
		}
	}
	if stacks := ownStacks(); len(stacks) != 0 {
		t.Errorf("stacks: %v", stacks)
	}
}

func TestOnlyComposeFilesAreShown(t *testing.T) {
	dir := t.TempDir()
	runsHere := runsInDocker
	runsInDocker = func() bool { return false }
	t.Cleanup(func() { runsInDocker = runsHere })
	secret := filepath.Join(dir, "secret.yml")
	touch(t, secret, "password: hunter2\n")
	good := filepath.Join(dir, "compose.yml")
	touch(t, good, composeYAML)

	if text, err := (composeRunner{}).read(context.Background(), good); err != nil || text != composeYAML {
		t.Errorf("compose file: %q %v", text, err)
	}
	if text, err := (composeRunner{}).read(context.Background(), secret); err == nil || strings.Contains(text+err.Error(), "hunter2") {
		t.Errorf("other file: %q %v", text, err)
	}
	var script scriptError
	if _, err := (composeRunner{}).read(context.Background(), filepath.Join(dir, "gone.yml")); !errors.As(err, &script) || script.Code != 44 {
		t.Errorf("missing file: %v", err)
	}
	if err := checkComposeYAML("services: hunter2\n"); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("message quotes the file: %v", err)
	}
}

func TestLabelsCannotPointToSystemFiles(t *testing.T) {
	ok := composeProject{WorkingDir: "/srv/shop", ConfigFiles: []string{"/srv/shop/compose.yml"}}
	if reason := ok.fileProblem(); reason != "" {
		t.Error(reason)
	}
	for name, p := range map[string]composeProject{
		"not yaml":       {WorkingDir: "/srv", ConfigFiles: []string{"/etc/shadow"}},
		"system folder":  {WorkingDir: "/etc", ConfigFiles: []string{"/etc/x.yml"}},
		"root":           {WorkingDir: "/", ConfigFiles: []string{"/srv/x.yml"}},
		"other file dir": {WorkingDir: "/srv/a", ConfigFiles: []string{"/srv/a/x.yml", "/usr/bin/x.yml"}},
		"relative":       {WorkingDir: "srv", ConfigFiles: []string{"srv/x.yml"}},
		"no labels":      {},
		"hidden":         {WorkingDir: "/srv", ConfigFiles: ok.ConfigFiles, Hidden: true},
		"mixed":          {WorkingDir: "/srv", ConfigFiles: ok.ConfigFiles, Mixed: true},
	} {
		if p.fileProblem() == "" {
			t.Errorf("%s was accepted", name)
		}
	}
	if got := labelPaths("/srv/a", "x.yml, ../b/y.yml,/c.yml,"); !slices.Equal(got, []string{"/srv/a/x.yml", "/srv/b/y.yml", "/c.yml"}) {
		t.Errorf("paths: %v", got)
	}
}

func TestHostPathOf(t *testing.T) {
	mounts := []container.MountPoint{{Source: "/vol", Destination: "/app/data"}, {Source: "/stacks", Destination: "/app/data/compose_stacks"}}
	for inside, want := range map[string]string{
		"/app/data/x":                "/vol/x",
		"/app/data/compose_stacks/a": "/stacks/a",
		"/app/database":              "",
	} {
		if got, _ := hostPathOf(mounts, inside); got != want {
			t.Errorf("%s: got %q, want %q", inside, got, want)
		}
	}
}

func TestStartOrderFollowsDependencies(t *testing.T) {
	members := []composeMember{
		{ID: "1", Service: "app", DependsOn: dependencies("db:service_healthy:false,cache:service_started:false")},
		{ID: "2", Service: "cache", DependsOn: []string{"app"}}, // a loop must not hang
		{ID: "3", Service: "db"},
	}
	var got []string
	for _, m := range inStartOrder(members) {
		got = append(got, m.Service)
	}
	if !slices.Equal(got, []string{"db", "cache", "app"}) {
		t.Errorf("order: %v", got)
	}
}

// Users act on, and see, only their own containers of a project.
func TestProjectActionsAndViewKeepToTheUsersContainers(t *testing.T) {
	env, _ := newComposeEnv(t)
	env.containers = `[
	 {"Id":"web","Names":["/web"],"Image":"nginx","Labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"web"}},
	 {"Id":"secret-db","Names":["/secret-db"],"Image":"pg","Labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"db"}}]`
	const form = "application/x-www-form-urlencoded"
	user := env.addUser("user", false, true, false, "web")
	readonly := env.addUser("readonly", false, false, false, "")
	outsider := env.addUser("outsider", false, true, false, "other")

	rec := env.do(user, "GET", "/api/compose/shop", "", "")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Contains(body, "secret-db") || strings.Contains(body, "hunter2") || strings.Contains(body, "s3cret") || !strings.Contains(body, `"editable":false`) {
		t.Errorf("view: %d %s", rec.Code, body)
	}
	if rec := env.do(outsider, "GET", "/api/compose/shop", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("outsider view: %d", rec.Code)
	}

	for token, want := range map[string]int{user: http.StatusOK, readonly: http.StatusForbidden, outsider: http.StatusNotFound} {
		if rec := env.do(token, "POST", "/api/compose/shop/action", form, "action=remove"); rec.Code != want {
			t.Errorf("remove: got %d, want %d: %s", rec.Code, want, rec.Body)
		}
	}
	if rec := env.do(user, "POST", "/api/compose/shop/action", form, "action=stop"); rec.Code != http.StatusForbidden {
		t.Errorf("stop without the permission: %d", rec.Code)
	}
	if len(env.mutations) != 1 || !strings.HasSuffix(env.mutations[0], "/containers/web") {
		t.Errorf("Docker was asked: %v", env.mutations)
	}
}
