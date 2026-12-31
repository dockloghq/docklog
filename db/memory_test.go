package db

import (
	"sync"
	"testing"
)

func TestInMemoryDatabaseIsSharedByConnections(t *testing.T) {
	if err := InitDB(":memory:"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var n int
			if err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&n); err != nil {
				t.Error(err)
			}
			if _, err := DB.Exec("CREATE TABLE IF NOT EXISTS probe (id INTEGER)"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	if err := InitDB(":memory:"); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec("SELECT * FROM probe"); err == nil {
		t.Fatal("a new in-memory database must start empty")
	}
}
