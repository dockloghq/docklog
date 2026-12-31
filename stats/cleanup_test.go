package stats

import (
	"path/filepath"
	"testing"

	"docklog/db"
)

func TestOldEventsAreDeleted(t *testing.T) {
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	if _, err := db.DB.Exec(`
		INSERT INTO audit_logs (message, timestamp) VALUES ('old', datetime('now', '-91 days')), ('new', datetime('now', '-89 days'));
		INSERT INTO alert_history (id, rule_key, severity, source, message, status, created_at) VALUES
			(1, 'r', 'info', 's', 'old', 'sent', datetime('now', '-91 days')),
			(2, 'r', 'info', 's', 'new', 'sent', datetime('now', '-89 days'));
		INSERT INTO alert_deliveries (alert_history_id, channel_id, channel_type) VALUES (1, 1, 'slack'), (2, 1, 'slack');
	`); err != nil {
		t.Fatal(err)
	}

	deleteOldEvents(90)

	for query, want := range map[string]string{
		"SELECT group_concat(message) FROM audit_logs":                "new",
		"SELECT group_concat(message) FROM alert_history":             "new",
		"SELECT group_concat(alert_history_id) FROM alert_deliveries": "2",
	} {
		var got string
		if err := db.DB.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Errorf("%s = %q (%v), want %q", query, got, err, want)
		}
	}
}

func TestEnvDays(t *testing.T) {
	for value, want := range map[string]int{"": 90, "30": 30, "0": 90, "-1": 90, "x": 90} {
		t.Setenv("AUDIT_RETENTION_DAYS", value)
		if got := envDays("AUDIT_RETENTION_DAYS", 90); got != want {
			t.Errorf("envDays(%q) = %d, want %d", value, got, want)
		}
	}
}
