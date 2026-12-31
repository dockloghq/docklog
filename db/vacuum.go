package db

import (
	"context"
	"log"
)

const autoVacuumIncremental = 2

// enableAutoVacuum lets ReclaimSpace give free pages back to the disk. SQLite
// takes this setting only before the first table exists, so it must run before
// anything else writes to a new database. An existing file needs one VACUUM.
func enableAutoVacuum() {
	ctx := context.Background()
	// The setting belongs to the connection until VACUUM stores it in the file.
	conn, err := DB.Conn(ctx)
	if err != nil {
		return
	}
	defer conn.Close()

	var mode, tables int
	if err := conn.QueryRowContext(ctx, "PRAGMA auto_vacuum").Scan(&mode); err != nil || mode == autoVacuumIncremental {
		return
	}
	if _, err := conn.ExecContext(ctx, "PRAGMA auto_vacuum = INCREMENTAL"); err != nil {
		log.Printf("Database: could not turn on automatic shrinking: %v", err)
		return
	}
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master").Scan(&tables); err != nil || tables == 0 {
		return
	}
	log.Printf("Database: compacting once so that it can shrink by itself. This can take a while for a large file.")
	if _, err := conn.ExecContext(ctx, "VACUUM"); err != nil {
		log.Printf("Database: compacting failed, will try again at the next start: %v", err)
	}
}

// ReclaimSpace returns the pages of deleted rows to the disk.
func ReclaimSpace() error {
	if _, err := DB.Exec("PRAGMA incremental_vacuum"); err != nil {
		return err
	}
	// In WAL mode the file itself shrinks only at a checkpoint.
	_, err := DB.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	return err
}
