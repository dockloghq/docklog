package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"docklog/config"
	"docklog/db"
	"docklog/hosts"
	"docklog/middleware"
	"docklog/models"

	"github.com/gorilla/websocket"
)

const hostSecret = "0123456789abcdef0123456789abcdef"

func setHosts(t *testing.T, value string) []hosts.Host {
	t.Helper()
	t.Setenv("DOCKLOG_HOSTS", value)
	t.Setenv("DOCKLOG_HOSTS_SECRET", hostSecret)
	found, err := hosts.FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func setAgentSecret(t *testing.T) {
	middleware.AgentSecret = []byte(hostSecret)
	t.Cleanup(func() { middleware.AgentSecret = nil })
}

// hostEnv is a main DockLog with one other host, "nas", played by agent.
func hostEnv(t *testing.T, agent http.HandlerFunc) *permissionEnv {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	other := httptest.NewServer(agent)
	t.Cleanup(other.Close)
	env.server.registerHostRoutes(env.api, hosts.NewList(setHosts(t, "nas="+other.URL+"/base")))
	return env
}

func TestHostRequestsCarryOnlyTheUsersPermissions(t *testing.T) {
	var got *http.Request
	env := hostEnv(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Set-Cookie", "a=b")
		_, _ = w.Write([]byte(`[]`))
	})
	token := env.addUser("ana", false, true, false, "web*")

	req := httptest.NewRequest(http.MethodGet, "/api/hosts/nas/containers/a%2Fb/logs?tail=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Cookie", "secret=1")
	req.Header.Set("Origin", "http://example.com")
	rec := httptest.NewRecorder()
	env.server.echo.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Set-Cookie") != "" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if got.URL.EscapedPath() != "/base/api/containers/a%2Fb/logs" || got.URL.RawQuery != "tail=5" {
		t.Fatalf("asked for %s", got.URL)
	}
	if got.Header.Get("Cookie") != "" || got.Header.Get("Origin") != "" || strings.Contains(got.Header.Get("Authorization"), token) {
		t.Fatalf("the browser's credentials left this host: %v", got.Header)
	}
	user, err := hosts.Verify([]byte(hostSecret), strings.TrimPrefix(got.Header.Get("Authorization"), "Bearer "))
	if err != nil || user.Username != "ana" || user.IsAdmin || user.CanViewSystem || !user.CanStart || user.AllowedContainers != "web*" {
		t.Fatalf("user %+v, err %v", user, err)
	}
}

func TestHostRoutesForwardOnlyHostData(t *testing.T) {
	env := hostEnv(t, func(http.ResponseWriter, *http.Request) { t.Error("the request was forwarded") })
	admin := env.addUser("root", true, true, true, "")
	for _, path := range []string{
		"/api/hosts/nas/admin/users", "/api/hosts/nas/user/me", "/api/hosts/nas/token", "/api/hosts/nas/hosts/x/containers",
		"/api/hosts/nas/containers/../admin/users", "/api/hosts/nas/containers/%2e%2e/admin/users", "/api/hosts/nas/containers%2F..%2Fadmin/users",
		"/api/hosts/other/containers",
	} {
		if rec := env.do(admin, http.MethodGet, path, "", ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
	if rec := env.do("", http.MethodGet, "/api/hosts/nas/containers", "", ""); rec.Code < 400 {
		t.Errorf("without a token: %d", rec.Code)
	}
}

func TestHostFailuresDoNotEndTheSession(t *testing.T) {
	env := hostEnv(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	admin := env.addUser("root", true, true, true, "")
	if rec := env.do(admin, http.MethodGet, "/api/hosts/nas/containers", "", ""); rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "HOST_REFUSED") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHostStreamEndsWhenPermissionsChange(t *testing.T) {
	old := accessCheckInterval
	accessCheckInterval = 20 * time.Millisecond
	t.Cleanup(func() { accessCheckInterval = old })

	upgrader := websocket.Upgrader{Subprotocols: []string{"docklog-auth"}, CheckOrigin: func(*http.Request) bool { return true }}
	env := hostEnv(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/base/ws/logs/web" {
			t.Errorf("path %s", r.URL.Path)
		}
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		_, message, _ := ws.ReadMessage()
		_ = ws.WriteMessage(websocket.TextMessage, append([]byte("echo "), message...))
		_, _, _ = ws.ReadMessage()
	})
	token := env.addUser("ana", false, true, false, "web*")
	main := httptest.NewServer(env.server.echo)
	defer main.Close()

	dialer := websocket.Dialer{Subprotocols: []string{"docklog-auth", token}}
	ws, _, err := dialer.Dial(strings.Replace(main.URL, "http", "ws", 1)+"/ws/hosts/nas/logs/web", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	_ = ws.WriteMessage(websocket.TextMessage, []byte("hi"))
	if _, message, err := ws.ReadMessage(); err != nil || string(message) != "echo hi" {
		t.Fatalf("%q %v", message, err)
	}
	if _, err := db.DB.Exec(`UPDATE users SET allowed_containers = 'db' WHERE username = 'ana'`); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, _, err := ws.ReadMessage(); err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("the stream stayed open (%v)", err)
	}
}

func TestAgentAppliesTheMainUsersPermissions(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	setAgentSecret(t)
	local := env.addUser("ana@main", true, true, true, "")
	host := setHosts(t, "nas=http://nas")[0]
	sign := func(user models.UserClaims) string {
		token, err := host.Token(&user)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}

	ana := models.UserClaims{ID: 7, Username: "ana", IsRestrictedAccess: true, AllowedContainers: "web"}
	check := func(token, method, path string, want int) {
		t.Helper()
		if rec := env.do(token, method, path, "application/x-www-form-urlencoded", "action=start"); rec.Code != want {
			t.Fatalf("%s %s: %d %s, want %d", method, path, rec.Code, rec.Body, want)
		}
	}
	check(sign(ana), http.MethodGet, "/api/containers/web/inspect", http.StatusOK)
	check(sign(ana), http.MethodGet, "/api/containers/db/inspect", http.StatusForbidden)
	check(sign(ana), http.MethodPost, "/api/containers/web/action", http.StatusForbidden)
	check(sign(ana), http.MethodGet, "/api/admin/audit", http.StatusForbidden)
	ana.CanStart = true
	check(sign(ana), http.MethodPost, "/api/containers/web/action", http.StatusOK)

	if rec := env.do(local, http.MethodGet, "/api/admin/users", "", ""); strings.Contains(rec.Body.String(), "@main#") {
		t.Fatalf("the user list shows a visitor: %s", rec.Body)
	}

	ana.IsAdmin = true
	token := sign(ana)
	middleware.AgentSecret = []byte("another secret, also long enough!!")
	check(token, http.MethodGet, "/api/containers/web/inspect", http.StatusUnauthorized)
	middleware.AgentSecret = nil
	check(token, http.MethodGet, "/api/containers/web/inspect", http.StatusUnauthorized)

	// A normal session of the main DockLog is not a host token, even with the same key.
	middleware.AgentSecret, config.SecretKey = []byte(hostSecret), []byte(hostSecret)
	session, _, _ := middleware.IssueTokenPair(&ana)
	config.SecretKey = []byte("test-key")
	check(session, http.MethodGet, "/api/containers/web/inspect", http.StatusUnauthorized)
}
