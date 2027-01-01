package server

import (
	"sync"
	"time"

	"docklog/config"
	"docklog/middleware"
	"docklog/models"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

// accessCheckInterval is how often an open WebSocket checks that its user may
// still use it.
var accessCheckInterval = 5 * time.Second

type accessCheck func(*models.UserClaims) bool

// anySignedInUser is for streams that need an active session and no permission.
func anySignedInUser(*models.UserClaims) bool { return true }

// closeOnAccessLoss closes ws once the user is deactivated, signed out or no
// longer passes allowed. Two failed checks in a row are needed, so one database
// error does not end a session. The returned function stops the checks.
func closeOnAccessLoss(c echo.Context, ws *websocket.Conn, allowed accessCheck) func() {
	if config.AuthDisabled {
		return func() {}
	}

	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(accessCheckInterval)
		defer ticker.Stop()
		failures := 0
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
			}
			claims, err := middleware.AuthenticateWS(c)
			if err == nil && allowed(claims) {
				failures = 0
				continue
			}
			if failures++; failures < 2 {
				continue
			}
			message := websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "access changed")
			_ = ws.WriteControl(websocket.CloseMessage, message, time.Now().Add(time.Second))
			_ = ws.Close()
			return
		}
	}()

	var once sync.Once
	return func() { once.Do(func() { close(done) }) }
}

// canSeeResource checks a container or Swarm service name against the user's
// allowed patterns.
func canSeeResource(name string) accessCheck {
	return func(claims *models.UserClaims) bool {
		return scopeOf(claims).allows(name)
	}
}

func (s *Server) canSeePod(namespace, pod string) accessCheck {
	return func(claims *models.UserClaims) bool {
		return s.authorizePodAccess(claims, namespace, pod) == nil
	}
}

func withShell(next accessCheck) accessCheck {
	return func(claims *models.UserClaims) bool {
		return claims.CanShell && next(claims)
	}
}

// sameScope is for streams that cover many containers: when the user's scope
// changes, the client reconnects and gets the new one.
func sameScope(opened *models.UserClaims) accessCheck {
	isAdmin, restricted, allowed := opened.IsAdmin, opened.IsRestrictedAccess, opened.AllowedContainers
	return func(claims *models.UserClaims) bool {
		return claims.IsAdmin == isAdmin && claims.IsRestrictedAccess == restricted && claims.AllowedContainers == allowed
	}
}
