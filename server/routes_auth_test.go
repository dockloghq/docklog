package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"docklog/db"

	"golang.org/x/crypto/bcrypt"
)

func TestLoginUsernameCaseInsensitive(t *testing.T) {
	if err := db.InitDB(":memory:"); err != nil {
		t.Fatalf("init db: %v", err)
	}

	h, err := bcrypt.GenerateFromPassword([]byte("user1234"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, err := db.DB.Exec(
		`INSERT INTO users (username, password, is_admin, password_changed, is_active) VALUES (?, ?, 0, 1, 1)`,
		"User", string(h),
	); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	srv := New(Deps{})
	srv.registerAuthRoutes()

	form := url.Values{}
	form.Set("username", "user")
	form.Set("password", "user1234")

	req := httptest.NewRequest(http.MethodPost, "/api/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	srv.echo.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSignInsAreAudited(t *testing.T) {
	if err := db.InitDB(":memory:"); err != nil {
		t.Fatal(err)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("user1234"), bcrypt.MinCost)
	if _, err := db.DB.Exec(
		`INSERT INTO users (username, password, is_admin, password_changed, is_active) VALUES ('ana', ?, 0, 1, 1)`, string(hash),
	); err != nil {
		t.Fatal(err)
	}
	var got []string
	srv := New(Deps{AuditLogger: func(_ int, username, action, _, status, message string) {
		got = append(got, username+" "+action+" "+status)
		if strings.Contains(message, "hunter2") {
			t.Errorf("the audit log contains what was typed: %q", message)
		}
	}})
	srv.registerAuthRoutes()
	for _, try := range [][2]string{{"ana", "wrong"}, {"hunter2", "x"}, {"ana", "user1234"}} {
		form := url.Values{"username": {try[0]}, "password": {try[1]}}
		req := httptest.NewRequest(http.MethodPost, "/api/token", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = "192.0.2.77:1"
		srv.echo.ServeHTTP(httptest.NewRecorder(), req)
	}
	want := "ana sign_in Forbidden|unknown sign_in Forbidden|ana sign_in Success"
	if strings.Join(got, "|") != want {
		t.Fatalf("audit = %q, want %q", strings.Join(got, "|"), want)
	}
}
