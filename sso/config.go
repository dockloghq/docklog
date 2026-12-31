// Package sso signs users in through an OpenID Connect provider.
package sso

import (
	"os"
	"strings"
)

// Config is read from the OIDC_* environment variables.
type Config struct {
	Issuer         string
	ClientID       string
	ClientSecret   string
	RedirectURL    string
	Scopes         []string
	UsernameClaim  string
	GroupsClaim    string
	AllowedGroups  []string
	AdminGroup     string
	ButtonLabel    string
	AutoCreate     bool
	LinkByUsername bool
}

func FromEnv() Config {
	return Config{
		Issuer:         env("OIDC_ISSUER_URL", ""),
		ClientID:       env("OIDC_CLIENT_ID", ""),
		ClientSecret:   env("OIDC_CLIENT_SECRET", ""),
		RedirectURL:    env("OIDC_REDIRECT_URL", ""),
		Scopes:         strings.Fields(env("OIDC_SCOPES", "openid profile email")),
		UsernameClaim:  env("OIDC_USERNAME_CLAIM", "preferred_username"),
		GroupsClaim:    env("OIDC_GROUPS_CLAIM", "groups"),
		AllowedGroups:  list(env("OIDC_ALLOWED_GROUPS", "")),
		AdminGroup:     env("OIDC_ADMIN_GROUP", ""),
		ButtonLabel:    env("OIDC_BUTTON_LABEL", "Sign in with SSO"),
		AutoCreate:     os.Getenv("OIDC_AUTO_CREATE") == "true",
		LinkByUsername: os.Getenv("OIDC_LINK_BY_USERNAME") == "true",
	}
}

func (c Config) Enabled() bool { return c.Issuer != "" && c.ClientID != "" }

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func list(raw string) []string {
	var values []string
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			values = append(values, part)
		}
	}
	return values
}
