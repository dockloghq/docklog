package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func fileSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

func TestDatabaseShrinksAfterDelete(t *testing.T) {
	for _, existing := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "docklog.db")
		if existing {
			// A file from a version that never turned the setting on.
			old, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := old.Exec("PRAGMA journal_mode = WAL; CREATE TABLE keep (v TEXT); INSERT INTO keep VALUES ('kept')"); err != nil {
				t.Fatal(err)
			}
			old.Close()
		}
		if err := InitDB(path); err != nil {
			t.Fatal(err)
		}
		if _, err := DB.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 5000)
			INSERT INTO audit_logs (message) SELECT hex(randomblob(500)) FROM n`); err != nil {
			t.Fatal(err)
		}
		if err := ReclaimSpace(); err != nil {
			t.Fatal(err)
		}
		full := fileSize(t, path)
		if _, err := DB.Exec("DELETE FROM audit_logs"); err != nil {
			t.Fatal(err)
		}
		if err := ReclaimSpace(); err != nil {
			t.Fatal(err)
		}
		if after := fileSize(t, path); after > full/5 {
			t.Errorf("existing=%v: file is %d bytes after deleting, was %d", existing, after, full)
		}
		if existing {
			var v string
			if err := DB.QueryRow("SELECT v FROM keep").Scan(&v); err != nil || v != "kept" {
				t.Errorf("old data lost: %q %v", v, err)
			}
		}
		DB.Close()
	}
}
