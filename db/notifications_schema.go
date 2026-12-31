package db

import (
	"database/sql"
	"encoding/json"
	"log"
	"strings"
)

const (
	NotificationSettingsRowID = 1
)

// Notification channel types stored in notification_channels.channel_type.
const (
	ChannelTypeSlack   = "slack"
	ChannelTypeTeams   = "teams"
	ChannelTypeDiscord = "discord"
	ChannelTypeEmail   = "email"
)

func notificationSchemaSQL() string {
	return `
	CREATE TABLE IF NOT EXISTS notification_settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		enabled BOOLEAN NOT NULL DEFAULT 0,
		notify_container_actions BOOLEAN NOT NULL DEFAULT 1,
		notify_security_events BOOLEAN NOT NULL DEFAULT 1,
		notify_admin_actions BOOLEAN NOT NULL DEFAULT 1,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		slack_webhook_url TEXT NOT NULL DEFAULT '',
		teams_webhook_url TEXT NOT NULL DEFAULT ''
	);
	INSERT OR IGNORE INTO notification_settings (id) VALUES (1);
	CREATE TABLE IF NOT EXISTS notification_channels (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		channel_type TEXT NOT NULL,
		name TEXT NOT NULL,
		enabled BOOLEAN NOT NULL DEFAULT 1,
		config TEXT NOT NULL DEFAULT '{}',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_notification_channels_type ON notification_channels(channel_type);
	CREATE INDEX IF NOT EXISTS idx_notification_channels_enabled ON notification_channels(enabled);
	`
}

func migrateNotificationSchema() error {
	if _, err := DB.Exec(notificationSchemaSQL()); err != nil {
		return err
	}

	if err := allowSeveralChannelsPerType(); err != nil {
		return err
	}

	legacyColumns := []struct {
		table  string
		column string
		def    string
	}{
		{"notification_settings", "slack_webhook_url", "TEXT NOT NULL DEFAULT ''"},
		{"notification_settings", "teams_webhook_url", "TEXT NOT NULL DEFAULT ''"},
		{"notification_settings", "updated_at", "DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP"},
		{"notification_settings", "delivery_user_set", "BOOLEAN NOT NULL DEFAULT 0"},
	}

	for _, item := range legacyColumns {
		if tableHasColumn(item.table, item.column) {
			continue
		}
		_, err := DB.Exec("ALTER TABLE " + item.table + " ADD COLUMN " + item.column + " " + item.def)
		if err != nil {
			log.Printf("Notification migration note (safe to ignore): %v", err)
		}
	}

	_, err := DB.Exec(`INSERT OR IGNORE INTO notification_settings (id) VALUES (1)`)
	return err
}

func tableHasColumn(tableName, columnName string) bool {
	switch tableName {
	case "notification_settings", "notification_channels":
	default:
		return false
	}

	rows, err := DB.Query("PRAGMA table_info(" + tableName + ")")
	if err != nil {
		return false
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull int
		var defaultValue sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			return false
		}
		if name == columnName {
			return true
		}
	}
	return false
}

// MigrateNotificationChannelsFromLegacy copies deprecated webhook columns on
// notification_settings into notification_channels when the channels table is empty.
func MigrateNotificationChannelsFromLegacy() error {
	var count int
	if err := DB.QueryRow(`SELECT COUNT(*) FROM notification_channels`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	if !tableHasColumn("notification_settings", "slack_webhook_url") {
		return nil
	}

	var slackURL, teamsURL sql.NullString
	err := DB.QueryRow(`
		SELECT slack_webhook_url, teams_webhook_url
		FROM notification_settings WHERE id = 1`,
	).Scan(&slackURL, &teamsURL)
	if err != nil {
		return err
	}

	migrated := false
	if url := strings.TrimSpace(slackURL.String); url != "" {
		if err := SaveNotificationChannel(0, ChannelTypeSlack, "Slack", true, map[string]string{"webhook_url": url}); err != nil {
			return err
		}
		migrated = true
	}
	if url := strings.TrimSpace(teamsURL.String); url != "" {
		if err := SaveNotificationChannel(0, ChannelTypeTeams, "Microsoft Teams", true, map[string]string{"webhook_url": url}); err != nil {
			return err
		}
		migrated = true
	}

	if migrated {
		_, err = DB.Exec(`
			UPDATE notification_settings
			SET slack_webhook_url = '', teams_webhook_url = '', updated_at = CURRENT_TIMESTAMP
			WHERE id = 1`)
		if err != nil {
			return err
		}
	}

	return nil
}

// SaveNotificationChannel updates the channel with this id, or adds one when id is 0.
func SaveNotificationChannel(id int64, channelType, name string, enabled bool, config map[string]string) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return err
	}
	if id == 0 {
		_, err = DB.Exec(`INSERT INTO notification_channels (channel_type, name, enabled, config) VALUES (?, ?, ?, ?)`,
			channelType, name, enabled, string(configJSON))
		return err
	}
	_, err = DB.Exec(`UPDATE notification_channels SET name = ?, enabled = ?, config = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		name, enabled, string(configJSON), id)
	return err
}

// allowSeveralChannelsPerType rebuilds the table of versions before 1.2.0, which
// had UNIQUE(channel_type). SQLite cannot drop a constraint. Channels keep their
// ids, because alert rules refer to them.
func allowSeveralChannelsPerType() error {
	var definition string
	if err := DB.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'notification_channels'`).Scan(&definition); err != nil {
		return err
	}
	if !strings.Contains(definition, "UNIQUE(channel_type)") {
		return nil
	}
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var lastID int64
	if err := tx.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM sqlite_sequence WHERE name = 'notification_channels'`).Scan(&lastID); err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE notification_channels RENAME TO notification_channels_old;
		DROP INDEX IF EXISTS idx_notification_channels_type;
		DROP INDEX IF EXISTS idx_notification_channels_enabled;` + notificationSchemaSQL() + `
		INSERT INTO notification_channels (id, channel_type, name, enabled, config, created_at, updated_at)
			SELECT id, channel_type, name, enabled, config, created_at, updated_at FROM notification_channels_old;
		DROP TABLE notification_channels_old;`); err != nil {
		return err
	}
	// Never reuse the id of a deleted channel: an alert rule may still name it.
	if _, err := tx.Exec(`DELETE FROM sqlite_sequence WHERE name = 'notification_channels'`); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO sqlite_sequence (name, seq) VALUES ('notification_channels', ?)`, lastID); err != nil {
		return err
	}
	return tx.Commit()
}

// NotificationTablesExist reports whether notification tables are present.
func NotificationTablesExist() (bool, error) {
	var settingsCount, channelsCount int
	if err := DB.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'notification_settings'`,
	).Scan(&settingsCount); err != nil {
		return false, err
	}
	if err := DB.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'notification_channels'`,
	).Scan(&channelsCount); err != nil {
		return false, err
	}
	return settingsCount > 0 && channelsCount > 0, nil
}
