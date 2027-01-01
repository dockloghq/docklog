package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

// slowDockerEnv has a Docker that answers a disk usage request only once
// release is called, like a server with many images and volumes.
func slowDockerEnv(t *testing.T, status int) (env *permissionEnv, asked *atomic.Int32, release func()) {
	t.Helper()
	asked = &atomic.Int32{}
	gate := make(chan struct{})
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/system/df") {
			asked.Add(1)
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
			w.WriteHeader(status)
			fmt.Fprint(w, `{"message":"disk is broken","LayersSize":42,"Images":[],"Containers":[],"Volumes":[],"BuildCache":[]}`)
			return
		}
		fmt.Fprint(w, `{}`)
	}))
	opened := false
	release = func() {
		if !opened {
			opened = true
			close(gate)
		}
	}
	t.Cleanup(func() { release(); docker.Close() })

	cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+strings.TrimPrefix(docker.URL, "http://")), client.WithVersion("1.44"))
	if err != nil {
		t.Fatal(err)
	}
	env = newPermissionEnv(t)
	env.server = New(Deps{Docker: cli})
	api := env.server.echo.Group("/api")
	env.server.setupAPIMiddleware(api)
	env.server.registerSystemRoutes(api)
	return env, asked, release
}

func shortDockerDFWait(t *testing.T) {
	old := dockerDFWait
	dockerDFWait = 20 * time.Millisecond
	t.Cleanup(func() { dockerDFWait = old })
}

const dfPath = "/api/system/docker-df"

func TestSlowDiskUsageIsFinishedInTheBackground(t *testing.T) {
	setActionFlags(t, true)
	shortDockerDFWait(t)
	env, asked, release := slowDockerEnv(t, http.StatusOK)
	admin := env.addUser("admin", true, true, true, "")

	for range 3 {
		rec := env.do(admin, http.MethodGet, dfPath, "", "")
		if rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), `"measuring":true`) {
			t.Fatalf("while measuring: got %d %s", rec.Code, rec.Body)
		}
	}
	release()
	dockerDFWait = 5 * time.Second
	rec := env.do(admin, http.MethodGet, dfPath, "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total_size"`) {
		t.Fatalf("after measuring: got %d %s", rec.Code, rec.Body)
	}
	if n := asked.Load(); n != 1 {
		t.Fatalf("Docker measured %d times, want 1", n)
	}
}

func TestFailedDiskUsageTellsTheReason(t *testing.T) {
	setActionFlags(t, true)
	shortDockerDFWait(t)
	env, asked, release := slowDockerEnv(t, http.StatusInternalServerError)
	admin := env.addUser("admin", true, true, true, "")

	if rec := env.do(admin, http.MethodGet, dfPath, "", ""); rec.Code != http.StatusAccepted {
		t.Fatalf("while measuring: got %d", rec.Code)
	}
	release()
	deadline := time.Now().Add(5 * time.Second)
	rec := env.do(admin, http.MethodGet, dfPath, "", "")
	for rec.Code == http.StatusAccepted && time.Now().Before(deadline) {
		rec = env.do(admin, http.MethodGet, dfPath, "", "")
	}
	// Not 502 or 504: Cloudflare and some proxies replace the text of those.
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "disk is broken") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	// A page that still asks gets the same answer, not a new measurement.
	env.do(admin, http.MethodGet, dfPath, "", "")
	if n := asked.Load(); n != 1 {
		t.Fatalf("Docker measured %d times, want 1", n)
	}
}
