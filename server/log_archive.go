package server

import (
	"context"
	"io"
	"log"
	"net/http"
	"path/filepath"

	"docklog/config"
	"docklog/db"
	"docklog/logarchive"

	"github.com/labstack/echo/v4"
)

// startLogArchive saves container logs when LOG_ARCHIVE is on.
func (s *Server) startLogArchive() {
	path := db.ServerPath(config.AuthDisabled)
	if path == ":memory:" {
		path = db.DefaultPath()
	}
	store, err := logarchive.FromEnv(filepath.Dir(path))
	if err != nil {
		log.Printf("Saved logs are off: %v", err)
		return
	}
	if store == nil {
		return
	}
	s.logArchive = store
	logarchive.Start(context.Background(), s.deps.Docker, store)
	days, megabytes := store.Limits()
	log.Printf("Container logs are saved for %d days, up to %d MB", days, megabytes)
}

func (s *Server) registerLogArchiveRoutes(r *echo.Group) {
	r.GET("/log-archive", s.handleLogArchiveList)
	r.GET("/log-archive/:id/logs/search", s.handleLogArchiveSearch)
	r.GET("/log-archive/:id/logs/download", s.handleLogArchiveDownload)
}

func (s *Server) handleLogArchiveList(c echo.Context) error {
	if s.logArchive == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{"enabled": false, "containers": []logarchive.Meta{}})
	}
	visible := scopeOf(requestClaims(c))
	found := []logarchive.Meta{}
	for _, meta := range s.logArchive.Removed() {
		if visible.allows(meta.Name) {
			found = append(found, meta)
		}
	}
	days, megabytes := s.logArchive.Limits()
	return c.JSON(http.StatusOK, map[string]interface{}{"enabled": true, "days": days, "max_mb": megabytes, "containers": found})
}

// handleLogArchiveSearch searches a saved log. Without a filter it returns the newest lines.
func (s *Server) handleLogArchiveSearch(c echo.Context) error {
	meta, err := s.openArchive(c)
	if err != nil {
		return err
	}
	search, err := parseLogFilter(c)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return runLogSearch(c, search, nil, func(context.Context) (io.ReadCloser, bool, error) {
		reader, err := s.logArchive.Open(meta.ID)
		return reader, false, err
	})
}

func (s *Server) handleLogArchiveDownload(c echo.Context) error {
	meta, err := s.openArchive(c)
	if err != nil {
		return err
	}
	reader, err := s.logArchive.Open(meta.ID)
	if err != nil {
		return err
	}
	defer reader.Close()
	s.auditRequest(c, "DOWNLOAD_LOGS", meta.Name, "Success", "Saved log of a removed container exported")
	c.Response().Header().Set(echo.HeaderContentDisposition, "attachment; filename="+meta.ID[:12]+"_saved.log")
	return c.Stream(http.StatusOK, "text/plain; charset=utf-8", reader)
}
