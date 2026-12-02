package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

func TestLiveStatsHub_SharedStreamAndAutoStop(t *testing.T) {
	var dockerCalls atomic.Int32
	canceledCh := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/stats") {
			w.WriteHeader(http.StatusOK)
			return
		}
		dockerCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)

		for i := 1; i <= 20; i++ {
			select {
			case <-r.Context().Done():
				select {
				case canceledCh <- struct{}{}:
				default:
				}
				return
			default:
			}
			line := fmt.Sprintf(
				`{"cpu_stats":{"cpu_usage":{"total_usage":%d},"system_cpu_usage":%d,"online_cpus":2},"precpu_stats":{"cpu_usage":{"total_usage":%d},"system_cpu_usage":%d},"memory_stats":{"usage":%d,"limit":104857600,"stats":{"cache":1048576}},"networks":{"eth0":{"rx_bytes":%d,"tx_bytes":%d}},"pids_stats":{"current":12,"limit":256},"blkio_stats":{"io_service_bytes_recursive":[{"op":"read","value":%d},{"op":"write","value":%d}]}}`+"\n",
				uint64(i)*2000000,
				uint64(i)*100000000,
				uint64(i-1)*2000000,
				uint64(i-1)*100000000,
				uint64(10485760+i*1024),
				uint64(i)*4096,
				uint64(i)*2048,
				uint64(i)*8192,
				uint64(i)*1024,
			)
			_, _ = w.Write([]byte(line))
			if flusher != nil {
				flusher.Flush()
			}
			time.Sleep(15 * time.Millisecond)
		}
	}))
	defer srv.Close()

	cli, err := client.NewClientWithOpts(client.WithHost(srv.URL))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer cli.Close()

	hub := &liveStatsHub{streams: make(map[string]*containerStatsStream)}
	ch1, done1, _, unsub1 := hub.subscribe(cli, "cid-live", 104857600, 2)
	ch2, _, _, unsub2 := hub.subscribe(cli, "cid-live", 104857600, 2)

	select {
	case stat := <-ch1:
		if stat.CPU <= 0 {
			t.Errorf("expected positive CPU, got %v", stat.CPU)
		}
		if stat.Memory <= 0 {
			t.Errorf("expected positive Memory, got %v", stat.Memory)
		}
		if stat.NetRx == 0 || stat.NetTx == 0 || stat.BlkRead == 0 || stat.BlkWrite == 0 || stat.Pids != 12 || stat.PidsLimit != 256 {
			t.Errorf("unexpected network/blkio/pids fields: %+v", stat)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ch1 live stat")
	}

	select {
	case stat := <-ch2:
		if stat.Memory <= 0 {
			t.Errorf("expected positive Memory on ch2, got %v", stat.Memory)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ch2 live stat")
	}

	if got := dockerCalls.Load(); got != 1 {
		t.Fatalf("expected 1 shared Docker /stats stream for 2 subscribers, got %d", got)
	}

	unsub1()
	// Stream must still stay alive while ch2 is subscribed.
	select {
	case <-done1:
		t.Fatal("stream stopped early while second subscriber was still active")
	case <-time.After(40 * time.Millisecond):
	}

	unsub2()
	select {
	case <-done1:
	case <-time.After(2 * time.Second):
		t.Fatal("expected stream to stop after last subscriber unsubscribed")
	}
	select {
	case <-canceledCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected underlying Docker request context to be canceled")
	}
}

