package server

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

func parseMockDockerTimestamp(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	if secStr, nsecStr, ok := strings.Cut(raw, "."); ok {
		sec, err1 := strconv.ParseInt(secStr, 10, 64)
		nsec, err2 := strconv.ParseInt(nsecStr, 10, 64)
		if err1 == nil && err2 == nil {
			return time.Unix(sec, nsec).UTC()
		}
	}
	t, _ := parseLogTimeQuery(raw)
	return t
}

type mockLogRecord struct {
	ts   time.Time
	line string
}

func encodeMultiplexedLines(records []mockLogRecord) []byte {
	var buf bytes.Buffer
	for _, r := range records {
		payload := []byte(r.ts.UTC().Format(time.RFC3339Nano) + " " + r.line + "\n")
		hdr := make([]byte, 8)
		hdr[0] = 1
		binary.BigEndian.PutUint32(hdr[4:], uint32(len(payload)))
		buf.Write(hdr)
		buf.Write(payload)
	}
	return buf.Bytes()
}

func TestFetchContainerLogsBefore_WindowedPagination(t *testing.T) {
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	t.Run("stops in single 5m call when active", func(t *testing.T) {
		var records []mockLogRecord
		// 20 lines in the last 3 minutes + 50 older lines 2 hours ago
		for i := 0; i < 50; i++ {
			records = append(records, mockLogRecord{
				ts:   base.Add(-2 * time.Hour).Add(time.Duration(i) * time.Second),
				line: fmt.Sprintf("old-%d", i),
			})
		}
		for i := 0; i < 20; i++ {
			records = append(records, mockLogRecord{
				ts:   base.Add(-3 * time.Minute).Add(time.Duration(i) * time.Second),
				line: fmt.Sprintf("recent-%d", i),
			})
		}

		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasSuffix(r.URL.Path, "/logs") {
				w.WriteHeader(http.StatusOK)
				return
			}
			calls++
			sinceStr := r.URL.Query().Get("since")
			untilStr := r.URL.Query().Get("until")
			since := parseMockDockerTimestamp(sinceStr)
			until := parseMockDockerTimestamp(untilStr)

			var matched []mockLogRecord
			for _, rec := range records {
				if !since.IsZero() && rec.ts.Before(since) {
					continue
				}
				if !until.IsZero() && rec.ts.After(until) {
					continue
				}
				matched = append(matched, rec)
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(encodeMultiplexedLines(matched))
		}))
		defer srv.Close()

		cli, err := client.NewClientWithOpts(client.WithHost(srv.URL))
		if err != nil {
			t.Fatalf("failed creating docker client: %v", err)
		}
		defer cli.Close()

		created := base.Add(-24 * time.Hour).Format(time.RFC3339Nano)
		until := base.Format(time.RFC3339Nano)
		logs, err := fetchContainerLogsBefore(context.Background(), cli, "cid", false, created, until, 10, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 1 {
			t.Fatalf("expected 1 Docker call, got %d", calls)
		}
		if len(logs) != 10 {
			t.Fatalf("expected 10 lines, got %d", len(logs))
		}
		if got := logs[0]; got != records[len(records)-10].ts.Format(time.RFC3339Nano)+" recent-10" {
			t.Errorf("unexpected first line: %q", got)
		}
		if got := logs[9]; got != records[len(records)-1].ts.Format(time.RFC3339Nano)+" recent-19" {
			t.Errorf("unexpected last line: %q", got)
		}
	})

	t.Run("walks disjoint windows cleanly with no duplicates or gaps", func(t *testing.T) {
		var records []mockLogRecord
		// Put a record exactly at base-5m (boundary), 3 records in [base-5m, base], and 7 records in [base-30m, base-5m)
		records = append(records, mockLogRecord{ts: base.Add(-20 * time.Minute), line: "w2-0"})
		records = append(records, mockLogRecord{ts: base.Add(-15 * time.Minute), line: "w2-1"})
		records = append(records, mockLogRecord{ts: base.Add(-10 * time.Minute), line: "w2-2"})
		records = append(records, mockLogRecord{ts: base.Add(-5 * time.Minute), line: "boundary"})
		records = append(records, mockLogRecord{ts: base.Add(-2 * time.Minute), line: "w1-0"})
		records = append(records, mockLogRecord{ts: base.Add(-1 * time.Minute), line: "w1-1"})

		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasSuffix(r.URL.Path, "/logs") {
				w.WriteHeader(http.StatusOK)
				return
			}
			calls++
			since := parseMockDockerTimestamp(r.URL.Query().Get("since"))
			until := parseMockDockerTimestamp(r.URL.Query().Get("until"))

			var matched []mockLogRecord
			for _, rec := range records {
				if !since.IsZero() && rec.ts.Before(since) {
					continue
				}
				if !until.IsZero() && rec.ts.After(until) {
					continue
				}
				matched = append(matched, rec)
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(encodeMultiplexedLines(matched))
		}))
		defer srv.Close()

		cli, err := client.NewClientWithOpts(client.WithHost(srv.URL))
		if err != nil {
			t.Fatalf("failed creating docker client: %v", err)
		}
		defer cli.Close()

		created := base.Add(-48 * time.Hour).Format(time.RFC3339Nano)
		until := base.Format(time.RFC3339Nano)
		logs, err := fetchContainerLogsBefore(context.Background(), cli, "cid", false, created, until, 6, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 2 {
			t.Fatalf("expected 2 Docker calls across 5m and 1h windows, got %d", calls)
		}
		if len(logs) != 6 {
			t.Fatalf("expected all 6 lines, got %d: %v", len(logs), logs)
		}
		expected := []string{"w2-0", "w2-1", "w2-2", "boundary", "w1-0", "w1-1"}
		for i, want := range expected {
			if len(logs[i]) < len(want) || logs[i][len(logs[i])-len(want):] != want {
				t.Errorf("line %d = %q, want suffix %q", i, logs[i], want)
			}
		}
	})

	t.Run("returns empty without calling docker when until is before created", func(t *testing.T) {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasSuffix(r.URL.Path, "/logs") {
				w.WriteHeader(http.StatusOK)
				return
			}
			calls++
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		cli, err := client.NewClientWithOpts(client.WithHost(srv.URL))
		if err != nil {
			t.Fatalf("failed creating docker client: %v", err)
		}
		defer cli.Close()

		created := base.Format(time.RFC3339Nano)
		until := base.Add(-time.Minute).Format(time.RFC3339Nano)
		logs, err := fetchContainerLogsBefore(context.Background(), cli, "cid", false, created, until, 50, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls != 0 {
			t.Fatalf("expected 0 Docker calls, got %d", calls)
		}
		if len(logs) != 0 {
			t.Fatalf("expected 0 logs, got %d", len(logs))
		}
	})
}
