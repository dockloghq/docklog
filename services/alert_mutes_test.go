package services

import (
	"testing"
	"time"

	"docklog/db"
	"docklog/models"
	"docklog/repositories"
)

func TestMutes(t *testing.T) {
	if err := db.InitDB(":memory:"); err != nil {
		t.Fatal(err)
	}
	engine := NewAlertEngine(repositories.NewAlertRepository(), nil)
	now := time.Now().Unix()

	for _, mute := range []models.AlertMute{{Target: " "}, {Target: "api", EndsAt: now - 1}, {Target: "api", StartsAt: now + 60, EndsAt: now + 30}} {
		if _, err := engine.AddMute(mute); err == nil {
			t.Errorf("mute %+v was accepted", mute)
		}
	}
	shop, err := engine.AddMute(models.AlertMute{Target: "shop-*", EndsAt: now + 3600})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.AddMute(models.AlertMute{Target: "later", StartsAt: now + 3600}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"shop-db": true, "/shop-db": true, "my-shop-db": false, "later": false} {
		if got := engine.IsMuted(name); got != want {
			t.Errorf("IsMuted(%q) = %v, want %v", name, got, want)
		}
	}

	// A muted alert is kept in the history and does not use up the cooldown.
	rule := models.AlertRule{RuleKey: "cpu", Enabled: true, CooldownMinutes: 15}
	alert := models.AlertNotification{RuleID: "cpu", Container: "shop-db", Message: "high"}
	engine.tryFire(queuedAlert{rule: rule, notification: alert})
	if _, err := engine.RemoveMute(shop.ID); err != nil {
		t.Fatal(err)
	}
	engine.tryFire(queuedAlert{rule: rule, notification: alert})
	history, err := engine.repo.ListHistory(10)
	if err != nil || len(history) != 2 {
		t.Fatalf("history = %v, %v", history, err)
	}
	seen := map[string]bool{history[0].Status: true, history[1].Status: true}
	if !seen[models.AlertStatusMuted] || !seen[models.AlertStatusFired] {
		t.Fatalf("statuses = %v, want muted and fired", seen)
	}
}
