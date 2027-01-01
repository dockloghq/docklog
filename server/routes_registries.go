package server

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"docklog/registries"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

// registerRegistryRoutes lets administrators save the sign-ins that pulls and
// update checks use. Each host has its own, because its Docker does the pulling.
func (s *Server) registerRegistryRoutes(r *echo.Group) {
	admin := r.Group("/admin/registries", s.adminMiddleware())

	admin.GET("", func(c echo.Context) error {
		list, err := registries.List()
		if err != nil {
			log.Printf("Saved registries: %v", err)
			return jsonError(http.StatusInternalServerError, "The registries could not be read.")
		}
		return c.JSON(http.StatusOK, map[string]any{"registries": list})
	})

	admin.POST("", func(c echo.Context) error {
		var form struct {
			Server   string `json:"server"`
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.Bind(&form); err != nil {
			return jsonError(http.StatusBadRequest, "The request could not be read.")
		}
		server, err := registries.Server(form.Server)
		if err != nil {
			return jsonError(http.StatusBadRequest, err.Error())
		}
		username := strings.TrimSpace(form.Username)
		if username == "" || form.Password == "" {
			return jsonError(http.StatusBadRequest, "Enter the user name and the password or access token.")
		}

		ctx, cancel := context.WithTimeout(c.Request().Context(), 20*time.Second)
		defer cancel()
		_, err = s.deps.Docker.RegistryLogin(ctx, client.RegistryLoginOptions{
			Username: username, Password: form.Password, ServerAddress: registries.LoginAddress(server),
		})
		if err != nil {
			s.auditRequest(c, "REGISTRY_SAVE", "Registry:"+server, "Error", "The sign-in did not work")
			if cerrdefs.IsUnauthorized(err) || strings.Contains(err.Error(), "401") || strings.Contains(strings.ToLower(err.Error()), "unauthorized") {
				return jsonError(http.StatusBadRequest, "The registry refused this user name and password.")
			}
			return jsonError(http.StatusBadGateway, "Docker could not sign in there: "+err.Error())
		}
		if err := registries.Save(server, username, form.Password); err != nil {
			log.Printf("Saved registries: %v", err)
			return jsonError(http.StatusInternalServerError, "The sign-in could not be saved.")
		}
		s.auditRequest(c, "REGISTRY_SAVE", "Registry:"+server, "Success", "Signs in as "+username)
		return c.JSON(http.StatusOK, map[string]string{"server": server})
	})

	admin.DELETE("/:server", func(c echo.Context) error {
		server := c.Param("server")
		removed, err := registries.Remove(server)
		if err != nil {
			log.Printf("Saved registries: %v", err)
			return jsonError(http.StatusInternalServerError, "The sign-in could not be removed.")
		}
		if !removed {
			return jsonError(http.StatusNotFound, "There is no sign-in for this registry.")
		}
		s.auditRequest(c, "REGISTRY_DELETE", "Registry:"+server, "Success", "Removed from DockLog")
		return c.NoContent(http.StatusNoContent)
	})
}
