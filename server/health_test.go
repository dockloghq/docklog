package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"docklog/db"

	"github.com/labstack/echo/v4"
)

func TestHealthFollowsTheDatabase(t *testing.T) {
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	s := &Server{echo: echo.New()}
	s.registerPublicRoutes()
	status := func() int {
		rec := httptest.NewRecorder()
		s.echo.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		return rec.Code
	}
	// There is no Docker client here, which must not count as unhealthy.
	if got := status(); got != http.StatusOK {
		t.Errorf("status = %d, want 200", got)
	}
	db.DB.Close()
	if got := status(); got != http.StatusServiceUnavailable {
		t.Errorf("status without a database = %d, want 503", got)
	}
}
