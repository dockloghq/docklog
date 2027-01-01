package server

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"docklog/containers"
	"docklog/db"
	"docklog/hosts"
	"docklog/models"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

const (
	updateSweepDelay   = 3 * time.Minute // lets a new DockLog and its containers settle
	updateSweepTimeout = 10 * time.Minute
	updateSweepPause   = time.Minute // between two checks that users ask for
	updateSweepWorkers = 4
)

// containerUpdate is one row of the overview.
type containerUpdate struct {
	ContainerUpdateStatus
	Name    string `json:"name"`
	State   string `json:"state"`
	Project string `json:"project,omitempty"`
}

type updatesAnswer struct {
	Running    bool              `json:"running"`
	CheckedAt  string            `json:"checked_at,omitempty"`
	Containers []containerUpdate `json:"containers"`
}

// updateOverview remembers the last check of all containers.
type updateOverview struct {
	cli   *client.Client
	cache *containerUpdateCache

	mu       sync.Mutex
	running  bool
	finished time.Time
	rows     []containerUpdate
}

// start checks all containers in the background, unless that is happening
// already or has just been done.
func (o *updateOverview) start() {
	o.mu.Lock()
	wait := o.running || time.Since(o.finished) < updateSweepPause
	o.mu.Unlock()
	if !wait {
		go o.sweep(context.Background())
	}
}

// sweep asks the registries once for every image in use.
func (o *updateOverview) sweep(ctx context.Context) {
	o.mu.Lock()
	if o.running {
		o.mu.Unlock()
		return
	}
	o.running = true
	o.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, updateSweepTimeout)
	defer cancel()
	rows, err := o.check(ctx)

	o.mu.Lock()
	defer o.mu.Unlock()
	o.running, o.finished = false, time.Now()
	if err != nil {
		log.Printf("Could not check the containers for newer images: %v", err)
		return
	}
	o.rows = rows
}

func (o *updateOverview) check(ctx context.Context) ([]containerUpdate, error) {
	list, err := o.cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}
	type image struct{ ref, id string }
	rows := []containerUpdate{}
	byImage := map[image][]int{}
	for _, item := range list.Items {
		if len(item.Names) == 0 {
			continue
		}
		name := strings.TrimPrefix(item.Names[0], "/")
		if containers.IsExcludedContainer(name, item.Image) {
			continue
		}
		// The list names an image by its id once the tag has moved on.
		found, err := o.cli.ContainerInspect(ctx, item.ID, client.ContainerInspectOptions{})
		if err != nil || found.Container.Config == nil {
			continue
		}
		img := image{found.Container.Config.Image, found.Container.Image}
		byImage[img] = append(byImage[img], len(rows))
		rows = append(rows, containerUpdate{
			ContainerUpdateStatus: ContainerUpdateStatus{ContainerID: item.ID},
			Name:                  name, State: string(item.State), Project: item.Labels["com.docker.compose.project"],
		})
	}

	todo := make(chan image)
	var workers sync.WaitGroup
	for range updateSweepWorkers {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for img := range todo {
				members := byImage[img]
				result := o.cache.check(ctx, o.cli, rows[members[0]].ContainerID, img.ref, img.id, true)
				for _, i := range members {
					result.ContainerID = rows[i].ContainerID
					rows[i].ContainerUpdateStatus = result
					if result.Status != "error" {
						o.cache.set(result.ContainerID, result)
					}
				}
			}
		}()
	}
	for img := range byImage {
		todo <- img
	}
	close(todo)
	workers.Wait()
	slices.SortFunc(rows, func(a, b containerUpdate) int { return strings.Compare(a.Name, b.Name) })
	return rows, nil
}

// snapshot returns the last results, without containers that are gone. What was
// checked one by one since then comes from the cache.
func (o *updateOverview) snapshot(ctx context.Context, allowed func(name string) bool) (updatesAnswer, error) {
	o.mu.Lock()
	answer := updatesAnswer{Running: o.running, Containers: []containerUpdate{}}
	rows := o.rows
	if !o.finished.IsZero() {
		answer.CheckedAt = o.finished.UTC().Format(time.RFC3339)
	}
	o.mu.Unlock()

	list, err := o.cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return answer, err
	}
	states := map[string]string{}
	for _, item := range list.Items {
		states[item.ID] = string(item.State)
	}
	for _, row := range rows {
		state, exists := states[row.ContainerID]
		if !exists || !allowed(row.Name) {
			continue
		}
		row.State = state
		if newer, ok := o.cache.get(row.ContainerID, row.Image, row.LocalImageID); ok {
			row.ContainerUpdateStatus = newer
		}
		answer.Containers = append(answer.Containers, row)
	}
	return answer, nil
}

func (s *Server) registerUpdateRoutes(r *echo.Group, overview *updateOverview) {
	show := func(c echo.Context, status int) error {
		answer, err := overview.snapshot(c.Request().Context(), func(name string) bool { return scopeOf(requestClaims(c)).allows(name) })
		if err != nil {
			return jsonError(http.StatusServiceUnavailable, dockerNoAnswer)
		}
		return c.JSON(status, answer)
	}
	r.GET("/containers/updates", func(c echo.Context) error { return show(c, http.StatusOK) })
	r.POST("/containers/updates/check", func(c echo.Context) error {
		overview.start()
		return show(c, http.StatusAccepted)
	})
}

// updateCheckInterval reads UPDATE_CHECK_INTERVAL; 0 means never.
func updateCheckInterval() time.Duration {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("UPDATE_CHECK_INTERVAL")))
	switch value {
	case "":
		return 24 * time.Hour
	case "off", "false", "0":
		return 0
	}
	interval, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("UPDATE_CHECK_INTERVAL %q is not a time such as 12h; using 24h", value)
		return 24 * time.Hour
	}
	return max(interval, time.Hour)
}

// watchUpdates checks all containers regularly and tells the notification
// channels about updates they have not been told about.
func (s *Server) watchUpdates(overview *updateOverview, others *hosts.List) {
	interval := updateCheckInterval()
	if interval == 0 {
		return
	}
	go func() {
		for wait := updateSweepDelay; ; wait = interval {
			time.Sleep(wait)
			ctx := context.Background()
			overview.sweep(ctx)
			if s.deps.Notifications == nil {
				continue
			}
			found := map[string][]containerUpdate{}
			if answer, err := overview.snapshot(ctx, func(string) bool { return true }); err == nil {
				found[""] = answer.Containers
			}
			for _, host := range others.All() {
				if answer, ok := updatesOfHost(ctx, host); ok {
					found[host.Name] = answer.Containers
				}
			}
			if message := newUpdatesMessage(db.DB, found); message != "" {
				s.deps.Notifications.DispatchAuditEvent(models.AuditNotificationEvent{
					Username: "docklog", Action: "image_updates", Resource: "containers", Status: "Info", Message: message,
				})
			}
		}
	}()
}

// systemUser asks other hosts on behalf of DockLog itself. They refuse a user
// without an ID, and the ID must not be that of a person.
var systemUser = &models.UserClaims{ID: math.MaxInt32, Username: "docklog", IsAdmin: true, CanViewSystem: true}

func updatesOfHost(ctx context.Context, host hosts.Host) (updatesAnswer, bool) {
	ctx, cancel := context.WithTimeout(ctx, hostTestTimeout)
	defer cancel()
	var answer updatesAnswer
	token, err := host.Token(systemUser)
	if err != nil {
		return answer, false
	}
	response, err := askHost(ctx, host, "containers/updates", token, &answer)
	return answer, err == nil && response.StatusCode == http.StatusOK
}

// newUpdatesMessage lists the containers whose newer image has not been
// reported yet, and remembers them. Hosts are keyed by name, this one by "".
func newUpdatesMessage(database *sql.DB, found map[string][]containerUpdate) string {
	names := []string{}
	for host, rows := range found {
		for _, row := range rows {
			if !row.UpdateAvailable {
				continue
			}
			result, err := database.Exec(`INSERT INTO image_update_notices (host, container, digest) VALUES (?, ?, ?)
				ON CONFLICT (host, container) DO UPDATE SET digest = excluded.digest WHERE digest <> excluded.digest`,
				host, row.Name, row.RemoteDigest)
			if err != nil {
				log.Printf("Could not remember an update notice: %v", err)
				continue
			}
			if changed, _ := result.RowsAffected(); changed == 0 {
				continue
			}
			name := row.Name + " (" + row.Image + ")"
			if host != "" {
				name = host + ": " + name
			}
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	count := len(names)
	const shown = 20
	if count > shown {
		names = append(names[:shown], fmt.Sprintf("and %d more", count-shown))
	}
	title := "A newer image is available for 1 container"
	if count > 1 {
		title = fmt.Sprintf("Newer images are available for %d containers", count)
	}
	return title + ": " + strings.Join(names, ", ")
}
