package services

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"docklog/containers"
	"docklog/dockerutil"
	"docklog/models"

	"github.com/moby/moby/client"
)

// logResumeWindow limits how far back a returning container's log is read.
const logResumeWindow = 10 * time.Minute

type logTailState struct {
	cancel context.CancelFunc
}

// StartLogAlertMonitor tails container logs for enabled log alert rules.
func StartLogAlertMonitor(cli *client.Client, engine *AlertEngine) {
	if cli == nil || engine == nil {
		return
	}
	go runLogAlertMonitor(cli, engine)
}

func runLogAlertMonitor(cli *client.Client, engine *AlertEngine) {
	active := map[string]*logTailState{}
	var mu sync.Mutex
	tracker := newOccurrenceTracker()
	// Where to resume a container's log after its stream ended.
	endedAt := map[string]time.Time{}
	lastRefresh := time.Now()

	refresh := func() {
		started := time.Now()
		defer func() { lastRefresh = started }()

		rules := engine.rulesBySource(models.AlertSourceLogs)
		if len(rules) == 0 {
			mu.Lock()
			for id, state := range active {
				state.cancel()
				delete(active, id)
			}
			mu.Unlock()
			return
		}

		ctx := context.Background()
		res, err := containers.Running(ctx, cli)
		if err != nil {
			return
		}

		needed := map[string]struct{}{}
		for _, summary := range res {
			id := containerSummaryID(summary)
			name := containerSummaryName(summary)
			image, _ := summary["Image"].(string)
			if id == "" || name == "" || containers.IsExcludedContainer(name, image) {
				continue
			}
			labels := containerSummaryLabels(summary)
			for _, rule := range rules {
				scope, _ := parseAlertScope(rule.ScopeJSON)
				if containerMatchesScope(name, image, labels, scope) {
					needed[id] = struct{}{}
					break
				}
			}
		}

		mu.Lock()
		for id, state := range active {
			if _, ok := needed[id]; !ok {
				state.cancel()
				delete(active, id)
			}
		}
		for id := range needed {
			if _, ok := active[id]; ok {
				continue
			}
			since, resumed := endedAt[id]
			if !resumed {
				since = lastRefresh
			}
			delete(endedAt, id)

			tailCtx, cancel := context.WithCancel(context.Background())
			state := &logTailState{cancel: cancel}
			active[id] = state
			go func() {
				tailLogsForAlerts(tailCtx, cli, engine, tracker, id, since)
				// Docker ends the stream when the container stops. Free the slot so
				// the next refresh follows the container again if it is back.
				cancel()
				mu.Lock()
				defer mu.Unlock()
				if active[id] == state {
					delete(active, id)
					endedAt[id] = time.Now()
				}
			}()
		}
		for id, at := range endedAt {
			if time.Since(at) > logResumeWindow {
				delete(endedAt, id)
			}
		}
		mu.Unlock()
	}

	refresh()
	ticker := time.NewTicker(45 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		refresh()
	}
}

func tailLogsForAlerts(ctx context.Context, cli *client.Client, engine *AlertEngine, tracker *occurrenceTracker, containerID string, since time.Time) {
	inspect, err := cli.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		return
	}
	name := strings.TrimPrefix(inspect.Container.Name, "/")
	image := ""
	if inspect.Container.Config != nil {
		image = inspect.Container.Config.Image
	}
	labels := map[string]string{}
	if inspect.Container.Config != nil && inspect.Container.Config.Labels != nil {
		labels = inspect.Container.Config.Labels
	}

	reader, err := cli.ContainerLogs(ctx, containerID, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Since:      since.Format(time.RFC3339Nano),
		Timestamps: false,
	})
	if err != nil {
		return
	}
	defer reader.Close()

	isTty := inspect.Container.Config != nil && inspect.Container.Config.Tty
	rules := &logRuleReader{name: name, image: image, labels: labels}
	_ = dockerutil.StreamLogs(reader, isTty, func(payload []byte) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		processLogLine(engine, tracker, containerID, rules, string(payload))
		return nil
	})
}

// logRuleReader keeps the rules read for one container, so that they are not
// read again for every log line. An edited rule has another text, so it is read
// anew. It is for one goroutine.
type logRuleReader struct {
	name, image string
	labels      map[string]string
	known       map[[2]string]logRule
}

type logRule struct {
	config  models.LogAlertConfig
	applies bool // to this container
}

// maxKnownLogRules limits what edited rules leave behind.
const maxKnownLogRules = 200

func (r *logRuleReader) read(rule models.AlertRule) logRule {
	key := [2]string{rule.ScopeJSON, rule.ConfigJSON}
	if known, ok := r.known[key]; ok {
		return known
	}
	var read logRule
	scope, err := parseAlertScope(rule.ScopeJSON)
	if err == nil && containerMatchesScope(r.name, r.image, r.labels, scope) {
		if read.config, err = parseLogAlertConfig(rule.ConfigJSON); err == nil {
			read.applies = true
		}
	}
	if r.known == nil || len(r.known) >= maxKnownLogRules {
		r.known = map[[2]string]logRule{}
	}
	r.known[key] = read
	return read
}

func processLogLine(engine *AlertEngine, tracker *occurrenceTracker, containerID string, reader *logRuleReader, line string) {
	rules := engine.rulesBySource(models.AlertSourceLogs)
	now := time.Now()
	name := reader.name
	for _, rule := range rules {
		read := reader.read(rule)
		cfg := read.config
		if !read.applies || !logLineMatches(cfg, line) {
			continue
		}
		count := tracker.add(rule.RuleKey, name, time.Duration(cfg.WindowSeconds)*time.Second, now)
		if count < cfg.MatchCount {
			continue
		}
		tracker.reset(rule.RuleKey, name)
		engine.Emit(rule, models.AlertNotification{
			RuleID: rule.RuleKey, Severity: rule.Severity, Container: name,
			Source: models.AlertSourceLogs,
			Message: fmtLogAlertMessage(rule.Name, count, cfg.WindowSeconds),
			Metadata: map[string]interface{}{"matches": count, "sample": truncate(line, 200)},
			URL: "/containers/" + containerID + "/logs",
		})
	}
}

func fmtLogAlertMessage(ruleName string, count, windowSeconds int) string {
	return strings.TrimSpace(ruleName) + ": " + strconv.Itoa(count) + " matching log lines in " + strconv.Itoa(windowSeconds) + " seconds"
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max] + "..."
}

func containerSummaryID(summary map[string]interface{}) string {
	if id, ok := summary["ID"].(string); ok && id != "" {
		return id
	}
	if id, ok := summary["Id"].(string); ok {
		return id
	}
	return ""
}

func containerSummaryName(summary map[string]interface{}) string {
	names, _ := summary["Names"].([]interface{})
	if len(names) == 0 {
		return "unknown"
	}
	name, _ := names[0].(string)
	return strings.TrimPrefix(name, "/")
}

func containerSummaryLabels(summary map[string]interface{}) map[string]string {
	labels, _ := summary["Labels"].(map[string]interface{})
	if len(labels) == 0 {
		return nil
	}
	out := make(map[string]string, len(labels))
	for key, value := range labels {
		out[key], _ = value.(string)
	}
	return out
}

