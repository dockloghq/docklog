package services

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"docklog/audit"
	"docklog/config"
	"docklog/containers"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"
)

const (
	containerStopDelay   = 2 * time.Second
	containerEmitDedup   = 5 * time.Second
	dockerEventUsername  = "docker"

	// Docker waits at most one minute before it restarts a crashed container.
	autoRestartWindow = 70 * time.Second
	// recoveryUptime is how long a container must stay up to count as recovered.
	recoveryUptime = 2 * time.Minute
)

type ContainerEventLogger func(userID int, username, action, resource, status, message string)

// StartContainerEventMonitor watches Docker lifecycle events and logs host CLI actions.
func StartContainerEventMonitor(cli *client.Client, onEvent ContainerEventLogger, alerts *AlertEngine) {
	if cli == nil || onEvent == nil {
		return
	}
	go runContainerEventMonitor(cli, onEvent, alerts)
}

func runContainerEventMonitor(cli *client.Client, onEvent ContainerEventLogger, alerts *AlertEngine) {
	tracker := newContainerEventTracker(onEvent, alerts)

	for {
		ctx := context.Background()
		eventFilters := client.Filters{}.Add("type", "container")

		result := cli.Events(ctx, client.EventsListOptions{Filters: eventFilters})
		streamOpen := true
		containers.Watching(true)

		for streamOpen {
			select {
			case msg, ok := <-result.Messages:
				if !ok {
					streamOpen = false
					break
				}
				containers.Note(msg)
				tracker.handle(msg)
			case err := <-result.Err:
				if err != nil {
					config.Debugf("Container events stream ended: %v", err)
				}
				streamOpen = false
			}
		}

		containers.Watching(false)
		time.Sleep(2 * time.Second)
	}
}

type containerEventTracker struct {
	onEvent ContainerEventLogger
	alerts  *AlertEngine
	mu          sync.Mutex
	pending     map[string]*pendingContainerStop
	recentEmits map[string]time.Time

	// exitedAt holds containers that exited without being asked to stop.
	exitedAt         map[string]time.Time
	reportedRestarts map[string]bool
	recoveryTimers   map[string]*time.Timer
}

type pendingContainerStop struct {
	name  string
	image string
	timer *time.Timer
}

func newContainerEventTracker(onEvent ContainerEventLogger, alerts *AlertEngine) *containerEventTracker {
	return &containerEventTracker{
		onEvent:     onEvent,
		alerts:      alerts,
		pending:     make(map[string]*pendingContainerStop),
		recentEmits: make(map[string]time.Time),

		exitedAt:         make(map[string]time.Time),
		reportedRestarts: make(map[string]bool),
		recoveryTimers:   make(map[string]*time.Timer),
	}
}

func (t *containerEventTracker) handle(msg events.Message) {
	if msg.Type != "" && msg.Type != events.ContainerEventType {
		return
	}

	action := strings.ToLower(string(msg.Action))
	containerID := strings.TrimSpace(msg.Actor.ID)
	name := containerNameFromEvent(msg)
	image := strings.TrimSpace(msg.Actor.Attributes["image"])

	if containerID == "" || name == "" {
		return
	}
	if containers.IsExcludedContainer(name, image) {
		return
	}

	switch action {
	case "start":
		t.handleStart(containerID, name, image, msg.Actor.Attributes)
	case "stop", "kill":
		t.scheduleStop(containerID, name, image, msg.Actor.Attributes)
	case "restart":
		t.clearPending(containerID)
		t.emit(containerID, "restart", name, "Restarted via Docker host")
		// Docker sends "restart" after the "start" that handleStart already reported.
		if !t.takeReportedRestart(containerID) {
			t.notifyAlerts(containerID, name, image, msg.Actor.Attributes, "restart", 0)
		}
	case "die":
		exitCode := eventExitCode(msg)
		t.recordExit(containerID)
		t.notifyAlerts(containerID, name, image, msg.Actor.Attributes, "die", exitCode)
	case "oom":
		t.notifyAlerts(containerID, name, image, msg.Actor.Attributes, "oom", 137)
	case "destroy", "remove":
		t.clearPending(containerID)
		t.forget(containerID)
		t.emit(containerID, "remove", name, "Removed via Docker host")
	}
}

func eventExitCode(msg events.Message) int {
	raw := strings.TrimSpace(msg.Actor.Attributes["exitCode"])
	if raw == "" {
		return 1
	}
	code, err := strconv.Atoi(raw)
	if err != nil {
		return 1
	}
	return code
}

func (t *containerEventTracker) notifyAlerts(containerID, name, image string, attrs map[string]string, action string, exitCode int) {
	if t.alerts == nil {
		return
	}
	t.alerts.ProcessDockerEvent(containerID, name, image, eventLabels(attrs), action, exitCode)
}

// eventLabels returns the container labels. Docker mixes them with its own
// attributes in one map.
func eventLabels(attrs map[string]string) map[string]string {
	labels := make(map[string]string, len(attrs))
	for key, value := range attrs {
		switch key {
		case "name", "image", "exitCode", "signal", "execDuration":
		default:
			labels[key] = value
		}
	}
	return labels
}

func (t *containerEventTracker) handleStart(containerID, name, image string, attrs map[string]string) {
	t.mu.Lock()
	pending := t.pending[containerID]
	if pending != nil {
		delete(t.pending, containerID)
		if pending.timer != nil {
			pending.timer.Stop()
		}
	}
	exitedAt, exited := t.exitedAt[containerID]
	exited = exited && time.Since(exitedAt) <= autoRestartWindow
	delete(t.exitedAt, containerID)
	if pending != nil || exited {
		t.reportedRestarts[containerID] = true
	} else {
		delete(t.reportedRestarts, containerID)
	}
	t.mu.Unlock()

	switch {
	case pending != nil:
		t.emit(containerID, "restart", name, "Restarted via Docker host")
		t.notifyAlerts(containerID, name, image, attrs, "restart", 0)
	case exited:
		// The restart policy sends no "restart" event, only "die" and "start".
		t.emit(containerID, "restart", name, "Restarted after it exited")
		t.notifyAlerts(containerID, name, image, attrs, "restart", 0)
	default:
		t.emit(containerID, "start", name, "Started via Docker host")
		t.notifyAlerts(containerID, name, image, attrs, "start", 0)
	}
	t.scheduleRecovery(containerID, name)
}

// recordExit notes an exit that nobody asked for. A requested stop sends "kill"
// first, which leaves a pending stop.
func (t *containerEventTracker) recordExit(containerID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cancelRecovery(containerID)
	if t.pending[containerID] == nil {
		t.exitedAt[containerID] = time.Now()
	}
}

func (t *containerEventTracker) takeReportedRestart(containerID string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	reported := t.reportedRestarts[containerID]
	delete(t.reportedRestarts, containerID)
	return reported
}

// scheduleRecovery closes crash alerts once the container has stayed up for a
// while; a crash loop also starts the container again and again.
func (t *containerEventTracker) scheduleRecovery(containerID, name string) {
	if t.alerts == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cancelRecovery(containerID)
	t.recoveryTimers[containerID] = time.AfterFunc(recoveryUptime, func() {
		t.alerts.EmitRecovery(containerID, name, "running")
	})
}

// cancelRecovery must be called with t.mu held.
func (t *containerEventTracker) cancelRecovery(containerID string) {
	if timer := t.recoveryTimers[containerID]; timer != nil {
		timer.Stop()
		delete(t.recoveryTimers, containerID)
	}
}

func (t *containerEventTracker) forget(containerID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cancelRecovery(containerID)
	delete(t.exitedAt, containerID)
	delete(t.reportedRestarts, containerID)
}

func (t *containerEventTracker) scheduleStop(containerID, name, image string, attrs map[string]string) {
	t.mu.Lock()
	if existing := t.pending[containerID]; existing != nil && existing.timer != nil {
		existing.timer.Stop()
	}

	entry := &pendingContainerStop{name: name, image: image}
	entry.timer = time.AfterFunc(containerStopDelay, func() {
		t.mu.Lock()
		current := t.pending[containerID]
		if current != entry {
			t.mu.Unlock()
			return
		}
		delete(t.pending, containerID)
		t.mu.Unlock()
		t.emit(containerID, "stop", name, "Stopped via Docker host")
		t.notifyAlerts(containerID, name, image, attrs, "stop", 0)
	})
	t.pending[containerID] = entry
	t.mu.Unlock()
}

func (t *containerEventTracker) clearPending(containerID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if pending := t.pending[containerID]; pending != nil && pending.timer != nil {
		pending.timer.Stop()
	}
	delete(t.pending, containerID)
}

func (t *containerEventTracker) emit(containerID, action, name, message string) {
	if audit.ShouldSuppressContainerEvent(containerID, action) {
		return
	}

	key := shortContainerID(containerID) + ":" + action
	now := time.Now()

	t.mu.Lock()
	if until, ok := t.recentEmits[key]; ok && now.Before(until) {
		t.mu.Unlock()
		return
	}
	t.recentEmits[key] = now.Add(containerEmitDedup)
	t.mu.Unlock()

	t.onEvent(0, dockerEventUsername, action, name, "Success", message)
}

func shortContainerID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func containerNameFromEvent(msg events.Message) string {
	name := strings.TrimSpace(msg.Actor.Attributes["name"])
	return strings.TrimPrefix(name, "/")
}
