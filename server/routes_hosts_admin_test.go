package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"docklog/config"
	"docklog/db"
	"docklog/hosts"
	"docklog/models"

	"github.com/gorilla/websocket"
)

const (
	jsonBody    = "application/json"
	savedSecret = "saved-secret-saved-secret-saved-secret"
)

// agentServer plays a DockLog that accepts only the given secret.
func agentServer(t *testing.T, secret string, clock time.Duration) *httptest.Server {
	t.Helper()
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Date", time.Now().Add(clock).UTC().Format(http.TimeFormat))
		if r.URL.Path == "/api/config" {
			if r.Header.Get("Authorization") != "" {
				t.Error("the token was sent before the address was known to be DockLog")
			}
			fmt.Fprint(w, `{"version":"1.2.0","allow_start":true,"runtime_mode":"docker","docker_available":true}`)
			return
		}
		user, err := hosts.Verify([]byte(secret), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, `{"username":%q}`, user.Username)
	}))
	t.Cleanup(agent.Close)
	return agent
}

func TestAdminsChangeHostsWhileDockLogRuns(t *testing.T) {
	env := hostEnv(t, func(http.ResponseWriter, *http.Request) {})
	admin := env.addUser("root", true, true, true, "")
	agent := agentServer(t, savedSecret, 0)
	send := func(method, path, body string, want int) string {
		t.Helper()
		rec := env.do(admin, method, path, jsonBody, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s, want %d", method, path, rec.Code, rec.Body, want)
		}
		if strings.Contains(rec.Body.String(), savedSecret) {
			t.Fatalf("%s %s sent the secret back: %s", method, path, rec.Body)
		}
		return rec.Body.String()
	}
	form := func(name, url, secret string) string {
		body, _ := json.Marshal(map[string]string{"name": name, "url": url, "secret": secret})
		return string(body)
	}

	send("POST", "/api/admin/hosts", form("vps", agent.URL, savedSecret), 200)
	if names := send("GET", "/api/hosts", "", 200); !strings.Contains(names, `["local","nas","vps"]`) {
		t.Fatalf("hosts %s", names)
	}
	send("GET", "/api/hosts/vps/containers", "", 200)
	for _, bad := range []string{
		form("VPS", agent.URL, savedSecret), form("nas", agent.URL, savedSecret), form("local", agent.URL, savedSecret), form("a/b", agent.URL, savedSecret),
		form("x", "10.0.0.5:8000", savedSecret), form("x", "http://me:pw@x", savedSecret), form("x", "http://x?a=b", savedSecret), form("x", agent.URL, "short"), "{",
	} {
		send("POST", "/api/admin/hosts", bad, 400)
	}

	// An edit without a secret keeps the saved one, also under a new name.
	send("PUT", "/api/admin/hosts/1", form("cloud", agent.URL+"/", ""), 200)
	send("GET", "/api/hosts/vps/containers", "", 404)
	send("GET", "/api/hosts/cloud/containers", "", 200)
	send("PUT", "/api/admin/hosts/9", form("y", agent.URL, savedSecret), 404)
	send("GET", "/api/admin/hosts", "", 200)

	var stored string
	if err := db.DB.QueryRow("SELECT secret FROM hosts").Scan(&stored); err != nil || strings.Contains(stored, savedSecret) {
		t.Fatalf("stored %q %v", stored, err)
	}
	// A restart reads it back, and another SECRET_KEY cannot.
	if host, ok := hosts.NewList(nil).Find("cloud"); !ok || host.URL.JoinPath("api").String() != agent.URL+"/api" {
		t.Fatal("the host is gone after a restart")
	}
	config.SecretKey = []byte("another key")
	if entries := hosts.NewList(nil).Entries(); len(entries) != 1 || entries[0].Problem == "" || len(hosts.NewList(nil).All()) != 0 {
		t.Fatalf("entries %+v", entries)
	}
	config.SecretKey = []byte("test-key")

	send("DELETE", "/api/admin/hosts/1", "", 204)
	send("DELETE", "/api/admin/hosts/1", "", 404)
	send("GET", "/api/hosts/cloud/containers", "", 404)
	if log := strings.Join(env.audits, "\n"); strings.Contains(log, savedSecret) || strings.Count(log, "Host:") != 3 {
		t.Fatalf("audit log:\n%s", log)
	}
}

func TestOnlyAdminsOfThisDockLogChangeHosts(t *testing.T) {
	env := hostEnv(t, func(http.ResponseWriter, *http.Request) { t.Error("the request was forwarded") })
	admin := env.addUser("root", true, true, true, "")
	staff := env.addUser("ana", false, true, true, "")
	routes := [][2]string{{"GET", ""}, {"POST", ""}, {"PUT", "/1"}, {"DELETE", "/1"}, {"POST", "/test"}}
	check := func(who, token string) {
		t.Helper()
		for _, route := range routes {
			if rec := env.do(token, route[0], "/api/admin/hosts"+route[1], jsonBody, "{}"); rec.Code != http.StatusForbidden && rec.Code != http.StatusUnauthorized {
				t.Errorf("%s: %s %s: %d %s", who, route[0], route[1], rec.Code, rec.Body)
			}
		}
	}
	check("staff", staff)
	check("nobody", "")
	setAgentSecret(t)
	visitor, err := setHosts(t, "nas=http://nas")[0].Token(&models.UserClaims{ID: 7, Username: "boss", IsAdmin: true})
	if err != nil {
		t.Fatal(err)
	}
	check("an admin of the main DockLog", visitor)
	if rec := env.do(admin, "GET", "/api/hosts/nas/admin/hosts", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("forwarded: %d", rec.Code)
	}
	config.AuthDisabled = true
	check("sign-in turned off", admin)
}

func TestHostTestNamesTheProblem(t *testing.T) {
	env := hostEnv(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "<html>a printer</html>") })
	admin := env.addUser("root", true, true, true, "")
	good, late := agentServer(t, savedSecret, 0), agentServer(t, "a different secret, long enough too", -time.Hour)
	redirect := httptest.NewServer(http.RedirectHandler("https://docklog.example.com/x", http.StatusFound))
	defer redirect.Close()
	gone := httptest.NewServer(nil)
	gone.Close()

	for _, c := range []struct{ name, url, secret, want string }{
		{"x", good.URL, savedSecret, `"ok":true`},
		{"x", good.URL, "a different secret, long enough too", "does not accept the secret"},
		{"x", late.URL, savedSecret, "clocks"},
		{"x", redirect.URL, savedSecret, "redirects to https://docklog.example.com."},
		{"x", gone.URL, savedSecret, "own address"},
		{"nas", "", "", "not DockLog"},
	} {
		body, _ := json.Marshal(map[string]string{"name": c.name, "url": c.url, "secret": c.secret})
		rec := env.do(admin, "POST", "/api/admin/hosts/test", jsonBody, string(body))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), c.want) || strings.Contains(rec.Body.String(), "printer") {
			t.Errorf("%s: %d %s, want %s", c.url, rec.Code, rec.Body, c.want)
		}
	}
}

func TestStreamsEndWhenTheirHostIsRemoved(t *testing.T) {
	old := accessCheckInterval
	accessCheckInterval = 20 * time.Millisecond
	t.Cleanup(func() { accessCheckInterval = old })

	env := hostEnv(t, func(http.ResponseWriter, *http.Request) {})
	admin := env.addUser("root", true, true, true, "")
	upgrader := websocket.Upgrader{Subprotocols: []string{"docklog-auth"}, CheckOrigin: func(*http.Request) bool { return true }}
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ws, err := upgrader.Upgrade(w, r, nil); err == nil {
			defer ws.Close()
			_ = ws.WriteMessage(websocket.TextMessage, []byte("line"))
			_, _, _ = ws.ReadMessage()
		}
	}))
	defer agent.Close()
	env.do(admin, "POST", "/api/admin/hosts", jsonBody, fmt.Sprintf(`{"name":"vps","url":%q,"secret":%q}`, agent.URL, savedSecret))

	main := httptest.NewServer(env.server.echo)
	defer main.Close()
	dialer := websocket.Dialer{Subprotocols: []string{"docklog-auth", admin}}
	ws, _, err := dialer.Dial(strings.Replace(main.URL, "http", "ws", 1)+"/ws/hosts/vps/logs/web", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, _, err := ws.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	env.do(admin, "DELETE", "/api/admin/hosts/1", "", "")
	start := time.Now()
	if _, _, err := ws.ReadMessage(); err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("the stream stayed open (%v)", err)
	}
}
