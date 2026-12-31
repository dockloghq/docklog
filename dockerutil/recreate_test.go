package dockerutil

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/moby/moby/client"
)

const oldContainer = `{"Id":"aaaaaaaaaaaaaaaa","Name":"/db","RestartCount":0,
"State":{"Running":true},
"Image":"sha256:old",
"Config":{"Image":"postgres:16","Hostname":"aaaaaaaaaaaa","Env":["PG_MAJOR=16","TZ=UTC"]},
"HostConfig":{"NetworkMode":"front","Binds":["conf:/etc/conf"]},
"Mounts":[{"Type":"volume","Name":"conf","Destination":"/etc/conf","RW":true},{"Type":"volume","Name":"anon1","Destination":"/data","RW":true}],
"NetworkSettings":{"Networks":{
 "front":{"Aliases":["web","aaaaaaaaaaaa"]},
 "back":{"Aliases":["pg"],"IPAMConfig":{"IPv4Address":"10.0.0.9"}}}}}`

// fakeDocker tracks which containers exist, so tests can assert the end state.
type fakeDocker struct {
	mu         sync.Mutex
	failOn     string
	oldName    string
	oldRunning bool
	oldExists  bool
	newExists  bool
	createBody map[string]any
	connected  map[string]string
}

func (f *fakeDocker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	call := r.Method + " " + r.URL.Path[strings.Index(r.URL.Path[1:], "/")+1:]
	body, _ := io.ReadAll(r.Body)
	if f.failOn != "" && strings.HasPrefix(call, f.failOn) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"message":"boom"}`)
		return
	}
	switch {
	case strings.Contains(call, "/images/"):
		_, _ = io.WriteString(w, `{"Id":"sha256:old","Config":{"Env":["PG_MAJOR=16"]}}`)
		return
	case strings.HasSuffix(call, "/json"):
		_, _ = io.WriteString(w, strings.Replace(oldContainer, "/db", "/"+f.oldName, 1))
		return
	case strings.HasSuffix(call, "/create"):
		_ = json.Unmarshal(body, &f.createBody)
		f.newExists = true
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"Id":"new1"}`)
		return
	case strings.HasSuffix(call, "/rename"):
		f.oldName = r.URL.Query().Get("name")
	case strings.HasSuffix(call, "aaaaaaaaaaaaaaaa/stop"):
		f.oldRunning = false
	case strings.HasSuffix(call, "aaaaaaaaaaaaaaaa/start"):
		f.oldRunning = true
	case strings.HasPrefix(call, "DELETE") && strings.HasSuffix(call, "aaaaaaaaaaaaaaaa"):
		f.oldExists = false
	case strings.HasPrefix(call, "DELETE"):
		f.newExists = false
	case strings.HasSuffix(call, "/connect"):
		f.connected[strings.Split(call, "/")[2]] = string(body)
	}
	w.WriteHeader(http.StatusNoContent)
}

func runRecreate(t *testing.T, failOn string) (*fakeDocker, RecreateResult, error) {
	t.Helper()
	f := &fakeDocker{failOn: failOn, oldName: "db", oldRunning: true, oldExists: true, connected: map[string]string{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	cli, err := client.NewClientWithOpts(client.WithHost(srv.URL), client.WithVersion("1.52"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cli.Close() })
	old, err := cli.ContainerInspect(context.Background(), "aaaaaaaaaaaaaaaa", client.ContainerInspectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := RecreateContainer(context.Background(), cli, old.Container, RecreateOptions{})
	return f, res, err
}

func TestRecreateKeepsNetworksAndVolumes(t *testing.T) {
	f, res, err := runRecreate(t, "")
	if err != nil || res.ID != "new1" || f.oldExists || !f.newExists {
		t.Fatalf("res=%+v err=%v old=%v new=%v", res, err, f.oldExists, f.newExists)
	}
	host := f.createBody["HostConfig"].(map[string]any)
	binds, _ := json.Marshal(host["Binds"])
	if string(binds) != `["conf:/etc/conf","anon1:/data"]` {
		t.Errorf("binds = %s", binds)
	}
	if f.createBody["Hostname"] != "" {
		t.Errorf("old container ID kept as hostname: %v", f.createBody["Hostname"])
	}
	if env, _ := json.Marshal(f.createBody["Env"]); string(env) != `["TZ=UTC"]` {
		t.Errorf("env = %s, want only the user's variable", env)
	}
	front, _ := json.Marshal(f.createBody["NetworkingConfig"])
	if !strings.Contains(string(front), `"Aliases":["web"]`) {
		t.Errorf("primary network = %s", front)
	}
	if back := f.connected["back"]; !strings.Contains(back, `"pg"`) || !strings.Contains(back, "10.0.0.9") {
		t.Errorf("second network = %s", back)
	}
}

func TestRecreateRestoresOriginalOnFailure(t *testing.T) {
	for _, step := range []string{"POST /containers/create", "POST /networks/back/connect", "POST /containers/new1/start"} {
		f, _, err := runRecreate(t, step)
		if err == nil || !strings.Contains(err.Error(), "original container restored") {
			t.Errorf("%s: err = %v", step, err)
		}
		if !f.oldExists || !f.oldRunning || f.oldName != "db" || f.newExists {
			t.Errorf("%s: exists=%v running=%v name=%s new=%v", step, f.oldExists, f.oldRunning, f.oldName, f.newExists)
		}
	}
}

func TestRecreateRefusesAutoRemove(t *testing.T) {
	f := &fakeDocker{oldName: "db"}
	srv := httptest.NewServer(f)
	defer srv.Close()
	cli, _ := client.NewClientWithOpts(client.WithHost(srv.URL), client.WithVersion("1.52"))
	defer cli.Close()
	old, err := cli.ContainerInspect(context.Background(), "x", client.ContainerInspectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	old.Container.HostConfig.AutoRemove = true
	if _, err := RecreateContainer(context.Background(), cli, old.Container, RecreateOptions{}); !errors.Is(err, ErrAutoRemove) {
		t.Fatalf("err = %v", err)
	}
}

func TestRecreateWarnsWithoutOldImage(t *testing.T) {
	f, res, err := runRecreate(t, "GET /images/")
	if err != nil || res.Warning == "" {
		t.Fatalf("warning = %q, err = %v", res.Warning, err)
	}
	if env, _ := json.Marshal(f.createBody["Env"]); string(env) != `["PG_MAJOR=16","TZ=UTC"]` {
		t.Errorf("env = %s, want everything kept", env)
	}
}
