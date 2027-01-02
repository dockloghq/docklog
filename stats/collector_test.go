package stats

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

func TestCollectStats_WorkerPoolAndLiveProviderReuse(t *testing.T) {
	var statsHits atomic.Int32
	var seenMu sync.Mutex
	seenIDs := make(map[string]bool)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/containers/json"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"Id":"c1-live","State":"running"},
				{"Id":"c2-poll","State":"running"},
				{"Id":"c3-poll","State":"running"},
				{"Id":"c4-stopped","State":"exited"}
			]`))
		case strings.HasSuffix(r.URL.Path, "/stats"):
			statsHits.Add(1)
			parts := strings.Split(strings.TrimSuffix(r.URL.Path, "/stats"), "/")
			cid := parts[len(parts)-1]
			seenMu.Lock()
			seenIDs[cid] = true
			seenMu.Unlock()

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"cpu_stats": map[string]interface{}{
					"cpu_usage":        map[string]uint64{"total_usage": 2000000},
					"system_cpu_usage": 100000000,
					"online_cpus":      2,
				},
				"memory_stats": map[string]interface{}{
					"usage": 20971520,
					"stats": map[string]uint64{"cache": 1048576},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	cli, err := client.NewClientWithOpts(client.WithHost(srv.URL))
	if err != nil {
		t.Fatalf("failed creating client: %v", err)
	}
	defer cli.Close()

	SetLiveContainerStatProvider(func(id string) (float64, int64, bool) {
		if id == "c1-live" {
			return 12.5, 4200000, true
		}
		return 0, 0, false
	})
	defer SetLiveContainerStatProvider(nil)

	collectStats(cli)

	if got := statsHits.Load(); got != 2 {
		t.Fatalf("expected 2 ContainerStats calls (skipping live-cached and exited), got %d", got)
	}

	seenMu.Lock()
	if seenIDs["c1-live"] || !seenIDs["c2-poll"] || !seenIDs["c3-poll"] || seenIDs["c4-stopped"] {
		t.Errorf("unexpected polled container set: %v", seenIDs)
	}
	seenMu.Unlock()

	if pt, ok := Registry.GetContainerLast("c1-live"); !ok || pt.CPU != 12.5 || pt.Memory != 4200000 {
		t.Errorf("expected live provider stat recorded for c1-live, got ok=%v pt=%+v", ok, pt)
	}
	if pt, ok := Registry.GetContainerLast("c2-poll"); !ok || pt.Memory != 19922944 {
		t.Errorf("expected polled stat recorded for c2-poll, got ok=%v pt=%+v", ok, pt)
	}
}

func TestCollectLiveFleetStats_PreCPUAndLiveProvider(t *testing.T) {
	longID := "abcdef1234567890abcdef1234567890"
	var statsHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/containers/json"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"Id":"c-live-1","State":"running"},
				{"Id":"` + longID + `","State":"running"}
			]`))
		case strings.HasSuffix(r.URL.Path, "/stats"):
			statsHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"cpu_stats": map[string]interface{}{
					"cpu_usage":        map[string]uint64{"total_usage": 2500000},
					"system_cpu_usage": 200000000,
					"online_cpus":      2,
				},
				"precpu_stats": map[string]interface{}{
					"cpu_usage":        map[string]uint64{"total_usage": 2000000},
					"system_cpu_usage": 100000000,
				},
				"memory_stats": map[string]interface{}{
					"usage": 10485760,
					"stats": map[string]uint64{"cache": 485760},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	cli, err := client.NewClientWithOpts(client.WithHost(srv.URL))
	if err != nil {
		t.Fatalf("failed creating client: %v", err)
	}
	defer cli.Close()

	SetLiveContainerStatProvider(func(id string) (float64, int64, bool) {
		if id == "c-live-1" {
			return 33.25, 8000000, true
		}
		return 0, 0, false
	})
	defer SetLiveContainerStatProvider(nil)

	_, seqBefore, _ := LatestFleetStatsWithSeq()
	collectLiveFleetStats(cli)

	if got := statsHits.Load(); got != 1 {
		t.Fatalf("expected 1 Docker stats call, got %d", got)
	}

	snap, seqAfter, ok := LatestFleetStatsWithSeq()
	if !ok || seqAfter <= seqBefore {
		t.Fatalf("expected updated fleet stats sequence (%d -> %d, ok=%v)", seqBefore, seqAfter, ok)
	}

	if st, exists := snap["c-live-1"]; !exists || st.CPU != 33.25 || st.Memory != 8000000 {
		t.Errorf("unexpected stat for c-live-1: %+v exists=%v", st, exists)
	}

	// (2500000-2000000)/(200000000-100000000) * 2 * 100 = 1.0%
	if st, exists := snap[longID[:12]]; !exists || st.CPU != 1.0 || st.Memory != 10000000 {
		t.Errorf("unexpected short-ID stat for %s: %+v exists=%v", longID[:12], st, exists)
	}

	if cpu, mem, ok := GetLiveOrFleetContainerStat(longID[:12]); !ok || cpu != 1.0 || mem != 10000000 {
		t.Errorf("unexpected GetLiveOrFleetContainerStat result: cpu=%v mem=%v ok=%v", cpu, mem, ok)
	}
}


func TestManyContainersAreReadLessOften(t *testing.T) {
	for running, want := range map[int]time.Duration{0: 5 * time.Second, 20: 5 * time.Second, 40: 10 * time.Second, 500: 15 * time.Second} {
		if got := fleetStatsPause(running); got != want {
			t.Errorf("%d containers: %s, want %s", running, got, want)
		}
	}
}
