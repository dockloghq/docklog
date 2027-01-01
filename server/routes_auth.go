package server

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"docklog/db"
	"docklog/middleware"
	"docklog/models"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) registerAuthRoutes() {
	s.echo.POST("/api/token", func(c echo.Context) error {
		ip := c.RealIP()
		if middleware.LoginRateLimit.IsLimited(ip, maxLoginFailures, loginFailureWindow) {
			return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "Too many login attempts. Try again later."})
		}

		username := strings.TrimSpace(c.FormValue("username"))
		password := c.FormValue("password")

		var id int
		var hashedPassword string
		err := db.DB.QueryRow(`SELECT id, password FROM users WHERE lower(username) = lower(?) LIMIT 1`, username).Scan(&id, &hashedPassword)
		if err != nil || bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) != nil {
			s.auditFailedSignIn(id, ip, middleware.LoginRateLimit.RecordFailure(ip))
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
		}

		method, done, err := s.secondStep(c, id)
		if !done {
			return err
		}
		middleware.LoginRateLimit.Clear(ip)
		return s.issueSession(c, id, method)
	})

	s.echo.POST("/api/token/refresh", func(c echo.Context) error {
		refreshToken := strings.TrimSpace(c.FormValue("refresh_token"))
		if refreshToken == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Missing refresh token"})
		}

		claims, err := middleware.ValidateRefreshToken(refreshToken)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid refresh token"})
		}

		var passwordChanged bool
		if err := db.DB.QueryRow(
			"SELECT password_changed FROM users WHERE id = ?",
			claims.ID,
		).Scan(&passwordChanged); err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "User verification failed"})
		}

		accessToken, newRefreshToken, err := middleware.IssueTokenPair(claims)
		if err != nil {
			return err
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"access_token":     accessToken,
			"refresh_token":    newRefreshToken,
			"is_admin":         claims.IsAdmin,
			"password_changed": passwordChanged,
		})
	})
}

const (
	maxLoginFailures   = 10
	loginFailureWindow = 15 * time.Minute
)

// auditFailedSignIn records a refused password. It never stores a name that is
// no account, because people type passwords into the wrong field.
func (s *Server) auditFailedSignIn(userID int, ip string, failures int) {
	name := "unknown"
	if userID != 0 {
		name = s.auditActor(&models.UserClaims{ID: userID})
	}
	message := "Wrong user name or password, from " + ip
	if failures >= maxLoginFailures {
		message += fmt.Sprintf(". This address is now blocked for up to %d minutes", int(loginFailureWindow.Minutes()))
	}
	s.audit(userID, name, "sign_in", "account", "Forbidden", message)
}

// issueSession answers a finished sign-in with the user's tokens. method says
// how the user proved who they are.
func (s *Server) issueSession(c echo.Context, userID int, method string) error {
	claims := &models.UserClaims{ID: userID, IsActive: true}
	var active, passwordChanged bool
	if err := db.DB.QueryRow(
		`SELECT is_active, password_changed, COALESCE(password_version, 1) FROM users WHERE id = ?`, userID,
	).Scan(&active, &passwordChanged, &claims.PasswordVersion); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
	}
	actor := s.auditActor(&models.UserClaims{ID: userID})
	if !active {
		s.audit(userID, actor, "sign_in", "account", "Forbidden", "The account is turned off, from "+c.RealIP())
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Account deactivated. Please contact administrator."})
	}
	if err := middleware.RefreshClaimsFromDB(claims); err != nil {
		return err
	}

	accessToken, refreshToken, err := middleware.IssueTokenPair(claims)
	if err != nil {
		return err
	}
	s.audit(userID, actor, "sign_in", "account", "Success", "Signed in with "+method+", from "+c.RealIP())
	return c.JSON(http.StatusOK, map[string]interface{}{
		"access_token":     accessToken,
		"refresh_token":    refreshToken,
		"is_admin":         claims.IsAdmin,
		"password_changed": passwordChanged,
	})
}
