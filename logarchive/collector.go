package logarchive

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"docklog/config"
	"docklog/containers"
	"docklog/dockerutil"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

const (
	// firstTail limits how much of an old log is copied when a container is
	// seen for the first time.
	firstTail    = "10000"
	syncInterval = 5 * time.Minute
)

// Collector follows the log of every running container.
type Collector struct {
	store *Store
	cli   *client.Client

	mu     sync.Mutex
	active map[string]bool
	warned map[string]bool // containers whose failure is already in the log
}

// Start follows all containers until ctx ends.
func Start(ctx context.Context, cli *client.Client, store *Store) {
	c := &Collector{store: store, cli: cli, active: map[string]bool{}, warned: map[string]bool{}}
	go c.watch(ctx)
	go func() {
		c.sync(ctx, true)
		ticker := time.NewTicker(syncInterval)
		defer ticker.Stop()
		for {
			store.Cleanup(time.Now())
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.sync(ctx, false)
			}
		}
	}()
}

// watch reacts to containers that start or disappear.
func (c *Collector) watch(ctx context.Context) {
	filters := client.Filters{}.Add("type", "container").Add("event", "start", "destroy")
	for ctx.Err() == nil {
		stream := c.cli.Events(ctx, client.EventsListOptions{Filters: filters})
	read:
		for {
			select {
			case event, ok := <-stream.Messages:
				if !ok {
					break read
				}
				if event.Action == "destroy" {
					c.removed(event.Actor.ID)
				} else {
					c.follow(ctx, event.Actor.ID)
				}
			case <-stream.Err:
				break read
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
			c.sync(ctx, true) // events may have been missed
		}
	}
}

// sync compares the archives with Docker. With stopped set it also reads what
// stopped containers logged while DockLog was not running.
func (c *Collector) sync(ctx context.Context, stopped bool) {
	result, err := c.cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return
	}
	exists := map[string]bool{}
	for _, item := range result.Items {
		exists[item.ID] = true
		if stopped || item.State == "running" {
			c.follow(ctx, item.ID)
		}
	}
	c.store.mu.Lock()
	archives := c.store.all()
	c.store.mu.Unlock()
	for _, meta := range archives {
		if !exists[meta.ID] {
			c.removed(meta.ID)
		}
	}
}

// removed closes the archive, unless its last lines are still being read.
// follow then does it.
func (c *Collector) removed(id string) {
	c.mu.Lock()
	busy := c.active[id]
	c.mu.Unlock()
	if !busy {
		c.store.MarkRemoved(id, time.Now())
	}
}

func (c *Collector) follow(ctx context.Context, id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active[id] {
		return
	}
	c.active[id] = true
	go func() {
		running := true
		for running && ctx.Err() == nil {
			if err := c.copyLog(ctx, id); err != nil && ctx.Err() == nil && !errdefs.IsNotFound(err) {
				c.warnOnce(id, err)
				break // the next sync tries again
			}
			// Docker ends the stream when the container stops. It may be back already.
			time.Sleep(time.Second)
			inspect, err := c.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
			running = err == nil && inspect.Container.State != nil && inspect.Container.State.Running
		}
		c.mu.Lock()
		delete(c.active, id)
		c.mu.Unlock()
		if _, err := c.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{}); errdefs.IsNotFound(err) {
			c.store.MarkRemoved(id, time.Now())
		}
	}()
}

func (c *Collector) warnOnce(id string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.warned[id] {
		c.warned[id] = true
		log.Printf("Saved logs: cannot save the log of container %.12s, will keep trying: %v", id, err)
	}
}

// copyLog saves new lines until the container stops.
func (c *Collector) copyLog(ctx context.Context, id string) error {
	inspect, err := c.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return err
	}
	details := inspect.Container.Config
	meta := Meta{ID: inspect.Container.ID, Name: strings.TrimPrefix(inspect.Container.Name, "/")}
	tty := false
	if details != nil {
		meta.Image = details.Image
		meta.Project = details.Labels["com.docker.compose.project"]
		meta.Service = details.Labels["com.docker.compose.service"]
		tty = details.Tty
	}
	if containers.IsExcludedContainer(meta.Name, meta.Image) {
		return nil
	}

	w, err := c.store.openWriter(meta)
	if err != nil {
		return err
	}
	defer w.close()

	options := client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true, Timestamps: true, Follow: true}
	if w.meta.Last.IsZero() {
		options.Tail = firstTail
	} else {
		options.Since = w.meta.Last.Format(time.RFC3339Nano)
	}
	stream, err := c.cli.ContainerLogs(ctx, id, options)
	if err != nil {
		return err
	}
	defer stream.Close()

	var writeErr error
	lines := &dockerutil.LineSplitter{Emit: func(line string) {
		if writeErr == nil {
			writeErr = w.add(line)
		}
	}}
	err = dockerutil.StreamLogs(stream, tty, func(payload []byte) error {
		_, _ = lines.Write(payload)
		return writeErr
	})
	lines.Flush()
	if writeErr != nil {
		return writeErr
	}
	if err != nil { // normal when Docker restarts; copying resumes later
		config.Debugf("Saved logs: stream of %s ended: %v", meta.Name, err)
	}
	return nil
}
