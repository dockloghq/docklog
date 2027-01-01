package server

import (
	"cmp"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"

	"docklog/containers"
	"docklog/dockerutil"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

// logSearchWorkers is how many logs one search reads at a time.
const logSearchWorkers = 4

type foundLine struct {
	Container string `json:"container"`
	Line      string `json:"line"`
}

type containersSearchResult struct {
	Lines   []foundLine    `json:"lines"` // newest matches, oldest first
	Matched int            `json:"matched"`
	Scanned int            `json:"scanned"`
	Partial bool           `json:"partial"`
	Counts  map[string]int `json:"counts"` // matches by container
	Failed  []string       `json:"failed"` // containers whose log could not be read
}

// handleContainersLogSearch searches the logs of several containers, or of all
// that the user may see.
func (s *Server) handleContainersLogSearch(c echo.Context) error {
	first, err := parseLogSearch(c)
	if err != nil {
		return jsonError(http.StatusBadRequest, err.Error())
	}
	wanted := c.QueryParams()["container"]
	list, err := s.deps.Docker.ContainerList(c.Request().Context(), client.ContainerListOptions{All: true})
	if err != nil {
		log.Printf("Could not list containers: %v", err)
		return jsonError(http.StatusServiceUnavailable, dockerNoAnswer)
	}
	type source struct{ id, name string }
	var sources []source
	visible := scopeOf(requestClaims(c))
	for _, item := range list.Items {
		if len(item.Names) == 0 {
			continue
		}
		name := strings.TrimPrefix(item.Names[0], "/")
		if containers.IsExcludedContainer(name, item.Image) || !visible.allows(name) {
			continue
		}
		if len(wanted) == 0 || slices.Contains(wanted, name) {
			sources = append(sources, source{item.ID, name})
		}
	}

	select {
	case logSearchSlots <- struct{}{}:
		defer func() { <-logSearchSlots }()
	default:
		return jsonError(http.StatusTooManyRequests, "Other log searches are still running. Try again in a moment.")
	}
	ctx, cancel := context.WithTimeout(c.Request().Context(), logSearchTimeout)
	defer cancel()

	answer := containersSearchResult{Lines: []foundLine{}, Counts: map[string]int{}, Failed: []string{}}
	var mu sync.Mutex
	var wait sync.WaitGroup
	todo := make(chan source)
	for range min(logSearchWorkers, len(sources)) {
		wait.Go(func() {
			for src := range todo {
				search := *first
				err := s.searchContainerLog(ctx, src.id, &search)
				result := search.result(false)
				mu.Lock()
				if err != nil && ctx.Err() == nil {
					log.Printf("Log search in %s: %v", src.name, err)
					answer.Failed = append(answer.Failed, src.name)
				}
				answer.Scanned += result.Scanned
				answer.Matched += result.Matched
				if result.Matched > 0 {
					answer.Counts[src.name] = result.Matched
				}
				for _, line := range result.Lines {
					answer.Lines = append(answer.Lines, foundLine{src.name, line})
				}
				answer.Lines = newestLines(answer.Lines, first.limit)
				mu.Unlock()
			}
		})
	}
	for _, src := range sources {
		todo <- src
	}
	close(todo)
	wait.Wait()

	if c.Request().Context().Err() != nil {
		return nil // the browser stopped waiting
	}
	answer.Partial = ctx.Err() != nil
	slices.Sort(answer.Failed)
	return c.JSON(http.StatusOK, answer)
}

// newestLines sorts lines by time and keeps the last ones.
func newestLines(lines []foundLine, limit int) []foundLine {
	slices.SortStableFunc(lines, func(a, b foundLine) int {
		x, _ := splitLogLine(a.Line)
		y, _ := splitLogLine(b.Line)
		return cmp.Or(x.Compare(y), strings.Compare(a.Container, b.Container))
	})
	return lines[max(0, len(lines)-limit):]
}

func (s *Server) searchContainerLog(ctx context.Context, id string, search *logSearch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	found, err := s.deps.Docker.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return err
	}
	out, err := s.deps.Docker.ContainerLogs(ctx, id, client.ContainerLogsOptions{
		ShowStdout: true, ShowStderr: true, Timestamps: true,
		Since: dockerLogTime(search.since), Until: dockerLogTime(search.until),
	})
	if err != nil {
		return err
	}
	defer out.Close()
	multiplexed := found.Container.Config == nil || !found.Container.Config.Tty
	return readLogLines(out, multiplexed, search.add)
}

// readLogLines calls emit for every line of a log.
func readLogLines(reader io.Reader, multiplexed bool, emit func(string)) error {
	lines := &dockerutil.LineSplitter{Emit: emit}
	defer lines.Flush()
	var err error
	if multiplexed {
		err = dockerutil.StreamLogs(reader, false, func(payload []byte) error {
			_, writeErr := lines.Write(payload)
			return writeErr
		})
	} else {
		_, err = io.Copy(lines, reader)
	}
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}
