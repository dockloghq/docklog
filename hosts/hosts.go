// Package hosts lets one DockLog show the containers of others. The main
// DockLog keeps the users and forwards their requests; every other host runs
// its own DockLog as an agent, which still applies its own ALLOW_* settings.
package hosts

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"docklog/models"

	"github.com/golang-jwt/jwt/v5"
)

const (
	audience = "docklog-agent"
	// TokenType marks a token that the main DockLog signed for an agent.
	TokenType = "host"
	tokenTTL  = time.Minute
	// clockSkew is how far the clocks of two hosts may differ.
	clockSkew       = time.Minute
	minSecretLength = 32
)

// Host is another DockLog that this one can show.
type Host struct {
	Name   string
	URL    *url.URL
	secret []byte
}

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$`)

// LocalName is what this DockLog calls the host it runs on.
func LocalName() string {
	if name := strings.TrimSpace(os.Getenv("DOCKLOG_HOST_NAME")); validName.MatchString(name) {
		return name
	}
	return "local"
}

// FromEnv reads DOCKLOG_HOSTS, written as "name=address,name=address".
func FromEnv() ([]Host, error) {
	var found []Host
	seen := map[string]bool{strings.ToLower(LocalName()): true}
	for _, entry := range strings.Split(os.Getenv("DOCKLOG_HOSTS"), ",") {
		if entry = strings.TrimSpace(entry); entry == "" {
			continue
		}
		name, address, ok := strings.Cut(entry, "=")
		name = strings.TrimSpace(name)
		if !ok || !validName.MatchString(name) {
			return nil, fmt.Errorf("DOCKLOG_HOSTS: %q must look like name=https://address", entry)
		}
		if seen[strings.ToLower(name)] {
			return nil, fmt.Errorf("DOCKLOG_HOSTS: the name %q is used twice", name)
		}
		seen[strings.ToLower(name)] = true

		target, err := parseAddress(address)
		if err != nil {
			return nil, fmt.Errorf("DOCKLOG_HOSTS: the address of %q must start with http:// or https://", name)
		}

		variable := "DOCKLOG_HOSTS_SECRET_" + strings.ToUpper(strings.NewReplacer("-", "_", ".", "_").Replace(name))
		secret := os.Getenv(variable)
		if secret == "" {
			variable, secret = "DOCKLOG_HOSTS_SECRET", os.Getenv("DOCKLOG_HOSTS_SECRET")
		}
		if len(secret) < minSecretLength {
			return nil, fmt.Errorf("%s must have at least %d characters", variable, minSecretLength)
		}
		found = append(found, Host{Name: name, URL: target, secret: []byte(secret)})
	}
	return found, nil
}

func parseAddress(address string) (*url.URL, error) {
	target, err := url.Parse(strings.TrimSpace(address))
	if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return nil, errors.New("The address must start with http:// or https://, such as http://10.0.0.5:8000.")
	}
	// Paths are joined to this one, and a request needs the leading slash.
	target.Path = "/" + strings.Trim(target.Path, "/")
	return target, nil
}

// Token signs the user's identity and permissions for this host.
func (h Host) Token(user *models.UserClaims) (string, error) {
	return sign(h.secret, user, time.Now())
}

func sign(secret []byte, user *models.UserClaims, now time.Time) (string, error) {
	claims := *user
	claims.TokenType = TokenType
	claims.RegisteredClaims = jwt.RegisteredClaims{
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, &claims).SignedString(secret)
}

// AgentSecret returns the secret that lets a main DockLog use this one, or nil
// when this host takes no orders from another.
func AgentSecret() ([]byte, error) {
	secret := os.Getenv("DOCKLOG_AGENT_SECRET")
	if secret == "" {
		return nil, nil
	}
	if len(secret) < minSecretLength {
		return nil, fmt.Errorf("DOCKLOG_AGENT_SECRET must have at least %d characters", minSecretLength)
	}
	return []byte(secret), nil
}

// Verify reads a token from the main DockLog.
func Verify(secret []byte, token string) (*models.UserClaims, error) {
	claims := &models.UserClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(audience), jwt.WithExpirationRequired(), jwt.WithLeeway(clockSkew))
	if err != nil {
		return nil, err
	}
	if claims.TokenType != TokenType || claims.ID <= 0 || claims.Username == "" {
		return nil, fmt.Errorf("not a host token")
	}
	return claims, nil
}
