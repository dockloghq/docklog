package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"docklog/k8s"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

const (
	defaultLogSearchLimit = 500
	maxLogSearchLimit     = 2000
	maxLogSearchQuery     = 512
	logSearchTimeout      = 60 * time.Second
)

// logSearchSlots limits how many full log reads run at the same time.
var logSearchSlots = make(chan struct{}, 3)

var ansiSequence = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// logLevel guesses the level of a message from its words. Lines without a level
// word count as "info".
func logLevel(message string) string {
	if level := jsonLogLevel(message); level != "" {
		return level
	}
	return wordLogLevel(message)
}

// wordLogLevel looks at each word once. A search reads millions of lines, and
// regular expressions took most of its CPU time.
func wordLogLevel(message string) string {
	level := "info"
	for i := 0; i < len(message); i++ {
		if !isWordByte(message[i]) {
			continue
		}
		start := i
		for i < len(message) && isWordByte(message[i]) {
			i++
		}
		switch levelOfWord(message[start:i]) {
		case "error":
			return "error"
		case "warn":
			level = "warn"
		case "debug":
			if level == "info" {
				level = "debug"
			}
		}
	}
	return level
}

func isWordByte(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || b == '_'
}

func levelOfWord(word string) string {
	const exception = "exception" // also at the end, as in NullPointerException
	if len(word) >= len(exception) {
		if strings.EqualFold(word[len(word)-len(exception):], exception) {
			return "error"
		}
		return ""
	}
	if len(word) < 3 {
		return ""
	}
	var known []string
	level := "error"
	switch word[0] | 0x20 { // lower case
	case 'e':
		known = []string{"error", "err", "emerg"}
	case 'f':
		known = []string{"fatal", "fail", "failed", "failure"}
	case 'p':
		known = []string{"panic"}
	case 'c':
		known = []string{"critical", "crit"}
	case 'w':
		known, level = []string{"warn", "warning"}, "warn"
	case 'd':
		known, level = []string{"debug"}, "debug"
	case 't':
		known, level = []string{"trace"}, "debug"
	}
	for _, candidate := range known {
		if strings.EqualFold(word, candidate) {
			return level
		}
	}
	return ""
}

// jsonLogLevel reads the level of a line that is one JSON object, or returns "".
// It matches levelOf in frontend/src/utils/jsonLog.js.
func jsonLogLevel(message string) string {
	message = strings.TrimSpace(message)
	if !strings.HasPrefix(message, "{") || !strings.HasSuffix(message, "}") {
		return ""
	}
	var fields map[string]any
	if json.Unmarshal([]byte(message), &fields) != nil {
		return ""
	}
	if nested, ok := fields["log"].(map[string]any); ok && nested["level"] != nil {
		fields["log.level"] = nested["level"]
	}
	for key, value := range fields {
		if !slices.Contains([]string{"level", "severity", "lvl", "levelname", "loglevel", "log.level"}, strings.ToLower(key)) {
			continue
		}
		switch value := value.(type) {
		case float64:
			// The numbers of pino and bunyan.
			switch {
			case value >= 50:
				return "error"
			case value >= 40:
				return "warn"
			case value >= 30:
				return "info"
			default:
				return "debug"
			}
		case string:
			for _, known := range []struct{ start, level string }{
				{"err", "error"}, {"fatal", "error"}, {"panic", "error"}, {"crit", "error"}, {"emerg", "error"}, {"alert", "error"}, {"fail", "error"},
				{"warn", "warn"}, {"debug", "debug"}, {"trace", "debug"}, {"verbose", "debug"}, {"info", "info"}, {"notice", "info"},
			} {
				if strings.HasPrefix(strings.ToLower(value), known.start) {
					return known.level
				}
			}
		}
	}
	return ""
}

type logSearchResult struct {
	Lines   []string `json:"lines"`   // newest matches, oldest first
	Matched int      `json:"matched"` // every match, also those not returned
	Scanned int      `json:"scanned"`
	Partial bool     `json:"partial"` // the time limit ended the search early
}

// logSearch filters log lines one at a time, so a large log is never held in memory.
type logSearch struct {
	pattern      *regexp.Regexp
	level        string
	since, until time.Time
	limit        int

	ring    []string
	next    int
	matched int
	scanned int
}

func parseLogSearch(c echo.Context) (*logSearch, error) {
	search, err := parseLogFilter(c)
	if err == nil && search.pattern == nil && search.level == "" && search.since.IsZero() && search.until.IsZero() {
		return nil, errors.New("Enter search text or choose a filter")
	}
	return search, err
}

// parseLogFilter is parseLogSearch where no filter means every line.
func parseLogFilter(c echo.Context) (*logSearch, error) {
	search := &logSearch{limit: defaultLogSearchLimit, level: c.QueryParam("level")}

	query := c.QueryParam("q")
	if len(query) > maxLogSearchQuery {
		return nil, errors.New("Search text is too long")
	}
	if query != "" {
		if c.QueryParam("regex") != "true" {
			query = regexp.QuoteMeta(query)
		}
		if c.QueryParam("case") != "true" {
			query = "(?i)" + query
		}
		pattern, err := regexp.Compile(query)
		if err != nil {
			return nil, errors.New("Invalid regular expression")
		}
		search.pattern = pattern
	}

	switch search.level {
	case "", "error", "warn", "info", "debug":
	default:
		return nil, errors.New("Unknown log level")
	}

	var err error
	if search.since, err = parseLogTimeQuery(c.QueryParam("since")); err != nil {
		return nil, errors.New("Invalid since timestamp")
	}
	if search.until, err = parseLogTimeQuery(c.QueryParam("until")); err != nil {
		return nil, errors.New("Invalid until timestamp")
	}
	if !search.since.IsZero() && !search.until.IsZero() && search.since.After(search.until) {
		return nil, errors.New("since must be before until")
	}
	if limit, err := strconv.Atoi(c.QueryParam("limit")); err == nil && limit > 0 {
		search.limit = min(limit, maxLogSearchLimit)
	}
	return search, nil
}

// splitLogLine separates the optional "task | " prefix and the timestamp from the message.
func splitLogLine(line string) (time.Time, string) {
	rest := line
	if _, after, ok := strings.Cut(line, " | "); ok {
		if ts, message := splitTimestamp(after); !ts.IsZero() {
			return ts, message
		}
	}
	return splitTimestamp(rest)
}

func splitTimestamp(line string) (time.Time, string) {
	first, message, _ := strings.Cut(line, " ")
	ts, err := time.Parse(time.RFC3339Nano, first)
	if err != nil {
		return time.Time{}, line
	}
	return ts, message
}

func (l *logSearch) add(line string) {
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return
	}
	l.scanned++

	ts, message := splitLogLine(line)
	if !ts.IsZero() && ((!l.since.IsZero() && ts.Before(l.since)) || (!l.until.IsZero() && ts.After(l.until))) {
		return
	}
	if strings.IndexByte(message, 0x1b) >= 0 {
		message = ansiSequence.ReplaceAllString(message, "")
	}
	if l.pattern != nil && !l.pattern.MatchString(message) {
		return
	}
	if l.level != "" && logLevel(message) != l.level {
		return
	}

	l.matched++
	if len(l.ring) < l.limit {
		l.ring = append(l.ring, line)
		return
	}
	l.ring[l.next] = line
	l.next = (l.next + 1) % l.limit
}

func (l *logSearch) result(partial bool) logSearchResult {
	lines := make([]string, 0, len(l.ring))
	lines = append(lines, l.ring[l.next:]...)
	lines = append(lines, l.ring[:l.next]...)
	// Swarm groups lines by task, so put them back in time order.
	sort.SliceStable(lines, func(i, j int) bool {
		a, _ := splitLogLine(lines[i])
		b, _ := splitLogLine(lines[j])
		return a.Before(b)
	})
	return logSearchResult{Lines: lines, Matched: l.matched, Scanned: l.scanned, Partial: partial}
}

// runLogSearch opens a log with open, sends every line through the search and
// answers the request.
func runLogSearch(c echo.Context, search *logSearch, format func(string) string, open func(context.Context) (io.ReadCloser, bool, error)) error {
	select {
	case logSearchSlots <- struct{}{}:
		defer func() { <-logSearchSlots }()
	default:
		return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "Other log searches are still running. Try again in a moment."})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), logSearchTimeout)
	defer cancel()

	reader, multiplexed, err := open(ctx)
	if err != nil {
		return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to read logs: " + err.Error()})
	}
	defer reader.Close()

	err = readLogLines(reader, multiplexed, func(line string) {
		if format != nil {
			line = format(line)
		}
		search.add(line)
	})

	if c.Request().Context().Err() != nil {
		return nil // the browser stopped waiting
	}
	timedOut := ctx.Err() != nil
	if err != nil && !timedOut {
		return c.JSON(http.StatusBadGateway, map[string]string{"error": "Failed to read logs: " + err.Error()})
	}
	return c.JSON(http.StatusOK, search.result(timedOut))
}

// dockerLogTime formats a time for Docker's since and until parameters.
func dockerLogTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339Nano)
}

func (s *Server) handleContainerLogSearch(c echo.Context) error {
	id := c.Param("id")
	container, err := s.openContainer(c, requestClaims(c), id)
	if err != nil {
		return err
	}
	search, err := parseLogSearch(c)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return runLogSearch(c, search, nil, func(ctx context.Context) (io.ReadCloser, bool, error) {
		out, err := s.deps.Docker.ContainerLogs(ctx, id, client.ContainerLogsOptions{
			ShowStdout: true, ShowStderr: true, Timestamps: true,
			Since: dockerLogTime(search.since), Until: dockerLogTime(search.until),
		})
		return out, !container.tty(), err
	})
}

func (s *Server) handleSwarmServiceLogSearch(c echo.Context) error {
	id := c.Param("id")
	name, err := s.checkSwarmServiceAccess(c, id)
	if err != nil {
		return err
	}
	search, err := parseLogSearch(c)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	slots, shortName := s.buildSwarmTaskSlotMap(c.Request().Context(), id, name)
	format := func(line string) string { return formatSwarmLogLine(line, slots, shortName) }
	return runLogSearch(c, search, format, func(ctx context.Context) (io.ReadCloser, bool, error) {
		out, err := s.deps.Docker.ServiceLogs(ctx, id, client.ServiceLogsOptions{
			ShowStdout: true, ShowStderr: true, Timestamps: true, Details: true,
			Since: dockerLogTime(search.since),
		})
		return out, true, err
	})
}

func (s *Server) handlePodLogSearch(c echo.Context) error {
	namespace, pod := strings.TrimSpace(c.Param("namespace")), strings.TrimSpace(c.Param("pod"))
	if err := s.authorizePodAccess(requestClaims(c), namespace, pod); err != nil {
		return err
	}
	search, err := parseLogSearch(c)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return runLogSearch(c, search, nil, func(ctx context.Context) (io.ReadCloser, bool, error) {
		out, err := k8s.OpenPodLogs(ctx, s.deps.K8s, namespace, pod, c.QueryParam("container"), search.since)
		return out, false, err
	})
}
