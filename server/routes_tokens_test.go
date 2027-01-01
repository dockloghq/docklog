package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"docklog/db"
	"docklog/hosts"
	"docklog/models"
	"docklog/services"
)

func TestAPITokens(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	env.containers = "[]"
	env.server.registerMetricsRoute(hosts.NewList(nil))
	session := env.addUser("root", true, true, true, "")
	if _, err := db.DB.Exec("UPDATE users SET password = ''"); err != nil {
		t.Fatal(err)
	}
	create := func(readOnly string) string {
		form := url.Values{"name": {"script"}, "days": {"30"}, "read_only": {readOnly}}
		rec := env.do(session, "POST", "/api/user/tokens", "application/x-www-form-urlencoded", form.Encode())
		var answer struct{ Token string }
		if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil || rec.Code != http.StatusCreated {
			t.Fatalf("create: %d %s", rec.Code, rec.Body)
		}
		return answer.Token
	}
	reader, full := create("true"), create("false")
	for _, test := range []struct {
		name, token, method, path string
		want                      int
	}{
		{"read", reader, "GET", "/api/containers", 200},
		{"who am I", reader, "GET", "/api/user/me", 200},
		{"read-only action", reader, "POST", "/api/containers/web/action", 403},
		{"make more tokens", full, "POST", "/api/user/tokens", 403},
		{"list tokens", full, "GET", "/api/user/tokens", 403},
		{"sign out", full, "POST", "/api/user/sign-out-everywhere", 403},
		{"change users", full, "PUT", "/api/admin/users/1/password", 403},
		{"wrong", full + "x", "GET", "/api/containers", 401},
		{"socket", full, "GET", "/ws/system-stats", 401},
		{"metrics", reader, "GET", "/metrics", 200},
		{"metrics without a token", "", "GET", "/metrics", 401},
	} {
		if rec := env.do(test.token, test.method, test.path, "", ""); rec.Code != test.want {
			t.Errorf("%s: %d %s, want %d", test.name, rec.Code, rec.Body, test.want)
		}
	}
	if rec := env.do(full, "POST", "/api/containers/web/action", "application/x-www-form-urlencoded", "action=start"); rec.Code != 200 {
		t.Errorf("full action: %d %s", rec.Code, rec.Body)
	}
	if _, err := db.DB.Exec("UPDATE api_tokens SET expires_at = 1 WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if rec := env.do(reader, "GET", "/api/containers", "", ""); rec.Code != 401 {
		t.Errorf("expired: %d", rec.Code)
	}
	if rec := env.do(session, "DELETE", "/api/user/tokens/2", "", ""); rec.Code != 204 {
		t.Errorf("delete: %d", rec.Code)
	}
	if rec := env.do(full, "GET", "/api/containers", "", ""); rec.Code != 401 {
		t.Errorf("deleted: %d", rec.Code)
	}
}

func TestMetricsText(t *testing.T) {
	text := metricsText([]string{"local", "nas"},
		[]services.HostSample{{ListName: "local", CPU: 12.5}, {ListName: "nas", Problem: "has not been reachable"}},
		[][]models.Container{{
			{Name: "web", Image: `odd"image`, State: "running", CPU: 3, Memory: 2048, Health: "unhealthy"},
			{Name: "job", State: "exited", CPU: 9},
		}, nil})
	for _, want := range []string{
		"docklog_host_up{host=\"local\"} 1\n", "docklog_host_up{host=\"nas\"} 0\n", "docklog_host_cpu_percent{host=\"local\"} 12.5\n",
		`docklog_container_running{host="local",name="web",image="odd\"image",project=""} 1`,
		`docklog_container_healthy{host="local",name="web"} 0`, `docklog_container_memory_bytes{host="local",name="web"} 2048`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in\n%s", want, text)
		}
	}
	if strings.Contains(text, `cpu_percent{host="local",name="job"}`) || strings.Contains(text, `cpu_percent{host="nas"}`) {
		t.Error("values of something that does not run")
	}
}
