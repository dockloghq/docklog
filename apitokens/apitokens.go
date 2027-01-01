// Package apitokens lets scripts and monitoring use the API as a user.
package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"docklog/db"
)

// Prefix makes a token easy to recognize, also for secret scanners.
const Prefix = "docklog_"

// usedEvery limits how often the time of the last use is written.
const usedEvery = time.Minute

var ErrInvalid = errors.New("invalid token")

type Token struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ReadOnly bool   `json:"read_only"`
	// The times are Unix seconds; 0 means never.
	Created   int64 `json:"created"`
	LastUsed  int64 `json:"last_used"`
	ExpiresAt int64 `json:"expires_at"`
}

func hash(token string) string {
	// A token is random and long, so a slow hash is not needed.
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Create saves a new token and returns its text, which cannot be read again.
func Create(userID int, name string, readOnly bool, expires time.Time) (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	text := Prefix + base64.RawURLEncoding.EncodeToString(data)
	var until int64
	if !expires.IsZero() {
		until = expires.Unix()
	}
	_, err := db.DB.Exec("INSERT INTO api_tokens (user_id, name, hash, read_only, created, expires_at) VALUES (?, ?, ?, ?, ?, ?)",
		userID, name, hash(text), readOnly, time.Now().Unix(), until)
	return text, err
}

func List(userID int) ([]Token, error) {
	rows, err := db.DB.Query("SELECT id, name, read_only, created, last_used, expires_at FROM api_tokens WHERE user_id = ? ORDER BY id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Token{}
	for rows.Next() {
		var t Token
		if err := rows.Scan(&t.ID, &t.Name, &t.ReadOnly, &t.Created, &t.LastUsed, &t.ExpiresAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Delete removes one token of a user and returns its name.
func Delete(userID int, id int64) (name string, err error) {
	err = db.DB.QueryRow("DELETE FROM api_tokens WHERE id = ? AND user_id = ? RETURNING name", id, userID).Scan(&name)
	return name, err
}

// Is reports whether a bearer token is meant to be an API token.
func Is(text string) bool { return strings.HasPrefix(text, Prefix) }

// Check finds the user of a token.
func Check(text string, now time.Time) (userID int, readOnly bool, err error) {
	var id, used int64
	err = db.DB.QueryRow("SELECT id, user_id, read_only, last_used FROM api_tokens WHERE hash = ? AND (expires_at = 0 OR expires_at > ?)",
		hash(text), now.Unix()).Scan(&id, &userID, &readOnly, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, ErrInvalid
	}
	if err == nil && now.Unix()-used >= int64(usedEvery.Seconds()) {
		// The token works even if this cannot be written.
		_, _ = db.DB.Exec("UPDATE api_tokens SET last_used = ? WHERE id = ?", now.Unix(), id)
	}
	return userID, readOnly, err
}
