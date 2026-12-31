package server

import (
	"context"
	"net/http"
	"time"

	"docklog/cli"
	"docklog/config"
	"docklog/db"
	"docklog/middleware"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

func (s *Server) registerPublicRoutes() {
	s.echo.GET("/healthz", s.health)

	s.echo.GET("/api/config", func(c echo.Context) error {
		swarmActive, dockerAvailable := false, false
		if config.DockerEnabled() && s.deps.Docker != nil {
			active, _, _, _, err := s.checkSwarmActive(c.Request().Context())
			swarmActive, dockerAvailable = active, err == nil
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"version":          cli.Version,
			"auth_disabled":    config.AuthDisabled,
			"allow_start":      config.CanStart,
			"allow_stop":       config.CanStop,
			"allow_restart":    config.CanRestart,
			"allow_delete":     config.CanDelete,
			"allow_shell":      config.AllowShell,
			"runtime_mode":     config.RuntimeMode,
			"swarm_active":     swarmActive,
			"docker_available": dockerAvailable,
			"k8s_namespaces":   config.K8sNamespaces,
			"k8s_default_ns":   config.DefaultK8sNamespace(),
			"k8s_context":      config.K8sContext,
			"k8s_available":    config.K8sAvailable,
			"k8s_error":        config.K8sConfigError,
			"client_access":    middleware.ClientAccessConfig(),
		})
	})
}

// health answers Docker and uptime monitors, so it needs no sign-in and gives
// no details. Losing Docker does not make DockLog itself unhealthy: a restart
// would not bring Docker back.
func (s *Server) health(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	docker := "disabled"
	if config.DockerEnabled() {
		docker = "unavailable"
		if s.deps.Docker != nil {
			pingCtx, cancelPing := context.WithTimeout(ctx, time.Second)
			defer cancelPing()
			if _, err := s.deps.Docker.Ping(pingCtx, client.PingOptions{}); err == nil {
				docker = "ok"
			}
		}
	}

	var users int
	if err := db.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "error", "database": "unavailable", "docker": docker})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok", "database": "ok", "docker": docker})
}
