package sso

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var ErrBadState = errors.New("the sign-in was not started in this browser or took too long")

// Identity is what the provider says about the person who signed in.
type Identity struct {
	Issuer   string
	Subject  string
	Username string
	Groups   []string
}

// Provider talks to the identity provider. It looks the provider up on first
// use, so DockLog starts also while the provider is down.
type Provider struct {
	Config Config

	mu   sync.Mutex
	oidc *oidc.Provider
}

func NewProvider(config Config) *Provider { return &Provider{Config: config} }

// httpClient bounds every request to the provider.
var httpClient = &http.Client{Timeout: 15 * time.Second}

func (p *Provider) discover() (*oidc.Provider, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.oidc != nil {
		return p.oidc, nil
	}
	// The provider keeps this context to refresh its keys, so it must not be
	// the context of one request.
	found, err := oidc.NewProvider(oidc.ClientContext(context.Background(), httpClient), p.Config.Issuer)
	if err != nil {
		return nil, fmt.Errorf("look up the identity provider: %w", err)
	}
	p.oidc = found
	return found, nil
}

func (p *Provider) oauth(found *oidc.Provider, redirectURL string) *oauth2.Config {
	scopes := p.Config.Scopes
	if !slices.Contains(scopes, oidc.ScopeOpenID) {
		scopes = append([]string{oidc.ScopeOpenID}, scopes...)
	}
	return &oauth2.Config{
		ClientID:     p.Config.ClientID,
		ClientSecret: p.Config.ClientSecret,
		Endpoint:     found.Endpoint(),
		RedirectURL:  redirectURL,
		Scopes:       scopes,
	}
}

// Start returns the provider's sign-in address, and the attempt that the
// browser must bring back to Finish.
func (p *Provider) Start(redirectURL string) (address, attempt string, err error) {
	found, err := p.discover()
	if err != nil {
		return "", "", err
	}
	state, nonce, verifier := RandomToken(), RandomToken(), oauth2.GenerateVerifier()
	address = p.oauth(found, redirectURL).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	return address, strings.Join([]string{state, nonce, verifier}, "."), nil
}

// Finish checks the provider's answer and returns who signed in.
func (p *Provider) Finish(ctx context.Context, redirectURL, attempt, state, code string) (Identity, error) {
	parts := strings.Split(attempt, ".")
	if len(parts) != 3 || parts[0] == "" || subtle.ConstantTimeCompare([]byte(parts[0]), []byte(state)) != 1 {
		return Identity{}, ErrBadState
	}
	nonce, verifier := parts[1], parts[2]

	found, err := p.discover()
	if err != nil {
		return Identity{}, err
	}
	ctx = oidc.ClientContext(ctx, httpClient)
	token, err := p.oauth(found, redirectURL).Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Identity{}, fmt.Errorf("exchange the code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return Identity{}, errors.New("the provider sent no id_token")
	}
	idToken, err := found.Verifier(&oidc.Config{ClientID: p.Config.ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return Identity{}, fmt.Errorf("verify the id_token: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		return Identity{}, ErrBadState
	}

	claims := map[string]any{}
	if err := idToken.Claims(&claims); err != nil {
		return Identity{}, fmt.Errorf("read the id_token: %w", err)
	}
	// Many providers put the name or the groups only in the user info answer.
	if p.missingClaims(claims) && found.UserInfoEndpoint() != "" {
		if info, err := found.UserInfo(ctx, oauth2.StaticTokenSource(token)); err == nil && info.Subject == idToken.Subject {
			extra := map[string]any{}
			if info.Claims(&extra) == nil {
				for key, value := range extra {
					if _, set := claims[key]; !set {
						claims[key] = value
					}
				}
			}
		}
	}

	return Identity{
		Issuer:   idToken.Issuer,
		Subject:  idToken.Subject,
		Username: p.username(claims),
		Groups:   groups(claims[p.Config.GroupsClaim]),
	}, nil
}

func (p *Provider) missingClaims(claims map[string]any) bool {
	if _, ok := claims[p.Config.UsernameClaim]; !ok {
		return true
	}
	_, ok := claims[p.Config.GroupsClaim]
	return !ok && (p.Config.AdminGroup != "" || len(p.Config.AllowedGroups) > 0)
}

func (p *Provider) username(claims map[string]any) string {
	// An address that the provider did not verify could be anyone's.
	if p.Config.UsernameClaim == "email" {
		if verified, _ := claims["email_verified"].(bool); !verified {
			return ""
		}
	}
	name, _ := claims[p.Config.UsernameClaim].(string)
	return strings.TrimSpace(name)
}

func groups(claim any) []string {
	switch value := claim.(type) {
	case string:
		return []string{value}
	case []any:
		var names []string
		for _, item := range value {
			if name, ok := item.(string); ok {
				names = append(names, name)
			}
		}
		return names
	}
	return nil
}

// RandomToken returns 256 random bits that are safe in a cookie and a URL.
func RandomToken() string {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)
}
