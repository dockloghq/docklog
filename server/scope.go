package server

import (
	"net/http"
	"strings"

	"docklog/access"
	"docklog/config"
	"docklog/containers"
	"docklog/logarchive"
	"docklog/models"

	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
)

const accessDenied = "Access Denied"

// scope says which containers, services and pods a user may see. Every route
// must decide through it; TestEveryResourceRouteChecksTheUsersScope checks them.
type scope struct {
	all      bool
	patterns []string
}

// scopeOf reads the user's scope. claims must come from requestClaims or
// AuthenticateWS, which refresh them from the database.
func scopeOf(claims *models.UserClaims) scope {
	switch {
	case config.AuthDisabled:
		return scope{all: true}
	case claims == nil:
		return scope{}
	case claims.IsAdmin:
		return scope{all: true}
	default:
		return scope{patterns: access.GetAuthorizedPatterns(claims.ID)}
	}
}

// allows reports whether the user may see a resource known by any of names.
func (s scope) allows(names ...string) bool {
	return s.all || access.MatchesAnyPattern(s.patterns, names...)
}

// allowsIn is allows for a resource inside a Kubernetes namespace.
func (s scope) allowsIn(namespace, name string) bool {
	return s.all || access.ResourceAllowed(s.patterns, namespace, name)
}

func (s scope) allowsNamespace(namespace string) bool {
	return s.all || access.NamespaceVisible(s.patterns, namespace)
}

// target is a container that the current user may see.
type target struct {
	client.ContainerInspectResult
	Name  string
	Image string
}

func (t target) tty() bool {
	return t.Container.Config != nil && t.Container.Config.Tty
}

// ids returns the full and the short container id.
func (t target) ids(requested string) (string, string) {
	id := t.Container.ID
	if id == "" {
		id = requested
	}
	return id, id[:min(12, len(id))]
}

// openContainer inspects a container and checks that the user may see it.
// On refusal it returns an error that Echo sends as JSON.
func (s *Server) openContainer(c echo.Context, claims *models.UserClaims, id string) (target, error) {
	if s.deps.Docker == nil {
		return target{}, jsonError(http.StatusServiceUnavailable, dockerNoAnswer)
	}
	result, err := s.deps.Docker.ContainerInspect(c.Request().Context(), id, client.ContainerInspectOptions{})
	if err != nil {
		if client.IsErrConnectionFailed(err) {
			return target{}, jsonError(http.StatusServiceUnavailable, dockerNoAnswer)
		}
		return target{}, jsonError(http.StatusNotFound, "Container not found")
	}
	found := target{ContainerInspectResult: result, Name: strings.TrimPrefix(result.Container.Name, "/")}
	if result.Container.Config != nil {
		found.Image = result.Container.Config.Image
	}
	if containers.IsExcludedContainer(found.Name, found.Image) {
		return target{}, jsonError(http.StatusNotFound, "Container not found")
	}
	if !scopeOf(claims).allows(found.Name) {
		return found, jsonError(http.StatusForbidden, accessDenied)
	}
	return found, nil
}

// openForAction is openContainer for changes: a refusal is written to the audit log.
func (s *Server) openForAction(c echo.Context, action, id string) (target, error) {
	found, err := s.openContainer(c, requestClaims(c), id)
	if httpErr, ok := err.(*echo.HTTPError); ok && httpErr.Code == http.StatusForbidden {
		s.auditRequest(c, action, found.Name, "Forbidden", "Container access denied")
	}
	return found, err
}

// openArchive finds the saved log of a removed container that the user may see.
func (s *Server) openArchive(c echo.Context) (logarchive.Meta, error) {
	if s.logArchive == nil {
		return logarchive.Meta{}, jsonError(http.StatusNotFound, "Saved logs are turned off.")
	}
	meta, err := s.logArchive.Get(c.Param("id"))
	if err != nil {
		return meta, jsonError(http.StatusNotFound, "There is no saved log for this container.")
	}
	if !scopeOf(requestClaims(c)).allows(meta.Name) {
		return meta, jsonError(http.StatusForbidden, accessDenied)
	}
	return meta, nil
}

const dockerNoAnswer = "Docker is not answering. Check that it is running on this server."

func jsonError(status int, message string) error {
	return echo.NewHTTPError(status, map[string]string{"error": message})
}
