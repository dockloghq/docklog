package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"docklog/config"
	"docklog/db"
	"docklog/middleware"
	"docklog/models"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

type permissionEnv struct {
	t         *testing.T
	server    *Server
	api       *echo.Group
	mu        sync.Mutex
	mutations []string
	audits    []string
	// containers is what Docker lists, as JSON.
	containers string
	// refusePull makes Docker refuse every pull at once.
	refusePull bool
}

func newPermissionEnv(t *testing.T) *permissionEnv {
	t.Helper()
	t.Setenv("SETTINGS_DIR", t.TempDir())
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { db.DB.Close() })

	env := &permissionEnv{t: t}
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			env.mu.Lock()
			env.mutations = append(env.mutations, r.Method+" "+r.URL.Path)
			env.mu.Unlock()
		}
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/info"):
			fmt.Fprint(w, `{"Swarm":{"NodeID":"n1","LocalNodeState":"active","ControlAvailable":true}}`)
		case strings.HasSuffix(path, "/nodes"):
			fmt.Fprint(w, `[{"ID":"n1","Spec":{"Role":"manager"}}]`)
		case strings.HasSuffix(path, "/services"):
			fmt.Fprint(w, `[{"ID":"s1","Spec":{"Name":"web"}},{"ID":"s2","Spec":{"Name":"secret-db"}}]`)
		case strings.HasSuffix(path, "/tasks"):
			fmt.Fprint(w, `[{"ID":"t1","ServiceID":"s1","Status":{"State":"running"}},{"ID":"t2","ServiceID":"s2","Status":{"State":"running"}}]`)
		case r.Method == http.MethodGet && strings.Contains(path, "/services/"):
			name := path[strings.LastIndex(path, "/")+1:]
			spec := fmt.Sprintf(`{"Name":%q,"Mode":{"Replicated":{"Replicas":1}},"TaskTemplate":{"ContainerSpec":{"Args":["s3cret"],"Env":["PASSWORD=hunter2"]}}}`, name)
			fmt.Fprintf(w, `{"ID":%q,"Spec":%s,"PreviousSpec":%s}`, name, spec, spec)
		case strings.HasSuffix(path, "/containers/json") && env.containers != "":
			fmt.Fprint(w, env.containers)
		case strings.HasSuffix(path, "/containers/create"):
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"Id":"new-id"}`)
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/json"):
			parts := strings.Split(path, "/")
			name := parts[len(parts)-2]
			fmt.Fprintf(w, `{"Id":%q,"Name":%q,"State":{"Running":false},"Path":"run","Args":["--password=s3cret"],"Config":{"Image":"nginx","Env":["PASSWORD=hunter2"],"Cmd":["--password=s3cret"],"Healthcheck":{"Test":["CMD","s3cret"]}},"HostConfig":{}}`, name, "/"+name)
		case strings.Contains(path, "/images/create") && env.refusePull:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"message":"not found"}`)
		case strings.Contains(path, "/images/create"):
			fmt.Fprint(w, `{"status":"done"}`)
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			fmt.Fprint(w, `{}`)
		}
	}))
	t.Cleanup(docker.Close)

	cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+strings.TrimPrefix(docker.URL, "http://")), client.WithVersion("1.44"))
	if err != nil {
		t.Fatalf("docker client: %v", err)
	}

	env.server = New(Deps{Docker: cli, AuditLogger: func(_ int, username, action, resource, status, _ string) {
		env.audits = append(env.audits, strings.Join([]string{username, action, resource, status}, " "))
	}})
	api := env.server.echo.Group("/api")
	env.api = api
	env.server.setupAPIMiddleware(api)
	env.server.registerSystemRoutes(api)
	env.server.registerContainerRoutes(api)
	env.server.registerComposeRoutes(api)
	env.server.registerUserRoutes(api)
	env.server.registerAdminRoutes(api)
	env.server.registerSwarmRoutes(api)
	env.server.registerWebSocketRoutes()
	env.server.registerSwarmWebSocketRoutes()
	return env
}

func setActionFlags(t *testing.T, enabled bool) {
	t.Helper()
	oldStart, oldDelete, oldKey, oldAuth := config.CanStart, config.CanDelete, config.SecretKey, config.AuthDisabled
	config.CanStart, config.CanDelete, config.SecretKey, config.AuthDisabled = enabled, enabled, []byte("test-key"), false
	t.Cleanup(func() {
		config.CanStart, config.CanDelete, config.SecretKey, config.AuthDisabled = oldStart, oldDelete, oldKey, oldAuth
	})
}

// addUser stores a user and returns an access token for it.
func (e *permissionEnv) addUser(name string, admin, operate, viewSystem bool, pattern string) string {
	e.t.Helper()
	res, err := db.DB.Exec(
		`INSERT INTO users (username, password, is_admin, password_changed, can_start, can_delete, can_view_system, is_restricted_access, allowed_containers)
		 VALUES (?, 'x', ?, 1, ?, ?, ?, ?, ?)`, name, admin, operate, operate, viewSystem, pattern != "", pattern)
	if err != nil {
		e.t.Fatalf("insert %s: %v", name, err)
	}
	id, _ := res.LastInsertId()
	token, _, err := middleware.IssueTokenPair(&models.UserClaims{ID: int(id), Username: name, PasswordVersion: 1})
	if err != nil {
		e.t.Fatalf("token: %v", err)
	}
	return token
}

func (e *permissionEnv) do(token, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	e.server.echo.ServeHTTP(rec, req)
	return rec
}

func TestSystemAndStorageRoutesEnforcePermissions(t *testing.T) {
	const jsonType = "application/json"
	routes := []struct {
		method, path, body      string
		viewer, operator, admin bool
	}{
		{"GET", "/api/system/history", "", true, false, true},
		{"GET", "/api/system/stats", "", true, false, true},
		{"GET", "/api/system/docker-df", "", true, false, true},
		{"GET", "/api/system/docker-resources", "", true, false, true},
		{"GET", "/api/system/db-stats", "", true, false, true},
		{"GET", "/api/swarm/nodes", "", true, false, true},
		{"GET", "/api/swarm/secrets", "", true, false, true},
		{"GET", "/api/swarm/configs", "", true, false, true},
		{"POST", "/api/system/docker-prune", `{"target":"volumes"}`, false, false, true},
		{"DELETE", "/api/system/docker-resources/volumes/data", "", false, false, true},
		{"POST", "/api/system/vacuum", "", false, false, true},
		{"POST", "/api/system/logc", `{}`, false, false, true},
		{"POST", "/api/system/general", `{}`, false, false, true},
		{"POST", "/api/containers/web/pull-update", "", false, true, true},
		{"POST", "/api/containers/web/recreate", "", false, true, true},
	}

	setActionFlags(t, true)
	env := newPermissionEnv(t)
	users := []struct {
		name, token string
		allowed     func(i int) bool
	}{
		{"readonly", env.addUser("readonly", false, false, false, ""), func(int) bool { return false }},
		{"viewer", env.addUser("viewer", false, false, true, ""), func(i int) bool { return routes[i].viewer }},
		{"operator", env.addUser("operator", false, true, false, ""), func(i int) bool { return routes[i].operator }},
		{"admin", env.addUser("admin", true, true, false, ""), func(i int) bool { return routes[i].admin }},
		{"storage-operator", env.addUser("storage-operator", false, true, true, ""), func(i int) bool {
			return routes[i].viewer || routes[i].operator || strings.Contains(routes[i].path, "/docker-")
		}},
	}
	for _, user := range users {
		for i, route := range routes {
			rec := env.do(user.token, route.method, route.path, jsonType, route.body)
			if allowed := rec.Code != http.StatusForbidden; allowed != user.allowed(i) {
				t.Errorf("%s %s %s: got %d, want allowed=%v (%s)", user.name, route.method, route.path, rec.Code, user.allowed(i), rec.Body)
			}
		}
	}
}

func TestReadsStayAvailableToReadOnlyUsers(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	token := env.addUser("readonly", false, false, false, "")
	for _, path := range []string{"/api/containers/web/inspect", "/api/system/logc", "/api/system/general", "/api/user/me"} {
		if rec := env.do(token, "GET", path, "", ""); rec.Code != http.StatusOK {
			t.Errorf("GET %s: got %d %s", path, rec.Code, rec.Body)
		}
	}
}

func TestServerFlagsApplyToEveryAccount(t *testing.T) {
	setActionFlags(t, false)
	env := newPermissionEnv(t)
	token := env.addUser("admin", true, true, true, "")
	for _, path := range []string{"/api/system/docker-prune", "/api/containers/web/pull-update", "/api/containers/web/recreate"} {
		if rec := env.do(token, "POST", path, "application/json", `{"target":"volumes"}`); rec.Code != http.StatusForbidden {
			t.Errorf("POST %s: got %d, want 403", path, rec.Code)
		}
	}
	if len(env.mutations) != 0 {
		t.Fatalf("Docker was changed: %v", env.mutations)
	}
}

func TestRecreateAndPullRespectContainerScope(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	token := env.addUser("scoped", false, true, false, "web")
	for _, action := range []string{"pull-update", "recreate"} {
		if rec := env.do(token, "POST", "/api/containers/secret-db/"+action, "", ""); rec.Code != http.StatusForbidden {
			t.Errorf("%s: got %d, want 403", action, rec.Code)
		}
	}
	if len(env.mutations) != 0 {
		t.Fatalf("Docker was changed: %v", env.mutations)
	}
	if rec := env.do(token, "POST", "/api/containers/web/recreate", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("recreate in scope: got %d %s", rec.Code, rec.Body)
	}
	got := strings.Join(env.audits, "\n")
	for _, want := range []string{"scoped pull secret-db Forbidden", "scoped recreate secret-db Forbidden", "scoped recreate web Success"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing audit %q in:\n%s", want, got)
		}
	}
}

func TestRefusedPullIsAudited(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	env.refusePull = true
	token := env.addUser("admin", true, true, true, "")
	if rec := env.do(token, "POST", "/api/containers/web/pull-update", "", ""); rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d, want 502", rec.Code)
	}
	if got := strings.Join(env.audits, "\n"); !strings.Contains(got, "admin pull web Error") {
		t.Errorf("missing audit entry in:\n%s", got)
	}
}

func TestSwarmRespectsScopeAndPermissions(t *testing.T) {
	setActionFlags(t, true)
	oldRestart := config.CanRestart
	config.CanRestart = true
	t.Cleanup(func() { config.CanRestart = oldRestart })
	env := newPermissionEnv(t)
	readonly := env.addUser("readonly", false, false, false, "web")
	operator := env.addUser("operator", false, true, false, "web")
	admin := env.addUser("admin", true, true, false, "")
	if _, err := db.DB.Exec("UPDATE users SET can_restart = can_delete"); err != nil {
		t.Fatal(err)
	}

	for token, want := range map[string]models.SwarmOverview{
		readonly: {ServicesCount: 1, TasksCount: 1, RunningTasksCount: 1},
		admin:    {ServicesCount: 2, TasksCount: 2, RunningTasksCount: 2, NodesCount: 1, ManagersCount: 1, NodeID: "n1"},
	} {
		want.Active, want.LocalNodeState, want.ControlAvailable = true, "active", true
		var got models.SwarmOverview
		if err := json.Unmarshal(env.do(token, "GET", "/api/swarm/overview", "", "").Body.Bytes(), &got); err != nil || got != want {
			t.Errorf("overview: got %+v, want %+v (%v)", got, want, err)
		}
	}

	rec := env.do(readonly, "GET", "/api/swarm/services/web", "", "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("service env not masked: %d %s", rec.Code, rec.Body)
	}

	for _, tc := range []struct{ token, service string }{{readonly, "web"}, {operator, "secret-db"}} {
		scale := env.do(tc.token, "POST", "/api/swarm/services/"+tc.service+"/scale", "application/json", `{"replicas":3}`)
		remove := env.do(tc.token, "DELETE", "/api/swarm/services/"+tc.service, "", "")
		if scale.Code != http.StatusForbidden || remove.Code != http.StatusForbidden {
			t.Errorf("%s: scale=%d delete=%d, want 403", tc.service, scale.Code, remove.Code)
		}
	}
	if len(env.mutations) != 0 {
		t.Fatalf("Docker was changed: %v", env.mutations)
	}
	got := strings.Join(env.audits, "\n")
	for _, want := range []string{"readonly swarm:scale web Forbidden", "operator swarm:delete secret-db Forbidden"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing audit %q in:\n%s", want, got)
		}
	}
	if rec := env.do(operator, "POST", "/api/swarm/services/web/scale", "application/json", `{"replicas":3}`); rec.Code != http.StatusOK {
		t.Errorf("scale in scope: got %d %s", rec.Code, rec.Body)
	}
}

func TestCommandsFollowShellPermission(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	readonly := env.addUser("readonly", false, false, false, "")
	shell := env.addUser("shell", false, false, false, "")
	admin := env.addUser("admin", true, true, false, "")
	if _, err := db.DB.Exec("UPDATE users SET can_shell = 1 WHERE username = 'shell'"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/containers/web/inspect", "/api/swarm/services/web"} {
		for token, visible := range map[string]bool{readonly: false, shell: true, admin: true} {
			rec := env.do(token, "GET", path, "", "")
			if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "s3cret") != visible {
				t.Errorf("%s: code %d, want command visible=%v: %s", path, rec.Code, visible, rec.Body)
			}
			if token == readonly && strings.Contains(rec.Body.String(), "hunter2") {
				t.Errorf("%s: environment value not masked: %s", path, rec.Body)
			}
		}
	}
	for token, allowed := range map[string]bool{readonly: false, shell: true, admin: true} {
		if rec := env.do(token, "GET", "/api/containers/web/top", "", ""); (rec.Code != http.StatusForbidden) != allowed {
			t.Errorf("top: got %d, want allowed=%v", rec.Code, allowed)
		}
	}
}

func TestHeaderStatsStreamIsOpenToSignedInUsers(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	web := httptest.NewServer(env.server.echo)
	defer web.Close()
	dial := func(token string) (*websocket.Conn, *http.Response, error) {
		return websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(web.URL, "http")+"/ws/system-stats",
			http.Header{"Authorization": {"Bearer " + token}})
	}

	for _, token := range []string{
		env.addUser("readonly", false, false, false, ""),
		env.addUser("restricted", false, false, false, "web*"),
	} {
		ws, _, err := dial(token)
		if err != nil {
			t.Fatalf("read-only user was refused: %v", err)
		}
		ws.Close()
	}

	disabled := env.addUser("disabled", false, false, false, "")
	if _, err := db.DB.Exec("UPDATE users SET is_active = 0 WHERE username = 'disabled'"); err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{"signed out": "", "disabled": disabled} {
		if ws, _, err := dial(token); err == nil {
			ws.Close()
			t.Errorf("%s user could open the stream", name)
		}
	}
}

func TestViewSystemPermissionCanBeGrantedAndKept(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	admin := env.addUser("admin", true, true, true, "")
	staff := env.addUser("staff", false, false, false, "")

	granted := func() bool {
		var me models.User
		body, _ := io.ReadAll(env.do(staff, "GET", "/api/user/me", "", "").Body)
		if err := json.Unmarshal(body, &me); err != nil {
			t.Fatalf("me: %v", err)
		}
		return me.CanViewSystem
	}
	update := func(form url.Values) {
		rec := env.do(admin, "PUT", "/api/admin/users/2/permissions", "application/x-www-form-urlencoded", form.Encode())
		if rec.Code != http.StatusOK {
			t.Fatalf("update: %d %s", rec.Code, rec.Body)
		}
	}
	if granted() {
		t.Fatal("must be off by default")
	}
	update(url.Values{"can_view_system": {"true"}})
	if !granted() {
		t.Fatal("grant was not saved")
	}
	update(url.Values{"can_start": {"true"}}) // older client without the field
	if !granted() {
		t.Fatal("an update without the field must keep the grant")
	}
	update(url.Values{"can_view_system": {"false"}})
	if granted() {
		t.Fatal("revoke was not saved")
	}
}

func TestRestrictedUserWithoutPatternSeesNothing(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	admin := env.addUser("admin", true, true, true, "")
	form := url.Values{"username": {"blank"}, "password": {"password123"}, "is_restricted_access": {"true"}}
	if rec := env.do(admin, "POST", "/api/admin/users", "application/x-www-form-urlencoded", form.Encode()); rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var pattern string
	if err := db.DB.QueryRow("SELECT allowed_containers FROM users WHERE username = 'blank'").Scan(&pattern); err != nil || pattern != "" {
		t.Fatalf("pattern = %q, err = %v", pattern, err)
	}
}

func TestOpenStreamClosesWhenAccessIsRemoved(t *testing.T) {
	setActionFlags(t, true)
	oldInterval := accessCheckInterval
	accessCheckInterval = 20 * time.Millisecond
	t.Cleanup(func() { accessCheckInterval = oldInterval })
	env := newPermissionEnv(t)

	for _, tc := range []struct {
		name, revoke string
		allowed      accessCheck
	}{
		{"stats", "can_view_system = 0", canViewSystem},
		{"shell", "can_shell = 0", withShell(canSeeResource("web"))},
		{"scope", "is_restricted_access = 1, allowed_containers = 'other'", canSeeResource("web")},
		{"disabled", "is_active = 0", canSeeResource("web")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := env.addUser(tc.name, false, false, true, "")
			if _, err := db.DB.Exec("UPDATE users SET can_shell = 1, is_active = 1 WHERE username = ?", tc.name); err != nil {
				t.Fatal(err)
			}
			path := "/test-ws/" + tc.name
			env.server.echo.GET(path, func(c echo.Context) error {
				ws, err := middleware.UpgradeAuthenticatedWS(c)
				if err != nil {
					return err
				}
				defer ws.Close()
				defer closeOnAccessLoss(c, ws, tc.allowed)()
				ws.ReadMessage()
				return nil
			})
			web := httptest.NewServer(env.server.echo)
			defer web.Close()
			ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(web.URL, "http")+path, http.Header{"Authorization": {"Bearer " + token}})
			if err != nil {
				t.Fatal(err)
			}
			defer ws.Close()

			closed := make(chan error, 1)
			go func() { _, _, err := ws.ReadMessage(); closed <- err }()
			select {
			case err := <-closed:
				t.Fatalf("closed while access was valid: %v", err)
			case <-time.After(150 * time.Millisecond):
			}
			if _, err := db.DB.Exec("UPDATE users SET "+tc.revoke+" WHERE username = ?", tc.name); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-closed:
				if !websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
					t.Fatalf("got %v, want a policy close", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("still open after access was removed")
			}
		})
	}
}

func dbExec(query string) (int64, error) {
	res, err := db.DB.Exec(query)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
