package server

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"docklog/db"
	"docklog/middleware"
	"docklog/sso"

	"github.com/golang-jwt/jwt/v5"
)

// fakeProvider is a small OpenID Connect provider. claims are what the next
// sign-in says about the user.
type fakeProvider struct {
	*httptest.Server
	key       *rsa.PrivateKey
	claims    jwt.MapClaims
	challenge string
	nonce     string
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &fakeProvider{key: key}
	mux := http.NewServeMux()
	answer := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(value)
	}
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"issuer": p.URL, "authorization_endpoint": p.URL + "/auth", "token_endpoint": p.URL + "/token", "jwks_uri": p.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		b64 := base64.RawURLEncoding.EncodeToString
		answer(w, map[string]any{"keys": []any{map[string]string{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "k", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != p.challenge {
			http.Error(w, "wrong verifier", http.StatusBadRequest)
			return
		}
		claims := jwt.MapClaims{"iss": p.URL, "aud": "docklog", "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(), "nonce": p.nonce}
		for name, value := range p.claims {
			claims[name] = value
		}
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		token.Header["kid"] = "k"
		signed, _ := token.SignedString(key)
		answer(w, map[string]any{"access_token": "a", "token_type": "Bearer", "id_token": signed})
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

type ssoEnv struct {
	*permissionEnv
	provider *fakeProvider
	cookies  map[string]*http.Cookie
}

func newSSOEnv(t *testing.T, change func(*sso.Config)) *ssoEnv {
	setActionFlags(t, true)
	env := &ssoEnv{permissionEnv: newPermissionEnv(t), provider: newFakeProvider(t), cookies: map[string]*http.Cookie{}}
	settings := sso.Config{Issuer: env.provider.URL, ClientID: "docklog", UsernameClaim: "preferred_username", GroupsClaim: "groups"}
	change(&settings)
	middleware.ClientAccessEnabled = true
	t.Cleanup(func() { middleware.ClientAccessEnabled = false })
	env.server.echo.Use(middleware.ClientAccessMiddleware())
	env.server.registerSSORoutes(settings)
	return env
}

// open is what a browser does, cookies included.
func (e *ssoEnv) open(method, target string) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if method == http.MethodPost {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Origin", "http://example.com")
		req.Header.Set(middleware.HeaderDockLogClient, "web")
	}
	for _, cookie := range e.cookies {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.server.echo.ServeHTTP(rec, req)
	for _, cookie := range rec.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(e.cookies, cookie.Name)
		} else {
			e.cookies[cookie.Name] = cookie
		}
	}
	return rec
}

// start begins a sign-in and returns the state that the provider hands back.
func (e *ssoEnv) start() string {
	e.t.Helper()
	address, err := url.Parse(e.open(http.MethodGet, "/api/auth/oidc/login").Header().Get("Location"))
	if err != nil || address.Path != "/auth" {
		e.t.Fatalf("sign-in went to %v (%v)", address, err)
	}
	query := address.Query()
	if got := query.Get("redirect_uri"); got != "http://example.com/api/auth/oidc/callback" {
		e.t.Fatalf("redirect_uri = %q", got)
	}
	e.provider.challenge, e.provider.nonce = query.Get("code_challenge"), query.Get("nonce")
	return query.Get("state")
}

// signIn runs a whole sign-in and returns where the browser ended up.
func (e *ssoEnv) signIn(claims jwt.MapClaims) string {
	e.t.Helper()
	e.provider.claims = claims
	return e.open(http.MethodGet, "/api/auth/oidc/callback?code=c&state="+e.start()).Header().Get("Location")
}

func (e *ssoEnv) want(claims jwt.MapClaims, location string) {
	e.t.Helper()
	if got := e.signIn(claims); got != location {
		e.t.Fatalf("%v ended at %q, want %q", claims, got, location)
	}
}

func (e *ssoEnv) isAdmin(name string) (admin bool) {
	e.t.Helper()
	if err := db.DB.QueryRow(`SELECT is_admin FROM users WHERE username = ?`, name).Scan(&admin); err != nil {
		e.t.Fatal(err)
	}
	return admin
}

func TestSSOCreatesAnAccountThatSeesNothing(t *testing.T) {
	env := newSSOEnv(t, func(c *sso.Config) { c.AutoCreate = true })
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana"}, "/login?sso=done")

	rec := env.open(http.MethodPost, "/api/auth/oidc/token")
	var session struct {
		Token string `json:"access_token"`
		Admin bool   `json:"is_admin"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &session); err != nil || session.Token == "" || session.Admin {
		t.Fatalf("session: %d %s", rec.Code, rec.Body)
	}
	if rec := env.open(http.MethodPost, "/api/auth/oidc/token"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a sign-in was collected twice: %d", rec.Code)
	}
	if rec := env.do(session.Token, http.MethodGet, "/api/user/me", "", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"sso_only":true`) {
		t.Fatalf("me: %d %s", rec.Code, rec.Body)
	}
	var scope string
	var restricted bool
	if err := db.DB.QueryRow(`SELECT allowed_containers, is_restricted_access FROM users WHERE username = 'ana'`).Scan(&scope, &restricted); err != nil || scope != "" || !restricted {
		t.Fatalf("scope %q restricted %v err %v", scope, restricted, err)
	}

	// The same person under a new name keeps the account.
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana-maria"}, "/login?sso=done")
	var users int
	if _ = db.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); users != 1 {
		t.Fatalf("users = %d", users)
	}
}

func TestSSODoesNotTakeOverAccounts(t *testing.T) {
	env := newSSOEnv(t, func(c *sso.Config) { c.AutoCreate = true })
	env.addUser("admin", true, true, true, "")
	env.want(jwt.MapClaims{"sub": "evil", "preferred_username": "Admin"}, "/login?sso_error=taken")
}

func TestSSOLinksAnAccountOnlyOnce(t *testing.T) {
	env := newSSOEnv(t, func(c *sso.Config) { c.LinkByUsername, c.AdminGroup = true, "ops" })
	env.addUser("boss", true, true, true, "")
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "boss"}, "/login?sso=done")
	if !env.isAdmin("boss") {
		t.Fatal("linking took the role from an existing administrator")
	}
	env.want(jwt.MapClaims{"sub": "2", "preferred_username": "boss"}, "/login?sso_error=taken")
	env.want(jwt.MapClaims{"sub": "3", "preferred_username": "nobody"}, "/login?sso_error=account")
}

func TestSSOGroups(t *testing.T) {
	env := newSSOEnv(t, func(c *sso.Config) { c.AutoCreate, c.AdminGroup, c.AllowedGroups = true, "ops", []string{"dev"} })
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana", "groups": []string{"sales"}}, "/login?sso_error=group")
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana", "groups": []string{"ops"}}, "/login?sso=done")
	if !env.isAdmin("ana") {
		t.Fatal("a member of the admin group is not an administrator")
	}
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana", "groups": []string{"dev"}}, "/login?sso=done")
	if env.isAdmin("ana") {
		t.Fatal("leaving the admin group did not take the role")
	}
	if _, err := db.DB.Exec(`UPDATE users SET is_active = 0`); err != nil {
		t.Fatal(err)
	}
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana", "groups": []string{"dev"}}, "/login?sso_error=inactive")
}

func TestSSORefusesForgedAnswers(t *testing.T) {
	env := newSSOEnv(t, func(c *sso.Config) { c.AutoCreate = true })
	env.provider.claims = jwt.MapClaims{"sub": "1", "preferred_username": "ana"}

	callback := func(state string) string {
		return env.open(http.MethodGet, "/api/auth/oidc/callback?code=c&state="+state).Header().Get("Location")
	}
	env.start()
	if got := callback("other"); got != "/login?sso_error=expired" {
		t.Fatalf("wrong state: %q", got)
	}
	state := env.start()
	env.cookies = map[string]*http.Cookie{}
	if got := callback(state); got != "/login?sso_error=expired" {
		t.Fatalf("another browser: %q", got)
	}
	state = env.start()
	env.provider.nonce = "replayed"
	if got := callback(state); got != "/login?sso_error=expired" {
		t.Fatalf("wrong nonce: %q", got)
	}
	env.want(jwt.MapClaims{"sub": "1", "preferred_username": "ana", "aud": "other-app"}, "/login?sso_error=provider")
}

func TestSSOIgnoresUnverifiedEmail(t *testing.T) {
	env := newSSOEnv(t, func(c *sso.Config) { c.AutoCreate, c.UsernameClaim = true, "email" })
	env.want(jwt.MapClaims{"sub": "1", "email": "a@example.com", "email_verified": false}, "/login?sso_error=username")
	env.want(jwt.MapClaims{"sub": "1", "email": "a@example.com", "email_verified": true}, "/login?sso=done")
}
