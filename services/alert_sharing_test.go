package services

import (
	"testing"
	"time"

	"docklog/db"
	"docklog/models"
	"docklog/repositories"
)

// One engine plays both sides here: it sends its rule to itself.
func TestRulesForAllHosts(t *testing.T) {
	if err := db.InitDB(":memory:"); err != nil {
		t.Fatal(err)
	}
	engine := NewAlertEngine(repositories.NewAlertRepository(), nil)
	yes, no := true, false
	rule := models.AlertRuleUpsert{
		RuleKey: "restarts", Name: "Restarts", Severity: "warning", Enabled: true, SourceType: models.AlertSourceEvents, ChannelIDs: []int64{1},
		Config: models.EventAlertConfig{Events: []string{"restart"}, MinOccurrences: 1, WindowSeconds: 60}, Scope: models.AlertScope{Type: "all"}, AllHosts: &yes,
	}
	saved, err := engine.UpsertRule(rule, 0)
	if err != nil {
		t.Fatal(err)
	}
	rules := engine.RulesForAllHosts()
	if len(rules) != 1 || rules[0].ConfigText == "" {
		t.Fatalf("rules to send: %+v", rules)
	}
	if _, err := engine.ApplyShared(models.SharedAlertSync{Rules: rules}); err != nil {
		t.Fatal(err)
	}
	active := engine.rulesBySource(models.AlertSourceEvents)
	if len(active) != 2 || active[1].RuleKey != "main:restarts" || active[1].ChannelIDsJSON != "[]" {
		t.Fatalf("active rules: %+v", active)
	}

	// It fires on the other host, which keeps it until it has been received.
	engine.tryFire(queuedAlert{rule: active[1], notification: models.AlertNotification{RuleID: "main:restarts", Container: "web", Severity: "warning", Message: "web restarted", URL: "/containers/web/logs"}})
	sent, err := engine.ApplyShared(models.SharedAlertSync{Rules: rules})
	if err != nil || len(sent) != 1 {
		t.Fatalf("alerts to fetch: %+v, %v", sent, err)
	}
	if err := engine.ReceiveShared("nas", sent); err != nil {
		t.Fatal(err)
	}
	after, _ := engine.SharedCursor("nas")
	if left, _ := engine.ApplyShared(models.SharedAlertSync{Rules: rules, After: after}); len(left) != 0 {
		t.Errorf("received alerts are sent again: %+v", left)
	}
	var found int
	for range 100 {
		_ = db.DB.QueryRow("SELECT COUNT(*) FROM alert_history WHERE host = 'nas' AND rule_key = 'restarts' AND container = 'web' AND status = 'fired'").Scan(&found)
		if found > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if found != 1 {
		t.Errorf("the history has it %d times", found)
	}

	// Leaving the field out keeps it, as older clients do.
	rule.AllHosts = nil
	if kept, err := engine.UpsertRule(rule, saved.ID); err != nil || !kept.AllHosts {
		t.Errorf("the setting was lost: %+v, %v", kept, err)
	}
	rule.AllHosts = &no
	if _, err := engine.UpsertRule(rule, saved.ID); err != nil || len(engine.RulesForAllHosts()) != 0 {
		t.Errorf("still shared: %v", err)
	}
	if _, err := engine.ApplyShared(models.SharedAlertSync{}); err != nil || len(engine.SharedRules()) != 0 {
		t.Errorf("rules remain: %v", engine.SharedRules())
	}
}
