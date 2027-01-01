package server

import (
	"docklog/dockerutil"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"docklog/db"

	"github.com/moby/moby/client"
)

func TestContainerLogSearchReadsTheWholeLog(t *testing.T) {
	setActionFlags(t, true)
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB.Close() })

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var records []mockLogRecord
	for i := 0; i < 20000; i++ {
		text := fmt.Sprintf("request %d ok", i)
		switch {
		case i == 3:
			text = "\x1b[31mERROR\x1b[0m payment 42 refused"
		case i%1000 == 0:
			text = fmt.Sprintf("WARN slow query %d", i)
		}
		records = append(records, mockLogRecord{ts: start.Add(time.Duration(i) * time.Second), line: text})
	}
	body := encodeMultiplexedLines(records)
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/logs") {
			_, _ = w.Write(body)
			return
		}
		fmt.Fprint(w, `{"Id":"web","Name":"/web","Config":{"Image":"nginx"}}`)
	}))
	defer docker.Close()
	cli, err := client.NewClientWithOpts(client.WithHost("tcp://"+strings.TrimPrefix(docker.URL, "http://")), client.WithVersion("1.44"))
	if err != nil {
		t.Fatal(err)
	}

	env := &permissionEnv{t: t, server: New(Deps{Docker: cli})}
	api := env.server.echo.Group("/api")
	env.server.setupAPIMiddleware(api)
	env.server.registerContainerRoutes(api)
	member := env.addUser("member", false, false, false, "web")
	outsider := env.addUser("outsider", false, false, false, "other")

	search := func(token, query string) (int, logSearchResult) {
		rec := env.do(token, http.MethodGet, "/api/containers/web/logs/search?"+query, "", "")
		var result logSearchResult
		_ = json.Unmarshal(rec.Body.Bytes(), &result)
		return rec.Code, result
	}

	tests := []struct {
		name, query    string
		matched, lines int
		last           string
	}{
		{"old line", "q=PAYMENT+42", 1, 1, "refused"},
		{"plain text is not a pattern", "q=payment+.*refused", 0, 0, ""},
		{"regex", "regex=true&q=" + url.QueryEscape(`payment \d+ refused$`), 1, 1, "refused"},
		{"case", "case=true&q=PAYMENT", 0, 0, ""},
		{"level through colours", "level=error", 1, 1, "refused"},
		{"newest matches are kept", "level=warn&limit=5", 20, 5, "slow query 19000"},
		{"time range", "q=request&since=" + start.Add(19998*time.Second).Format(time.RFC3339), 2, 2, "request 19999 ok"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, result := search(member, tt.query)
			if code != http.StatusOK || result.Scanned != 20000 || result.Matched != tt.matched || len(result.Lines) != tt.lines {
				t.Fatalf("code=%d scanned=%d matched=%d lines=%d", code, result.Scanned, result.Matched, len(result.Lines))
			}
			if tt.lines > 0 && !strings.HasSuffix(result.Lines[len(result.Lines)-1], tt.last) {
				t.Fatalf("last line = %q, want suffix %q", result.Lines[len(result.Lines)-1], tt.last)
			}
		})
	}

	for query, want := range map[string]int{"": 400, "regex=true&q=(": 400, "level=loud": 400, "q=x&since=nope": 400} {
		if code, _ := search(member, query); code != want {
			t.Errorf("query %q: code=%d want %d", query, code, want)
		}
	}
	if code, _ := search(outsider, "q=request"); code != http.StatusForbidden {
		t.Errorf("outsider: code=%d want 403", code)
	}
}

func TestLogSearchSplitsLinesAcrossFrames(t *testing.T) {
	var lines []string
	splitter := &dockerutil.LineSplitter{Emit: func(line string) { lines = append(lines, line) }}
	for _, frame := range []string{"one\ntw", "o\n", strings.Repeat("x", 64*1024+10), "\nlast"} {
		_, _ = splitter.Write([]byte(frame))
	}
	splitter.Flush()
	if len(lines) != 4 || lines[1] != "two" || len(lines[2]) != 64*1024 || lines[3] != "last" {
		t.Fatalf("got %d lines", len(lines))
	}
}

func TestLogSearchReadsSwarmPrefix(t *testing.T) {
	ts, message := splitLogLine("web.1 | 2026-12-01T00:00:00Z a | b")
	if ts.IsZero() || message != "a | b" {
		t.Fatalf("ts=%v message=%q", ts, message)
	}
	if _, message := splitLogLine("2026-12-01T00:00:00Z a | b"); message != "a | b" {
		t.Fatalf("message=%q", message)
	}
}

func TestJSONLogLevel(t *testing.T) {
	for line, want := range map[string]string{
		`{"level":"info","error":null}`:        "info",
		`{"level":50,"msg":"ok"}`:              "error",
		`{"Severity":"WARNING"}`:               "warn",
		`{"log":{"level":"debug"},"err":"x"}`:  "debug",
		`{"level":"custom","msg":"it failed"}`: "error",
		`{"error" broken}`:                     "error",
		`{"msg":"fine"}`:                       "info",
	} {
		if got := logLevel(line); got != want {
			t.Errorf("%s: %s, want %s", line, got, want)
		}
	}
}
