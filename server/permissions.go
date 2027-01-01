package server

import (
	"net/http"

	"docklog/config"
	"docklog/middleware"
	"docklog/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// requestClaims returns the authenticated user. The API middleware has already
// refreshed these claims from the database for the current request.
func requestClaims(c echo.Context) *models.UserClaims {
	token, ok := c.Get("user").(*jwt.Token)
	if !ok || token == nil {
		return nil
	}
	claims, ok := token.Claims.(*models.UserClaims)
	if !ok {
		return nil
	}
	return claims
}

// canViewSystem reports whether a user may see host-level data: System
// Health, Docker storage, Swarm nodes and the DockLog instance details. The live
// figures in the page header are open to every signed-in user.
func canViewSystem(claims *models.UserClaims) bool {
	if config.AuthDisabled {
		return true
	}
	return claims != nil && (claims.IsAdmin || claims.CanViewSystem)
}

// canSeeCommands reports whether a user may see command lines, which can hold
// secrets the same way environment values do. It follows the Shell permission,
// but not ALLOW_SHELL, so admins keep them when shells are switched off.
func canSeeCommands(claims *models.UserClaims) bool {
	return config.AuthDisabled || (claims != nil && (claims.IsAdmin || claims.CanShell))
}

func requireSystemView(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !canViewSystem(requestClaims(c)) {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "System stats are not permitted for this account."})
		}
		return next(c)
	}
}

func requireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		claims := requestClaims(c)
		if !config.AuthDisabled && (claims == nil || !claims.IsAdmin) {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "Admin access required"})
		}
		return next(c)
	}
}

// actionDenied applies the two-layer action model (server env flag, then the
// user's own flag) to every listed permission. It returns the reason for the
// refusal, or "" when all of them are allowed.
func actionDenied(claims *models.UserClaims, permissions ...string) string {
	for _, permission := range permissions {
		if !middleware.ContainerActionEnvAllowed(permission) {
			return "This action is disabled on this server."
		}
		if config.AuthDisabled {
			continue
		}
		if claims == nil {
			return "This action is not permitted for this account."
		}
		if can, err := middleware.StaffHasContainerActionPermission(permission, claims.ID); err != nil || !can {
			return "This action is not permitted for this account."
		}
	}
	return ""
}

// requireAction refuses the request, with an audit entry, unless the user holds
// every listed permission.
func (s *Server) requireAction(action string, resource func(echo.Context) string, permissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := requestClaims(c)
			if reason := actionDenied(claims, permissions...); reason != "" {
				s.auditRequest(c, action, resource(c), "Forbidden", reason)
				return c.JSON(http.StatusForbidden, map[string]string{"error": reason})
			}
			return next(c)
		}
	}
}

func (s *Server) auditRequest(c echo.Context, action, resource, status, message string) {
	claims := requestClaims(c)
	userID := 0
	if claims != nil {
		userID = claims.ID
	}
	s.audit(userID, s.auditActor(claims), action, resource, status, message)
}

func containerParam(c echo.Context) string { return c.Param("id") }
