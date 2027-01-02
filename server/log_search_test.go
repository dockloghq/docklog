package server

import (
	"docklog/dockerutil"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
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

func TestSearchOverSeveralContainers(t *testing.T) {
	setActionFlags(t, true)
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB.Close() })
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		name := parts[len(parts)-2]
		switch {
		case strings.HasSuffix(r.URL.Path, "/containers/json"):
			fmt.Fprint(w, `[{"Id":"web","Names":["/web"]},{"Id":"api","Names":["/api"]},{"Id":"broken","Names":["/broken"]},{"Id":"secret","Names":["/secret"]}]`)
		case strings.HasSuffix(r.URL.Path, "/logs") && name == "broken":
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasSuffix(r.URL.Path, "/logs"):
			offset := map[string]time.Duration{"web": 0, "api": time.Second, "secret": 0}[name]
			_, _ = w.Write(encodeMultiplexedLines([]mockLogRecord{
				{ts: start.Add(offset), line: "order 7 in " + name}, {ts: start.Add(offset + 2*time.Second), line: "order 7 done in " + name}, {ts: start, line: "other"},
			}))
		default:
			fmt.Fprintf(w, `{"Id":%q,"Name":%q,"Config":{}}`, name, "/"+name)
		}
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
	member := env.addUser("member", false, false, false, "web,api,broken")

	search := func(query string) (int, containersSearchResult) {
		rec := env.do(member, http.MethodGet, "/api/containers/logs/search?"+query, "", "")
		var result containersSearchResult
		_ = json.Unmarshal(rec.Body.Bytes(), &result)
		return rec.Code, result
	}
	code, result := search("q=order+7")
	var order []string
	for _, line := range result.Lines {
		order = append(order, line.Container)
	}
	if code != http.StatusOK || strings.Join(order, ",") != "web,api,web,api" || result.Matched != 4 || result.Scanned != 6 || strings.Join(result.Failed, ",") != "broken" {
		t.Errorf("all containers: %d %+v", code, result)
	}
	if _, result := search("q=order+7&container=api&container=secret&limit=1"); len(result.Lines) != 1 || result.Matched != 2 || result.Counts["secret"] != 0 || !strings.Contains(result.Lines[0].Line, "done in api") {
		t.Errorf("chosen containers: %+v", result)
	}
	if code, _ := search(""); code != http.StatusBadRequest {
		t.Errorf("no filter: %d", code)
	}
}

// The words used to be found with these expressions. The answers must be the same.
func FuzzWordLogLevel(f *testing.F) {
	isError := regexp.MustCompile(`(?i)\b(?:error|err|fatal|panic|critical|crit|emerg|fail|failed|failure)\b|exception\b`)
	isWarn := regexp.MustCompile(`(?i)\b(?:warn|warning)\b`)
	isDebug := regexp.MustCompile(`(?i)\b(?:debug|trace)\b`)
	for _, line := range []string{
		"", "all fine", "ERROR: no", "an err", "errors", "java.lang.NullPointerException: x", "exceptional", "my_error", "error_1", "[WARN] debug",
		"debug then warning", "trace", "Failure", "it failed", "ünerror", "errorü", "crit", "critical.", "emerg!", "fatal", "panic(", "warned", "x\x80err\xff",
	} {
		f.Add(line)
	}
	f.Fuzz(func(t *testing.T, line string) {
		want := "info"
		switch {
		case isError.MatchString(line):
			want = "error"
		case isWarn.MatchString(line):
			want = "warn"
		case isDebug.MatchString(line):
			want = "debug"
		}
		if got := wordLogLevel(line); got != want {
			t.Errorf("%q: %s, want %s", line, got, want)
		}
	})
}
