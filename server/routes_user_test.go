package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"docklog/db"
	"docklog/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func TestChangePasswordRejectsMoreThan72Bytes(t *testing.T) {
	if err := db.InitDB(filepath.Join(t.TempDir(), "docklog.db")); err != nil {
		t.Fatal(err)
	}
	old, _ := bcrypt.GenerateFromPassword([]byte("user1234"), bcrypt.MinCost)
	if _, err := db.DB.Exec(`INSERT INTO users (id, username, password, password_changed, is_active) VALUES (7, 'ana', ?, 1, 1)`, string(old)); err != nil {
		t.Fatal(err)
	}
	srv := New(Deps{})
	group := srv.echo.Group("/api", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("user", &jwt.Token{Claims: &models.UserClaims{ID: 7}})
			return next(c)
		}
	})
	srv.registerUserRoutes(group)

	for length, want := range map[int]int{73: http.StatusBadRequest, 72: http.StatusOK} {
		_, _ = db.DB.Exec(`UPDATE users SET password = ? WHERE id = 7`, string(old))
		password := strings.Repeat("a", length)
		form := url.Values{"password": {password}, "current_password": {"user1234"}}
		req := httptest.NewRequest(http.MethodPost, "/api/user/change-password", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%d bytes: status %d, want %d", length, rec.Code, want)
		}

		expected := "user1234"
		if want == http.StatusOK {
			expected = password
		}
		var stored string
		_ = db.DB.QueryRow(`SELECT password FROM users WHERE id = 7`).Scan(&stored)
		if bcrypt.CompareHashAndPassword([]byte(stored), []byte(expected)) != nil {
			t.Errorf("%d bytes: the expected password no longer works", length)
		}
	}
}
