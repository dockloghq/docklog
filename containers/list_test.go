package containers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

func TestListIsSharedUntilDockerReportsAChange(t *testing.T) {
	var lists, inspects atomic.Int32
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/containers/json") {
			n := lists.Add(1)
			fmt.Fprintf(w, `[{"Id":"a","Names":["/web%d"],"State":"running"},{"Id":"b","Names":["/old"],"State":"exited"},{"Id":"c","Names":["/held"],"State":"paused"}]`, n)
			return
		}
		fmt.Fprintf(w, `{"Id":"a","HostConfig":{"Memory":%d}}`, 100*inspects.Add(1))
	}))
	t.Cleanup(docker.Close)
	cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+strings.TrimPrefix(docker.URL, "http://")), client.WithVersion("1.44"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Watching(false) })
	ctx := context.Background()
	event := func(action, id string) {
		Note(events.Message{Action: events.Action(action), Actor: events.Actor{ID: id}})
	}
	check := func(when, wantName string, wantMemory int64) {
		t.Helper()
		all, err := All(ctx, cli)
		if err != nil || len(all) != 3 {
			t.Fatalf("%s: got %v, %v", when, all, err)
		}
		if name := all[0]["Names"].([]interface{})[0]; name != wantName {
			t.Errorf("%s: got %v, want %s", when, name, wantName)
		}
		if running, _ := Running(ctx, cli); len(running) != 2 {
			t.Errorf("%s: got %d running", when, len(running))
		}
		if specs := GetOrInspectSpecs(ctx, cli, "a"); specs.MemLimit != wantMemory {
			t.Errorf("%s: got memory limit %d, want %d", when, specs.MemLimit, wantMemory)
		}
	}

	// Without events every caller asks Docker.
	if _, err := All(ctx, cli); err != nil {
		t.Fatal(err)
	}
	if _, err := All(ctx, cli); err != nil || lists.Load() != 2 {
		t.Fatalf("without events: asked %d times, %v", lists.Load(), err)
	}

	Watching(true)
	check("first", "/web3", 100)
	check("again", "/web3", 100)
	event("exec_start: curl", "a")
	check("after a health check command", "/web3", 100)
	event("health_status: unhealthy", "a")
	check("after a health change", "/web4", 100)
	event("rename", "a")
	check("after a rename", "/web5", 200)
	event("die", "b")
	check("after another container stopped", "/web6", 200)
	Changed()
	check("after an action", "/web7", 200)
	Watching(true)
	check("after the events came back", "/web8", 300)
}
