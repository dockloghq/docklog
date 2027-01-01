package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"docklog/db"
	"docklog/middleware"
	"docklog/totp"

	"golang.org/x/crypto/bcrypt"
)

func TestTwoFactorSignIn(t *testing.T) {
	setActionFlags(t, true)
	env := newPermissionEnv(t)
	env.server.registerAuthRoutes()
	t.Cleanup(func() { middleware.LoginRateLimit.Clear("192.0.2.1"); middleware.LoginRateLimit.Clear("2fa:1") })
	token := env.addUser("ada", false, false, false, "")
	hash, _ := bcrypt.GenerateFromPassword([]byte("right password"), bcrypt.MinCost)
	if _, err := db.DB.Exec("UPDATE users SET password = ?", string(hash)); err != nil {
		t.Fatal(err)
	}
	post := func(path string, values ...string) (*httptest.ResponseRecorder, map[string]any) {
		form := url.Values{}
		for i := 0; i < len(values); i += 2 {
			form.Set(values[i], values[i+1])
		}
		rec := env.do(token, "POST", path, "application/x-www-form-urlencoded", form.Encode())
		answer := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &answer)
		return rec, answer
	}

	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	if rec, _ := post("/api/user/two-factor", "password", "wrong", "secret", secret, "code", totp.Now(secret, time.Now())); rec.Code != http.StatusBadRequest {
		t.Errorf("wrong password: %d", rec.Code)
	}
	if rec, _ := post("/api/user/two-factor", "password", "right password", "secret", secret, "code", "000"); rec.Code != http.StatusBadRequest {
		t.Errorf("wrong code: %d", rec.Code)
	}
	code := totp.Now(secret, time.Now())
	rec, answer := post("/api/user/two-factor", "password", "right password", "secret", secret, "code", code)
	if rec.Code != http.StatusOK {
		t.Fatalf("turn on: %d %s", rec.Code, rec.Body)
	}
	codes := answer["recovery_codes"].([]any)
	var saved string
	if err := db.DB.QueryRow("SELECT totp_secret FROM users").Scan(&saved); err != nil || strings.Contains(saved, secret) || saved == "" {
		t.Errorf("saved as %q, %v", saved, err)
	}

	if rec, answer := post("/api/token", "username", "ada", "password", "right password"); rec.Code != http.StatusUnauthorized || answer["code"] != codeTwoFactor || answer["access_token"] != nil {
		t.Errorf("without a code: %d %v", rec.Code, answer)
	}
	if rec, answer := post("/api/token", "username", "ada", "password", "wrong"); rec.Code != http.StatusUnauthorized || answer["code"] != nil {
		t.Errorf("a wrong password must not tell about the second step: %d %v", rec.Code, answer)
	}
	if rec, _ := post("/api/token", "username", "ada", "password", "right password", "code", code); rec.Code != http.StatusUnauthorized {
		t.Errorf("a used code: %d", rec.Code)
	}
	recovery := strings.ToLower(codes[0].(string))
	if rec, _ := post("/api/token", "username", "ada", "password", "right password", "code", recovery); rec.Code != http.StatusOK {
		t.Errorf("recovery code: %d %s", rec.Code, rec.Body)
	}
	if rec, _ := post("/api/token", "username", "ada", "password", "right password", "code", recovery); rec.Code != http.StatusUnauthorized {
		t.Errorf("recovery code again: %d", rec.Code)
	}

	old := token
	if _, answer = post("/api/user/sign-out-everywhere"); answer["access_token"] == nil {
		t.Fatalf("sign out everywhere: %v", answer)
	}
	if rec := env.do(old, "GET", "/api/user/me", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("the old session still works: %d", rec.Code)
	}
	token = answer["access_token"].(string)
	if rec := env.do(token, "GET", "/api/user/me", "", ""); rec.Code != http.StatusOK {
		t.Errorf("this session ended too: %d", rec.Code)
	}
	if rec := env.do(token, "DELETE", "/api/admin/users/1/two-factor", "", ""); rec.Code != http.StatusForbidden {
		t.Errorf("a user may not do this for others: %d", rec.Code)
	}
	admin := env.addUser("boss", true, true, true, "")
	if rec := env.do(admin, "DELETE", "/api/admin/users/1/two-factor", "", ""); rec.Code != http.StatusNoContent {
		t.Errorf("admin: %d", rec.Code)
	}
	if rec, _ := post("/api/token", "username", "ada", "password", "right password"); rec.Code != http.StatusOK {
		t.Errorf("after turning it off: %d", rec.Code)
	}
}
