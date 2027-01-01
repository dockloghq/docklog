package server

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"docklog/apitokens"
	"docklog/config"
	"docklog/db"
	"docklog/middleware"
	"docklog/models"

	"github.com/labstack/echo/v4"
)

const (
	tokenTypeAPI         = "api"
	tokenTypeAPIReadOnly = "api-read-only"
	maxAPITokens         = 50
)

// notForTokens lists what could give whoever has a token more, or more lasting,
// access than the token itself.
var notForTokens = []string{"/api/user/", "/api/admin/users", "/api/admin/hosts", "/api/admin/backup"}

// parseBearer reads a session token or an API token.
func parseBearer(text string) (*models.UserClaims, error) {
	if !apitokens.Is(text) {
		return middleware.ParseToken(text)
	}
	id, readOnly, err := apitokens.Check(text, time.Now())
	if err != nil {
		return nil, err
	}
	claims := &models.UserClaims{ID: id, TokenType: tokenTypeAPI}
	if readOnly {
		claims.TokenType = tokenTypeAPIReadOnly
	}
	// An API token does not depend on the password.
	err = db.DB.QueryRow("SELECT COALESCE(password_version, 1) FROM users WHERE id = ?", id).Scan(&claims.PasswordVersion)
	return claims, err
}

// tokenMayDo says why an API token may not make a request, or returns "".
func tokenMayDo(claims *models.UserClaims, method, path string) string {
	if claims.TokenType != tokenTypeAPI && claims.TokenType != tokenTypeAPIReadOnly {
		return ""
	}
	reads := method == http.MethodGet || method == http.MethodHead
	if claims.TokenType == tokenTypeAPIReadOnly && !reads {
		return "This API token may only read."
	}
	if !reads || path == "/api/user/tokens" {
		for _, prefix := range notForTokens {
			if strings.HasPrefix(path, prefix) {
				return "API tokens cannot do this. Sign in instead."
			}
		}
	}
	return ""
}

func (s *Server) registerTokenRoutes(r *echo.Group) {
	tokens := r.Group("/user/tokens", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if config.AuthDisabled {
				return jsonError(http.StatusForbidden, "Sign-in is turned off, so the API needs no token.")
			}
			return next(c)
		}
	})

	tokens.GET("", func(c echo.Context) error {
		list, err := apitokens.List(requestClaims(c).ID)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"tokens": list})
	})

	tokens.POST("", func(c echo.Context) error {
		user := requestClaims(c)
		name := strings.TrimSpace(c.FormValue("name"))
		if name == "" || utf8.RuneCountInString(name) > 60 {
			return jsonError(http.StatusBadRequest, "Enter a name with at most 60 characters.")
		}
		days, err := strconv.Atoi(c.FormValue("days"))
		if err != nil || days < 0 || days > 3650 {
			return jsonError(http.StatusBadRequest, "Choose how long the token is valid.")
		}
		if err := confirmPassword(c, true); err != nil {
			return err
		}
		list, err := apitokens.List(user.ID)
		if err != nil {
			return err
		}
		if len(list) >= maxAPITokens {
			return jsonError(http.StatusBadRequest, "You have too many tokens. Delete one first.")
		}
		var expires time.Time
		if days > 0 {
			expires = time.Now().AddDate(0, 0, days)
		}
		readOnly := c.FormValue("read_only") != "false"
		text, err := apitokens.Create(user.ID, name, readOnly, expires)
		if err != nil {
			return err
		}
		rights := "full access"
		if readOnly {
			rights = "read only"
		}
		s.auditRequest(c, "API_TOKEN_CREATE", "Token:"+name, "Success", "Created an API token ("+rights+")")
		return c.JSON(http.StatusCreated, map[string]string{"token": text})
	})

	tokens.DELETE("/:id", func(c echo.Context) error {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			return jsonError(http.StatusNotFound, "There is no such token.")
		}
		name, err := apitokens.Delete(requestClaims(c).ID, id)
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(http.StatusNotFound, "There is no such token.")
		}
		if err != nil {
			return err
		}
		s.auditRequest(c, "API_TOKEN_DELETE", "Token:"+name, "Success", "Deleted an API token")
		return c.NoContent(http.StatusNoContent)
	})
}
