package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

// Docker walks through every image, volume and container to measure its disk
// usage, which takes minutes on some servers.
const (
	dockerDFLimit = 5 * time.Minute
	// An older result is still shown, while a new one is measured.
	dockerDFKeep     = 10 * time.Minute
	dockerDFKeepFail = 10 * time.Second
)

// How long a request waits before it answers that Docker is still measuring.
// It stays well below the time limits of reverse proxies, and is short when
// there is an earlier result to show.
var (
	dockerDFWait       = 8 * time.Second
	dockerDFWaitCached = time.Second
)

type dockerDFResult struct {
	MeasuredAt time.Time              `json:"measured_at"`
	Usage      map[string]interface{} `json:"usage"`
}

type dockerDFRun struct {
	done   chan struct{}
	failed time.Time
	err    error
}

func (r *dockerDFRun) running() bool {
	select {
	case <-r.done:
		return false
	default:
		return true
	}
}

// dockerDiskUsage measures at most once at a time, and apart from the requests:
// a page that is closed or gives up does not throw the work away. It measures
// only when somebody looks, because it costs the server a lot. The last result
// is kept in a file, so that it is there at once after a restart.
type dockerDiskUsage struct {
	file string

	mu      sync.Mutex
	loaded  bool
	run     *dockerDFRun
	last    *dockerDFResult
	changed bool
}

// forget makes the next request measure again, also when a measurement that
// started before the change is still running. The last result stays visible.
func (d *dockerDiskUsage) forget() {
	d.mu.Lock()
	d.run = nil
	d.changed = true
	d.mu.Unlock()
}

// load reads the result of an earlier start. Without one, Docker is asked.
func (d *dockerDiskUsage) load() {
	if d.loaded {
		return
	}
	d.loaded = true
	data, err := os.ReadFile(d.file)
	if err != nil {
		return
	}
	var saved dockerDFResult
	if json.Unmarshal(data, &saved) == nil && saved.Usage != nil && !saved.MeasuredAt.After(time.Now()) {
		d.last = &saved
	}
}

func (d *dockerDiskUsage) save(result *dockerDFResult) {
	data, err := json.Marshal(result)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(d.file), 0o755)
	}
	if err == nil {
		err = os.WriteFile(d.file+".new", data, 0o600)
	}
	if err == nil {
		err = os.Rename(d.file+".new", d.file)
	}
	if err != nil {
		log.Printf("Docker disk usage: the result was not saved: %v", err)
	}
}

// get starts a measurement when one is needed. It returns the newest one, if
// there was any since the start, and the last result.
func (d *dockerDiskUsage) get(cli *client.Client, refresh bool) (*dockerDFRun, *dockerDFResult) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.load()
	if d.run != nil && d.run.running() {
		return d.run, d.last
	}
	if !refresh && !d.changed {
		failed := d.run != nil && d.run.err != nil
		if failed && time.Since(d.run.failed) < dockerDFKeepFail {
			return d.run, d.last
		}
		if !failed && d.last != nil && time.Since(d.last.MeasuredAt) < dockerDFKeep {
			return nil, d.last
		}
	}
	run := &dockerDFRun{done: make(chan struct{})}
	d.run, d.changed = run, false
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), dockerDFLimit)
		defer cancel()
		usage, err := measureDockerDF(ctx, cli)

		d.mu.Lock()
		defer d.mu.Unlock()
		defer close(run.done)
		if err != nil {
			log.Printf("Docker disk usage: %v", err)
			run.err, run.failed = err, time.Now()
			return
		}
		if d.run == run {
			d.last = &dockerDFResult{MeasuredAt: time.Now(), Usage: usage}
			d.save(d.last)
		}
	}()
	return run, d.last
}

func (d *dockerDiskUsage) handle(c echo.Context, cli *client.Client) error {
	refresh := c.QueryParam("refresh") == "1" || c.QueryParam("refresh") == "true"
	run, last := d.get(cli, refresh)

	measuring := false
	var failure string
	if run != nil {
		wait := dockerDFWait
		if last != nil {
			wait = dockerDFWaitCached
		}
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-run.done:
			if run.err != nil {
				failure = "Failed to query Docker disk usage: " + run.err.Error()
				if errors.Is(run.err, context.DeadlineExceeded) {
					failure = "Docker did not finish measuring its disk usage within 5 minutes."
				}
			}
			d.mu.Lock()
			last = d.last
			d.mu.Unlock()
		case <-c.Request().Context().Done():
			return nil
		case <-timer.C:
			measuring = true
		}
	}

	if last == nil {
		if failure != "" {
			// Not 502 or 504: Cloudflare and some proxies replace the text of those.
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": failure})
		}
		return c.JSON(http.StatusAccepted, map[string]bool{"measuring": true})
	}
	answer := maps.Clone(last.Usage)
	answer["measured_at"] = last.MeasuredAt
	answer["measuring"] = measuring
	if failure != "" {
		answer["error"] = failure
	}
	return c.JSON(http.StatusOK, answer)
}

func measureDockerDF(ctx context.Context, cli *client.Client) (map[string]interface{}, error) {
	du, err := cli.DiskUsage(ctx, client.DiskUsageOptions{
		Containers: true,
		Images:     true,
		Volumes:    true,
		BuildCache: true,
	})
	if err != nil {
		return nil, err
	}
	part := func(total, active, size, reclaimable int64) map[string]interface{} {
		return map[string]interface{}{"total": total, "active": active, "size": size, "reclaimable": reclaimable}
	}
	return map[string]interface{}{
		"total_size":  du.Images.TotalSize + du.Containers.TotalSize + du.Volumes.TotalSize + du.BuildCache.TotalSize,
		"reclaimable": du.Images.Reclaimable + du.Containers.Reclaimable + du.Volumes.Reclaimable + du.BuildCache.Reclaimable,
		"images":      part(du.Images.TotalCount, du.Images.ActiveCount, du.Images.TotalSize, du.Images.Reclaimable),
		"containers":  part(du.Containers.TotalCount, du.Containers.ActiveCount, du.Containers.TotalSize, du.Containers.Reclaimable),
		"volumes":     part(du.Volumes.TotalCount, du.Volumes.ActiveCount, du.Volumes.TotalSize, du.Volumes.Reclaimable),
		"build_cache": part(du.BuildCache.TotalCount, du.BuildCache.ActiveCount, du.BuildCache.TotalSize, du.BuildCache.Reclaimable),
	}, nil
}
