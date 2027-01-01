package server

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"docklog/config"
	"docklog/middleware"
	"docklog/sso"

	"github.com/labstack/echo/v4"
)

const (
	ssoAttemptCookie = "docklog_sso_attempt"
	ssoSessionCookie = "docklog_sso_session"
	ssoAttemptTTL    = 10 * time.Minute
	ssoSessionTTL    = time.Minute
)

// ssoSessions holds finished sign-ins until the sign-in page collects the
// token. The token itself never appears in an address or a cookie.
type ssoSessions struct {
	mu      sync.Mutex
	pending map[string]ssoSession
}

type ssoSession struct {
	userID  int
	expires time.Time
}

func (s *ssoSessions) add(userID int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for key, session := range s.pending {
		if now.After(session.expires) {
			delete(s.pending, key)
		}
	}
	if s.pending == nil {
		s.pending = map[string]ssoSession{}
	}
	key := sso.RandomToken()
	s.pending[key] = ssoSession{userID: userID, expires: now.Add(ssoSessionTTL)}
	return key
}

// take returns the user of a sign-in once.
func (s *ssoSessions) take(key string) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.pending[key]
	delete(s.pending, key)
	return session.userID, ok && time.Now().Before(session.expires)
}

func (s *Server) registerSSORoutes(settings sso.Config) {
	enabled := settings.Enabled() && !config.AuthDisabled

	s.echo.GET("/api/auth/oidc", func(c echo.Context) error {
		answer := map[string]any{"enabled": enabled}
		if enabled {
			answer["label"] = settings.ButtonLabel
		}
		return c.JSON(http.StatusOK, answer)
	})
	if !enabled {
		return
	}

	provider := sso.NewProvider(settings)
	sessions := &ssoSessions{}

	redirectURL := func(c echo.Context) string {
		if settings.RedirectURL != "" {
			return settings.RedirectURL
		}
		return middleware.SameOriginURL(c.Request()) + middleware.SSOCallbackPath
	}

	s.echo.GET(middleware.SSOLoginPath, func(c echo.Context) error {
		address, attempt, err := provider.Start(redirectURL(c))
		if err != nil {
			log.Printf("SSO: %v", err)
			return c.Redirect(http.StatusFound, "/login?sso_error=provider")
		}
		setSSOCookie(c, ssoAttemptCookie, attempt, ssoAttemptTTL, redirectURL(c))
		return c.Redirect(http.StatusFound, address)
	})

	s.echo.GET(middleware.SSOCallbackPath, func(c echo.Context) error {
		refuse := func(code string) error {
			return c.Redirect(http.StatusFound, "/login?sso_error="+url.QueryEscape(code))
		}
		attempt := takeSSOCookie(c, ssoAttemptCookie, redirectURL(c))
		if reason := c.QueryParam("error"); reason != "" {
			log.Printf("SSO: the provider refused the sign-in: %q %q", reason, c.QueryParam("error_description"))
			return refuse("refused")
		}

		identity, err := provider.Finish(c.Request().Context(), redirectURL(c), attempt, c.QueryParam("state"), c.QueryParam("code"))
		if errors.Is(err, sso.ErrBadState) {
			return refuse("expired")
		}
		if err != nil {
			log.Printf("SSO: %v", err)
			return refuse("provider")
		}

		userID, err := settings.Account(identity)
		var refusal sso.Refusal
		if errors.As(err, &refusal) {
			log.Printf("SSO: refused %q (subject %q): %s", identity.Username, identity.Subject, refusal)
			s.audit(0, identity.Username, "sign_in", "account", "Forbidden", "Single sign-on refused ("+string(refusal)+"), from "+c.RealIP())
			return refuse(string(refusal))
		}
		if err != nil {
			log.Printf("SSO: %v", err)
			return refuse("server")
		}
		setSSOCookie(c, ssoSessionCookie, sessions.add(userID), ssoSessionTTL, redirectURL(c))
		return c.Redirect(http.StatusFound, "/login?sso=done")
	})

	s.echo.POST("/api/auth/oidc/token", func(c echo.Context) error {
		userID, ok := sessions.take(takeSSOCookie(c, ssoSessionCookie, redirectURL(c)))
		if !ok {
			return jsonError(http.StatusUnauthorized, "The sign-in took too long. Please try again.")
		}
		return s.issueSession(c, userID, "single sign-on")
	})
}

func setSSOCookie(c echo.Context, name, value string, ttl time.Duration, callback string) {
	parsed, err := url.Parse(callback)
	c.SetCookie(&http.Cookie{
		Name: name, Value: value, Path: "/api/auth/oidc", MaxAge: int(ttl.Seconds()),
		HttpOnly: true, Secure: err == nil && parsed.Scheme == "https",
		// Lax, because the provider sends the browser back from another site.
		SameSite: http.SameSiteLaxMode,
	})
}

// takeSSOCookie reads a cookie and deletes it.
func takeSSOCookie(c echo.Context, name, callback string) string {
	cookie, err := c.Cookie(name)
	setSSOCookie(c, name, "", -time.Second, callback)
	if err != nil {
		return ""
	}
	return cookie.Value
}
