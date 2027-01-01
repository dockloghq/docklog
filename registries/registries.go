// Package registries keeps the sign-ins for private image registries.
package registries

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"regexp"
	"strings"

	"docklog/db"
	"docklog/secrets"

	"github.com/distribution/reference"
	"github.com/moby/moby/api/types/registry"
)

const (
	dockerHub = "docker.io"
	// dockerHubKey is what Docker and its command line call Docker Hub.
	dockerHubKey = "https://index.docker.io/v1/"
)

var ErrServer = errors.New("Enter the address of the registry, such as ghcr.io or registry.example.com:5000.")

var serverPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]{1,5})?$`)

// Entry is a registry as the settings show it. It never carries the password.
type Entry struct {
	Server   string `json:"server"`
	Username string `json:"username"`
	Problem  string `json:"problem,omitempty"`

	password string
}

// Server returns the name under which a registry is saved.
func Server(address string) (string, error) {
	address = strings.ToLower(strings.TrimSpace(address))
	address = strings.TrimPrefix(strings.TrimPrefix(address, "https://"), "http://")
	address, _, _ = strings.Cut(address, "/")
	switch address {
	case "index.docker.io", "registry-1.docker.io", "hub.docker.com":
		return dockerHub, nil
	}
	if !serverPattern.MatchString(address) {
		return "", ErrServer
	}
	return address, nil
}

// LoginAddress is the address at which Docker checks a sign-in.
func LoginAddress(server string) string {
	if server == dockerHub {
		return dockerHubKey
	}
	return server
}

func owner(server string) string { return "registry " + server }

func List() ([]Entry, error) {
	rows, err := db.DB.Query("SELECT server, username, password FROM registries ORDER BY server")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []Entry{}
	for rows.Next() {
		var e Entry
		var sealed string
		if err := rows.Scan(&e.Server, &e.Username, &sealed); err != nil {
			return nil, err
		}
		if password, err := secrets.Open(sealed, owner(e.Server)); err != nil {
			e.Problem = "The saved password cannot be read, because SECRET_KEY has changed. Enter it again."
		} else {
			e.password = string(password)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// Save stores the sign-in for a registry, in place of an older one.
func Save(server, username, password string) error {
	sealed, err := secrets.Seal([]byte(password), owner(server))
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(`INSERT INTO registries (server, username, password) VALUES (?, ?, ?)
		ON CONFLICT (server) DO UPDATE SET username = excluded.username, password = excluded.password`, server, username, sealed)
	return err
}

// Remove reports whether there was a sign-in to remove.
func Remove(server string) (bool, error) {
	result, err := db.DB.Exec("DELETE FROM registries WHERE server = ?", server)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

// usable returns the sign-ins that can be used. Without them a public image can
// still be pulled, so a failure is only logged.
func usable() []Entry {
	entries, err := List()
	if err != nil {
		log.Printf("Could not read the saved registries: %v", err)
	}
	good := entries[:0]
	for _, e := range entries {
		if e.Problem == "" {
			good = append(good, e)
		}
	}
	return good
}

// AuthFor returns the sign-in for the registry of an image in the form that the
// Docker API wants, or "" if there is none.
func AuthFor(image string) string {
	named, err := reference.ParseNormalizedNamed(image)
	if err != nil {
		return ""
	}
	server := strings.ToLower(reference.Domain(named))
	for _, e := range usable() {
		if e.Server == server {
			data, _ := json.Marshal(registry.AuthConfig{Username: e.Username, Password: e.password, ServerAddress: LoginAddress(server)})
			return base64.URLEncoding.EncodeToString(data)
		}
	}
	return ""
}

// ConfigFile returns a config.json for the Docker command line with every
// sign-in, or nil if there are none.
func ConfigFile() []byte {
	type auth struct {
		Auth string `json:"auth"`
	}
	auths := map[string]auth{}
	for _, e := range usable() {
		auths[LoginAddress(e.Server)] = auth{base64.StdEncoding.EncodeToString([]byte(e.Username + ":" + e.password))}
	}
	if len(auths) == 0 {
		return nil
	}
	data, _ := json.Marshal(map[string]any{"auths": auths})
	return data
}
