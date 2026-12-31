package services

import (
	"encoding/json"
	"testing"
	"time"

	"docklog/models"

	"github.com/moby/moby/api/types/events"
)

func testAlertEngine(t *testing.T, source string, config interface{}, scope string) *AlertEngine {
	t.Helper()
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	return &AlertEngine{
		suppressor:            newAlertSuppressor(),
		queue:                 make(chan queuedAlert, 20),
		sharedEventTracker:    newOccurrenceTracker(),
		sharedK8sEventTracker: newOccurrenceTracker(),
		recoveryState:         make(map[string]pendingRecovery),
		rules: []models.AlertRule{{
			RuleKey: "rule", Name: "Rule", Enabled: true, RecoveryEnabled: true,
			SourceType: source, ConfigJSON: string(raw), ScopeJSON: scope,
		}},
	}
}

func eventConfig(names ...string) models.EventAlertConfig {
	return models.EventAlertConfig{Events: names, MinOccurrences: 1, WindowSeconds: 300}
}

func queued(e *AlertEngine) []models.AlertNotification {
	var out []models.AlertNotification
	for {
		select {
		case item := <-e.queue:
			out = append(out, item.notification)
		default:
			return out
		}
	}
}

func dockerEvent(action events.Action, attrs map[string]string) events.Message {
	all := map[string]string{"name": "api", "image": "nginx:latest"}
	for k, v := range attrs {
		all[k] = v
	}
	return events.Message{Type: events.ContainerEventType, Action: action, Actor: events.Actor{ID: "abc123def456", Attributes: all}}
}

func newTestTracker(e *AlertEngine) *containerEventTracker {
	return newContainerEventTracker(func(int, string, string, string, string, string) {}, e)
}

func TestRestartPolicyLoopFiresRestartAlert(t *testing.T) {
	cfg := eventConfig("restart")
	cfg.MinOccurrences = 3
	e := testAlertEngine(t, models.AlertSourceEvents, cfg, `{"type":"all"}`)
	tracker := newTestTracker(e)

	tracker.handle(dockerEvent(events.ActionStart, nil))
	for i := 0; i < 3; i++ {
		tracker.handle(dockerEvent(events.ActionDie, map[string]string{"exitCode": "1"}))
		tracker.handle(dockerEvent(events.ActionStart, nil))
	}
	if got := queued(e); len(got) != 1 {
		t.Fatalf("expected one restart loop alert, got %+v", got)
	}
}

func TestManualRestartCountsOnce(t *testing.T) {
	e := testAlertEngine(t, models.AlertSourceEvents, eventConfig("restart"), `{"type":"all"}`)
	tracker := newTestTracker(e)
	for _, action := range []events.Action{events.ActionKill, events.ActionDie, events.ActionStop, events.ActionStart, events.ActionRestart} {
		tracker.handle(dockerEvent(action, map[string]string{"exitCode": "0"}))
	}
	if got := queued(e); len(got) != 1 {
		t.Fatalf("expected one restart alert, got %+v", got)
	}
}

func TestLabelScopedRuleSeesLabels(t *testing.T) {
	scope := `{"type":"labels","labels":{"team":"core"}}`
	e := testAlertEngine(t, models.AlertSourceEvents, eventConfig("exit_nonzero", "start"), scope)
	tracker := newTestTracker(e)
	tracker.handle(dockerEvent(events.ActionStart, map[string]string{"team": "core"}))
	tracker.handle(dockerEvent(events.ActionDie, map[string]string{"team": "core", "exitCode": "2"}))
	tracker.handle(dockerEvent(events.ActionDie, map[string]string{"team": "other", "exitCode": "2"}))
	if got := queued(e); len(got) != 2 {
		t.Fatalf("expected start and exit alerts for the labelled container, got %+v", got)
	}
}

func TestRecoveryMatchesTheProblem(t *testing.T) {
	cases := []struct {
		event, recovered string
		want             bool
	}{
		{"unhealthy", "healthy", true},
		{"unhealthy", "running", false},
		{"oom", "running", true},
		{"oom", "healthy", true},
	}
	for _, tc := range cases {
		e := testAlertEngine(t, models.AlertSourceEvents, eventConfig("unhealthy", "oom"), `{"type":"all"}`)
		e.ProcessDockerEvent("id", "api", "nginx", nil, tc.event, 0)
		if got := queued(e); len(got) != 1 {
			t.Fatalf("%s: expected the alert itself, got %+v", tc.event, got)
		}
		e.EmitRecovery("id", "api", tc.recovered)
		e.EmitRecovery("id", "api", tc.recovered)
		got := queued(e)
		if tc.want != (len(got) == 1 && got[0].Recovery) || len(got) > 1 {
			t.Fatalf("%s then %s: got %+v", tc.event, tc.recovered, got)
		}
	}
}

func TestCaseInsensitiveRegexKeepsItsMeaning(t *testing.T) {
	cfg := modelsLogConfig(t, []LogPatternInput{{Pattern: `code=\D+$`, Regex: true}}, false)
	if !logLineMatches(cfg, "CODE=abc") || logLineMatches(cfg, "code=123") {
		t.Fatal(`\D must match non-digits only`)
	}
}

func TestInvalidRegexIsRejected(t *testing.T) {
	input := models.AlertRuleUpsert{
		RuleKey: "r", Name: "R", Severity: models.AlertSeverityInfo, SourceType: models.AlertSourceLogs,
		Config: modelsLogConfig(t, []LogPatternInput{{Pattern: "(", Regex: true}}, false),
	}
	if err := validateAlertRuleUpsert(input); err == nil {
		t.Fatal("expected an invalid regular expression to be refused")
	}
}

func TestMetricCooldownIgnoresTheReading(t *testing.T) {
	s := newAlertSuppressor()
	fire := func(message string) bool {
		alert := models.AlertNotification{Source: models.AlertSourceMetrics, Message: message}
		ok, _ := s.allow("cpu", "api", suppressionMessage(alert), 10, 0, 0, false)
		return ok
	}
	if !fire("CPU at 91.2%") || fire("CPU at 93.8%") {
		t.Fatal("a new reading must not bypass the cooldown")
	}
}

func TestK8sEventsUseTheMessage(t *testing.T) {
	cases := []struct{ rule, reason, message string }{
		{"crash_loop_backoff", "BackOff", "Back-off restarting failed container app in pod api"},
		{"image_pull_backoff", "BackOff", `Back-off pulling image "nope:1"`},
		{"image_pull_backoff", "Failed", `Failed to pull image "nope:1": not found`},
		{"backoff", "BackOff", "Back-off restarting failed container app in pod api"},
		{"oom_killed", "OOMKilled", "Container app ran out of memory"},
	}
	for _, tc := range cases {
		e := testAlertEngine(t, models.AlertSourceK8sEvents, eventConfig(tc.rule), `{"type":"all"}`)
		e.ProcessK8sEvent(models.K8sEvent{
			Namespace: "default", Name: "api", UID: "u", Type: "Warning", Reason: tc.reason, Message: tc.message,
			InvolvedKind: "Pod", InvolvedName: "api", Count: 1, LastTimestamp: time.Now().Unix(),
		})
		if got := queued(e); len(got) != 1 {
			t.Errorf("%s from %s %q: got %+v", tc.rule, tc.reason, tc.message, got)
		}
	}
}
