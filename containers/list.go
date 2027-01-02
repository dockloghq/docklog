package containers

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	"docklog/dockerutil"
	"docklog/shared"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

// Docker's events say when the list changes. It is still fetched again after a
// while, because it holds texts such as "Up 5 seconds".
var (
	lists    = shared.New[*client.Client, []map[string]interface{}](10 * time.Second)
	watching atomic.Bool
	changes  atomic.Uint64
)

// All returns Docker's list of all containers, shared with everyone who asks
// for it. Do not change it. Check permissions for an action on a fresh inspect,
// not on this list.
func All(ctx context.Context, cli *client.Client) ([]map[string]interface{}, error) {
	fetch := func(ctx context.Context) ([]map[string]interface{}, error) {
		res, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})
		if err != nil {
			return nil, err
		}
		return dockerutil.ExtractContainers(res), nil
	}
	if !watching.Load() {
		return fetch(ctx)
	}
	return lists.Get(ctx, cli, fetch)
}

// Running is All without the containers that `docker ps` leaves out.
func Running(ctx context.Context, cli *client.Client) ([]map[string]interface{}, error) {
	all, err := All(ctx, cli)
	if err != nil {
		return nil, err
	}
	running := make([]map[string]interface{}, 0, len(all))
	for _, ctr := range all {
		switch state, _ := ctr["State"].(string); state {
		case "running", "paused", "restarting":
			running = append(running, ctr)
		}
	}
	return running, nil
}

// Watching says whether Docker's events arrive. Without them nothing is kept
// for long.
func Watching(on bool) {
	watching.Store(on)
	forgetAllSpecs()
	lists.Forget()
}

// Note drops what an event made out of date.
func Note(msg events.Message) {
	// Health checks run commands all the time, which changes nothing here.
	if strings.HasPrefix(string(msg.Action), "exec_") || msg.Action == events.ActionTop {
		return
	}
	if !strings.HasPrefix(string(msg.Action), string(events.ActionHealthStatus)) {
		InvalidateSpecsCache(msg.Actor.ID)
	}
	lists.Forget()
}

// Changed drops the list after an action, without waiting for Docker's event.
func Changed() {
	lists.Forget()
}
