package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync/atomic"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

var (
	memoryKeepAlive *sql.Conn
	memoryDatabases atomic.Int64
)

// connectionString makes every pooled connection wait for a lock instead of
// failing at once. For ":memory:" it also names the database, because SQLite
// otherwise gives each connection its own empty one.
func connectionString(dataSourceName string) string {
	const busyTimeout = "_pragma=busy_timeout(5000)"
	if dataSourceName == ":memory:" {
		return fmt.Sprintf("file:/docklog-%d?vfs=memdb&%s", memoryDatabases.Add(1), busyTimeout)
	}
	if strings.Contains(dataSourceName, "?") {
		return dataSourceName + "&" + busyTimeout
	}
	return dataSourceName + "?" + busyTimeout
}

func InitDB(dataSourceName string) error {
	var err error
	DB, err = sql.Open("sqlite", connectionString(dataSourceName))
	if err != nil {
		return err
	}
	if dataSourceName == ":memory:" {
		// The shared in-memory database lives only while a connection is open.
		if memoryKeepAlive, err = DB.Conn(context.Background()); err != nil {
			return err
		}
	}

	enableAutoVacuum()
	_, _ = DB.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = NORMAL;
	`)

	// Create tables
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE,
		password TEXT,
		is_admin BOOLEAN,
		password_changed BOOLEAN DEFAULT 0,
		can_start BOOLEAN DEFAULT 0,
		can_stop BOOLEAN DEFAULT 0,
		can_restart BOOLEAN DEFAULT 0,
		can_delete BOOLEAN DEFAULT 0,
		can_shell BOOLEAN DEFAULT 0,
		can_view_system BOOLEAN DEFAULT 0,
		is_restricted_access BOOLEAN DEFAULT 1,
		allowed_containers TEXT DEFAULT '.*',
		is_active BOOLEAN DEFAULT 1,
		password_version INTEGER DEFAULT 1
	);
	CREATE TABLE IF NOT EXISTS stats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		container_id TEXT,
		cpu REAL,
		memory INTEGER,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_stats_container_time ON stats(container_id, timestamp);
	CREATE TABLE IF NOT EXISTS system_stats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cpu REAL,
		memory INTEGER,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_system_stats_time ON system_stats(timestamp);
	CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		username TEXT,
		action TEXT,
		resource TEXT,
		status TEXT,
		message TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_time ON audit_logs(timestamp);
	CREATE TABLE IF NOT EXISTS hosts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		url TEXT NOT NULL,
		secret TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS api_tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		hash TEXT NOT NULL UNIQUE,
		read_only BOOLEAN NOT NULL,
		created INTEGER NOT NULL,
		last_used INTEGER NOT NULL DEFAULT 0,
		expires_at INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS recovery_codes (
		user_id INTEGER NOT NULL,
		hash TEXT NOT NULL,
		PRIMARY KEY (user_id, hash)
	);
	CREATE TABLE IF NOT EXISTS registries (
		server TEXT PRIMARY KEY,
		username TEXT NOT NULL,
		password TEXT NOT NULL
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_hosts_name ON hosts (lower(name));
	`
	_, err = DB.Exec(schema)
	if err != nil {
		return err
	}

	if err := migrateNotificationSchema(); err != nil {
		return err
	}

	if err := migrateAlertsSchema(); err != nil {
		return err
	}

	// Auto-migration: add password_version column for existing databases
	_, migErr := DB.Exec("ALTER TABLE users ADD COLUMN password_version INTEGER DEFAULT 1")
	if migErr != nil && !strings.Contains(migErr.Error(), "duplicate column") {
		log.Printf("Migration note (safe to ignore): %v", migErr)
	}

	_, migErr = DB.Exec("ALTER TABLE users ADD COLUMN can_shell BOOLEAN DEFAULT 0")
	if migErr != nil && !strings.Contains(migErr.Error(), "duplicate column") {
		log.Printf("Migration note (safe to ignore): %v", migErr)
	}

	_, migErr = DB.Exec("ALTER TABLE users ADD COLUMN can_view_system BOOLEAN DEFAULT 0")
	if migErr != nil && !strings.Contains(migErr.Error(), "duplicate column") {
		log.Printf("Migration note (safe to ignore): %v", migErr)
	}

	for _, column := range []string{"stats ADD COLUMN cpu_max REAL", "stats ADD COLUMN memory_max INTEGER", "system_stats ADD COLUMN cpu_max REAL", "system_stats ADD COLUMN memory_max INTEGER",
		"users ADD COLUMN sso_issuer TEXT", "users ADD COLUMN sso_subject TEXT", "users ADD COLUMN sso_created BOOLEAN NOT NULL DEFAULT 0",
		"alert_rules ADD COLUMN all_hosts BOOLEAN NOT NULL DEFAULT 0", "users ADD COLUMN totp_secret TEXT", "users ADD COLUMN totp_last_step INTEGER"} {
		if _, err := DB.Exec("ALTER TABLE " + column); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			log.Printf("Migration note (safe to ignore): %v", err)
		}
	}

	if _, err := DB.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_sso ON users (sso_issuer, sso_subject) WHERE sso_subject IS NOT NULL`); err != nil {
		return err
	}

	_, migErr = DB.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_lower ON users (lower(username))`)
	if migErr != nil && !strings.Contains(migErr.Error(), "already exists") {
		log.Printf("Migration note (safe to ignore): %v", migErr)
	}

	return nil
}
