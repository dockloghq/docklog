package hosts

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"

	"docklog/config"
	"docklog/db"
)

// ErrNotFound is returned for a host that is not in the database.
var ErrNotFound = errors.New("This host does not exist any more.")

// List holds the hosts from DOCKLOG_HOSTS and those added in the settings.
type List struct {
	env []Host

	// changing is held while the database is changed, mu only to read or swap saved.
	changing sync.Mutex
	mu       sync.RWMutex
	saved    []Entry
}

// Entry is a host as the settings show it. It never carries the secret.
type Entry struct {
	ID      int    `json:"id"` // 0 for a host from DOCKLOG_HOSTS
	Name    string `json:"name"`
	URL     string `json:"url"`
	Problem string `json:"problem,omitempty"` // why the host is not in use

	host Host
}

// NewList reads the saved hosts and puts them after the given ones.
func NewList(env []Host) *List {
	l := &List{env: env}
	if err := l.load(); err != nil {
		log.Printf("Could not read the saved hosts: %v", err)
	}
	return l
}

func (l *List) load() error {
	rows, err := db.DB.Query("SELECT id, name, url, secret FROM hosts ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()

	saved := []Entry{}
	for rows.Next() {
		var e Entry
		var sealed string
		if err := rows.Scan(&e.ID, &e.Name, &e.URL, &sealed); err != nil {
			return err
		}
		target, addressErr := parseAddress(e.URL)
		secret, secretErr := open(sealed, e.Name)
		switch {
		case l.reserved(e.Name):
			e.Problem = "This name is also used in DOCKLOG_HOSTS or for this server. Give the host another name."
		case addressErr != nil:
			e.Problem = addressErr.Error()
		case secretErr != nil:
			e.Problem = "The saved secret cannot be read, because SECRET_KEY has changed. Enter the secret again."
		}
		e.host = Host{Name: e.Name, URL: target, secret: secret}
		saved = append(saved, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	l.saved = saved
	l.mu.Unlock()
	return nil
}

func (l *List) reserved(name string) bool {
	if strings.EqualFold(name, LocalName()) {
		return true
	}
	for _, host := range l.env {
		if strings.EqualFold(name, host.Name) {
			return true
		}
	}
	return false
}

// All returns the hosts that can be used.
func (l *List) All() []Host {
	l.mu.RLock()
	defer l.mu.RUnlock()
	all := append([]Host{}, l.env...)
	for _, e := range l.saved {
		if e.Problem == "" {
			all = append(all, e.host)
		}
	}
	return all
}

// Find returns the host with this name, if it can be used.
func (l *List) Find(name string) (Host, bool) {
	for _, host := range l.All() {
		if host.Name == name {
			return host, true
		}
	}
	return Host{}, false
}

// Entries lists every host for the settings, also those with a problem.
func (l *List) Entries() []Entry {
	entries := []Entry{}
	for _, host := range l.env {
		entries = append(entries, Entry{Name: host.Name, URL: strings.TrimSuffix(host.URL.Redacted(), "/")})
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append(entries, l.saved...)
}

func (l *List) entry(id int) (Entry, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	for _, e := range l.saved {
		if e.ID == id {
			return e, nil
		}
	}
	return Entry{}, ErrNotFound
}

// Draft checks the values of a host without saving it. For a saved host an
// empty secret stands for the one it has.
func (l *List) Draft(id int, name, address, secret string) (Host, error) {
	target, err := parseAddress(address)
	if err != nil {
		return Host{}, err
	}
	if target.User != nil || target.RawQuery != "" || target.Fragment != "" {
		return Host{}, errors.New("The address must not contain a user, a password, ? or #.")
	}
	host := Host{Name: strings.TrimSpace(name), URL: target, secret: []byte(strings.TrimSpace(secret))}
	if len(host.secret) == 0 && id != 0 {
		saved, err := l.entry(id)
		if err != nil {
			return Host{}, err
		}
		host.secret = saved.host.secret
	}
	if len(host.secret) < minSecretLength {
		return Host{}, fmt.Errorf("The secret must have at least %d characters.", minSecretLength)
	}
	return host, nil
}

// Save adds a host, or changes the saved one with this id.
func (l *List) Save(id int, name, address, secret string) (Host, error) {
	l.changing.Lock()
	defer l.changing.Unlock()

	host, err := l.Draft(id, name, address, secret)
	if err != nil {
		return Host{}, err
	}
	if !validName.MatchString(host.Name) {
		return Host{}, errors.New("The name may have up to 63 letters, digits, dots, dashes and underscores, and starts with a letter or digit.")
	}
	taken := l.reserved(host.Name)
	for _, e := range l.Entries() {
		taken = taken || (e.ID != id && strings.EqualFold(e.Name, host.Name))
	}
	if taken {
		return Host{}, fmt.Errorf("The name %q is already used.", host.Name)
	}

	address = strings.TrimSuffix(host.URL.String(), "/")
	sealed, err := seal(host.secret, host.Name)
	if err != nil {
		return Host{}, err
	}
	if id == 0 {
		_, err = db.DB.Exec("INSERT INTO hosts (name, url, secret) VALUES (?, ?, ?)", host.Name, address, sealed)
	} else {
		if _, err := l.entry(id); err != nil {
			return Host{}, err
		}
		_, err = db.DB.Exec("UPDATE hosts SET name = ?, url = ?, secret = ? WHERE id = ?", host.Name, address, sealed, id)
	}
	if err != nil {
		return Host{}, storageError(err)
	}
	return host, storageError(l.load())
}

// Remove forgets a saved host and returns its name.
func (l *List) Remove(id int) (string, error) {
	l.changing.Lock()
	defer l.changing.Unlock()
	saved, err := l.entry(id)
	if err != nil {
		return "", err
	}
	if _, err := db.DB.Exec("DELETE FROM hosts WHERE id = ?", id); err != nil {
		return "", storageError(err)
	}
	return saved.Name, storageError(l.load())
}

// ErrStorage hides the details of a database failure from the browser.
var ErrStorage = errors.New("The database could not be changed. See the DockLog log.")

func storageError(err error) error {
	if err == nil {
		return nil
	}
	log.Printf("Saved hosts: %v", err)
	return ErrStorage
}

// Same reports whether both lead to the same place with the same secret.
func (h Host) Same(other Host) bool {
	return h.URL.String() == other.URL.String() && bytes.Equal(h.secret, other.secret)
}

// The secrets are encrypted, so that a copy of the database alone does not give
// access to other hosts. The key comes from SECRET_KEY, and each value is bound
// to the name of its host.
func secretCipher() (cipher.AEAD, error) {
	mac := hmac.New(sha256.New, config.SecretKey)
	mac.Write([]byte("docklog hosts"))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func seal(secret []byte, name string) (string, error) {
	aead, err := secretCipher()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(aead.Seal(nonce, nonce, secret, []byte(name))), nil
}

func open(sealed, name string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return nil, err
	}
	aead, err := secretCipher()
	if err != nil {
		return nil, err
	}
	if len(data) < aead.NonceSize() {
		return nil, errors.New("too short")
	}
	return aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], []byte(name))
}
