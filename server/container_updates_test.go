package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"docklog/db"
)

func TestUpdateOverviewShowsOnlyAllowedContainers(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	env.containers = `[{"Id":"web","Names":["/web"],"Image":"nginx","State":"running"},{"Id":"secret-db","Names":["/secret-db"],"Image":"nginx","State":"exited"}]`
	scoped := env.addUser("scoped", false, false, false, "web")

	if rec := env.do(scoped, "POST", "/api/containers/updates/check", "", ""); rec.Code != http.StatusAccepted {
		t.Fatalf("check: %d %s", rec.Code, rec.Body)
	}
	var answer updatesAnswer
	for range 100 {
		time.Sleep(20 * time.Millisecond)
		rec := env.do(scoped, "GET", "/api/containers/updates", "", "")
		if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		if !answer.Running && answer.CheckedAt != "" {
			break
		}
	}
	if len(answer.Containers) != 1 || answer.Containers[0].Name != "web" || answer.Containers[0].Image != "nginx" {
		t.Fatalf("got %+v", answer)
	}
}

func TestUpdatesAreReportedOnce(t *testing.T) {
	newPermissionEnv(t)
	row := func(name, digest string) containerUpdate {
		return containerUpdate{Name: name, ContainerUpdateStatus: ContainerUpdateStatus{Image: "nginx:1", UpdateAvailable: digest != "", RemoteDigest: digest}}
	}
	found := map[string][]containerUpdate{"": {row("web", "a"), row("db", "")}, "nas": {row("web", "a")}}
	if got := newUpdatesMessage(db.DB, found); !strings.Contains(got, "for 2 containers: nas: web (nginx:1), web (nginx:1)") {
		t.Errorf("first message: %q", got)
	}
	if got := newUpdatesMessage(db.DB, found); got != "" {
		t.Errorf("reported again: %q", got)
	}
	found[""][0] = row("web", "b")
	if got := newUpdatesMessage(db.DB, found); got != "A newer image is available for 1 container: web (nginx:1)" {
		t.Errorf("after another release: %q", got)
	}
}
