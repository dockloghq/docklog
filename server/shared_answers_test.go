package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/api/types/swarm"
)

// Shared answers know no users, so each request must filter them by itself.
func TestSharedSwarmAnswersKeepUsersApart(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	admin := env.addUser("admin", true, true, true, "")
	limited := env.addUser("limited", false, false, false, "web")
	for range 2 {
		for _, path := range []string{"/api/swarm/services", "/api/swarm/tasks"} {
			if body := env.do(admin, http.MethodGet, path, "", "").Body.String(); !strings.Contains(body, "secret-db") {
				t.Errorf("admin, %s: %s", path, body)
			}
			if body := env.do(limited, http.MethodGet, path, "", "").Body.String(); strings.Contains(body, "secret-db") || !strings.Contains(body, "web") {
				t.Errorf("limited user, %s: %s", path, body)
			}
		}
	}
}

func TestAChangeDropsSharedAnswersBeforeItIsAnswered(t *testing.T) {
	s := New(Deps{})
	fetched := 0
	ask := func() {
		_, _ = s.swarm.tasks.Get(t.Context(), "", func(context.Context) ([]swarm.Task, error) { fetched++; return nil, nil })
	}
	run := func(method string, handler echo.HandlerFunc) {
		c := echo.New().NewContext(httptest.NewRequest(method, "/", nil), httptest.NewRecorder())
		if err := s.freshAfterChanges(handler)(c); err != nil {
			t.Fatal(err)
		}
	}

	ask()
	run(http.MethodGet, func(c echo.Context) error { return c.NoContent(http.StatusOK) })
	ask()
	if fetched != 1 {
		t.Fatalf("reading dropped the answers: fetched %d times", fetched)
	}
	run(http.MethodPost, func(c echo.Context) error {
		err := c.NoContent(http.StatusOK)
		ask() // as another request that comes right after the answer
		return err
	})
	if fetched != 2 {
		t.Fatalf("after the answer: fetched %d times, want 2", fetched)
	}
	ask()
	if fetched != 3 {
		t.Fatalf("after the work: fetched %d times, want 3", fetched)
	}
}
