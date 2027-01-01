package services

import (
	"testing"
	"time"

	"docklog/models"
)

func TestHostAlerts(t *testing.T) {
	// Without delivery workers, so that the queue can be read.
	engine := &AlertEngine{queue: make(chan queuedAlert, 10), metricTracker: newMetricBreachTracker(), suppressor: newAlertSuppressor()}
	rules := []models.AlertRule{
		{RuleKey: "disk", Enabled: true, RecoveryEnabled: true, ConfigJSON: `{"metric":"disk","threshold":90,"duration_minutes":1}`},
		{RuleKey: "down", Enabled: true, RecoveryEnabled: true, ConfigJSON: `{"metric":"unreachable","duration_minutes":1}`, ScopeJSON: `{"type":"names","containers":["nas"]}`},
	}
	now := time.Now()
	check := func(after time.Duration, disk float64, problem string) (messages []string) {
		now = now.Add(after)
		engine.checkHosts(rules, []HostSample{{Name: "server", ListName: "local", Disk: disk}, {Name: "nas", ListName: "nas", Problem: problem}}, now)
		for len(engine.queue) > 0 {
			messages = append(messages, (<-engine.queue).notification.Message)
		}
		return messages
	}
	expect := func(got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("got %q, want %q", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("got %q, want %q", got[i], want[i])
			}
		}
	}
	expect(check(0, 95, "has not been reachable"))
	expect(check(time.Minute, 95, "has not been reachable"), "server: disk use is 95%, above 90% for 1 minute", "nas has not been reachable for 1 minute")
	expect(check(time.Minute, 50, ""), "server: disk use is back to 50%", "nas answers again")
	expect(check(time.Minute, 50, ""))
}
