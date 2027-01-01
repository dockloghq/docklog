package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

// Docker walks through every image, volume and container to measure its disk
// usage, which takes minutes on some servers.
const (
	dockerDFLimit    = 5 * time.Minute
	dockerDFKeep     = 30 * time.Second
	dockerDFKeepFail = 10 * time.Second
)

// dockerDFWait is how long a request waits before it answers "still measuring".
// It stays well below the time limits of reverse proxies.
var dockerDFWait = 8 * time.Second

type dockerDFRun struct {
	done     chan struct{}
	finished time.Time
	payload  map[string]interface{}
	err      error
}

func (r *dockerDFRun) running() bool {
	select {
	case <-r.done:
		return false
	default:
		return true
	}
}

func (r *dockerDFRun) fresh() bool {
	if r.err != nil {
		return time.Since(r.finished) < dockerDFKeepFail
	}
	return time.Since(r.finished) < dockerDFKeep
}

// dockerDiskUsage measures at most once at a time, and apart from the requests:
// a page that is closed or gives up does not throw the work away.
type dockerDiskUsage struct {
	mu  sync.Mutex
	run *dockerDFRun
}

// forget makes the next request measure again, also when a measurement that
// started before the change is still running.
func (d *dockerDiskUsage) forget() {
	d.mu.Lock()
	d.run = nil
	d.mu.Unlock()
}

func (d *dockerDiskUsage) get(cli *client.Client, refresh bool) *dockerDFRun {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.run != nil && (d.run.running() || (!refresh && d.run.fresh())) {
		return d.run
	}
	run := &dockerDFRun{done: make(chan struct{})}
	d.run = run
	go func() {
		defer close(run.done)
		ctx, cancel := context.WithTimeout(context.Background(), dockerDFLimit)
		defer cancel()
		run.payload, run.err = measureDockerDF(ctx, cli)
		if run.err != nil {
			log.Printf("Docker disk usage: %v", run.err)
		}
		run.finished = time.Now()
	}()
	return run
}

func (d *dockerDiskUsage) handle(c echo.Context, cli *client.Client) error {
	refresh := c.QueryParam("refresh") == "1" || c.QueryParam("refresh") == "true"
	run := d.get(cli, refresh)

	timer := time.NewTimer(dockerDFWait)
	defer timer.Stop()
	select {
	case <-run.done:
	case <-c.Request().Context().Done():
		return nil
	case <-timer.C:
		return c.JSON(http.StatusAccepted, map[string]bool{"measuring": true})
	}

	if run.err != nil {
		message := "Failed to query Docker disk usage: " + run.err.Error()
		if errors.Is(run.err, context.DeadlineExceeded) {
			message = "Docker did not finish measuring its disk usage within 5 minutes."
		}
		// Not 502 or 504: Cloudflare and some proxies replace the text of those.
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": message})
	}
	return c.JSON(http.StatusOK, run.payload)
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
