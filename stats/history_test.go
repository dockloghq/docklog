package stats

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"docklog/db"
)

func TestRingBufferKeepsADayOfMinutes(t *testing.T) {
	rb := NewRingBuffer(0)
	start := time.Now().Truncate(time.Second).Add(-30 * time.Hour)
	for i := 0; i < 30*60; i++ {
		rb.Push(float64(i), 0, start.Add(time.Duration(i)*time.Minute))
	}
	points := rb.GetAllPoints()
	if len(points) != 24*60 || points[0].CPU != 6*60 {
		t.Fatalf("got %d points from %v, want 1440 from 360", len(points), points[0].CPU)
	}
	if last, _ := rb.Last(); last.CPU != 30*60-1 || points[len(points)-1] != last {
		t.Errorf("last = %v", last)
	}
	if got := len(rb.GetSince(start.Add(29 * time.Hour))); got != 60 {
		t.Errorf("last hour has %d points, want 60", got)
	}
}

func TestFlushKeepsThePeak(t *testing.T) {
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	usage := &usageAgg{}
	usage.add(2, 100)
	usage.add(98, 300)
	hourlyContainerAgg.data = map[string]*usageAgg{"c1": usage}
	flushHourlyAggregates()

	var cpu, cpuMax float64
	var mem, memMax int64
	err := db.DB.QueryRow("SELECT cpu, memory, cpu_max, memory_max FROM stats WHERE container_id = 'c1'").Scan(&cpu, &mem, &cpuMax, &memMax)
	if err != nil || cpu != 50 || mem != 200 || cpuMax != 98 || memMax != 300 {
		t.Errorf("got cpu %v/%v memory %v/%v (%v)", cpu, cpuMax, mem, memMax, err)
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	path := filepath.Join(t.TempDir(), "snapshot.json")
	t.Setenv("STATS_SNAPSHOT_PATH", path)
	saved := Registry
	defer func() { Registry = saved }()
	reset := func() {
		Registry = &RingBufferRegistry{systemBuffer: NewRingBuffer(0), containerBuffers: map[string]*RingBuffer{}}
	}

	reset()
	Registry.PushContainer("c1", 42, 7, time.Now())
	if err := SaveSnapshotToFile(); err != nil {
		t.Fatal(err)
	}
	reset()
	RestoreSnapshotFromFile()
	if p, ok := Registry.GetContainerLast("c1"); !ok || p.CPU != 42 {
		t.Errorf("restored %v %v", p, ok)
	}

	plain := `{"containers":{"c2":[{"timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","cpu":9,"memory":1}]}}`
	if err := os.WriteFile(path, []byte(plain), 0o600); err != nil {
		t.Fatal(err)
	}
	reset()
	RestoreSnapshotFromFile()
	if p, ok := Registry.GetContainerLast("c2"); !ok || p.CPU != 9 {
		t.Errorf("restored an uncompressed snapshot as %v %v", p, ok)
	}
}
