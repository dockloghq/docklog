package seed

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"log"
	"os"
	"strings"

	"docklog/config"
	"docklog/db"

	"golang.org/x/crypto/bcrypt"
)

// legacyPassword is what every install got before 1.2. It is only used to warn.
const legacyPassword = "admin123"

const (
	minPasswordLength = 8
	maxPasswordBytes  = 72 // bcrypt's limit
)

// Admin creates the first administrator. The password comes from ADMIN_PASSWORD,
// or is generated and printed once in the log. It must be changed at first login.
func Admin() {
	if err := createFirstAdmin(); err != nil {
		log.Fatalf("Failed to create the first admin account: %v", err)
	}
	warnAboutLegacyPassword()

	_, err := db.DB.Exec(
		`UPDATE users SET can_start = 1, can_stop = 1, can_restart = 1, can_delete = 1, can_shell = 1
		 WHERE is_admin = 1 AND (can_start = 0 OR can_stop = 0 OR can_restart = 0 OR can_delete = 0 OR can_shell = 0)`,
	)
	if err != nil {
		log.Printf("Warning: failed to sync admin action permissions: %v", err)
	}
}

func createFirstAdmin() error {
	var count int
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE is_admin = 1 OR lower(username) = 'admin'").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	password := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
	generated := password == ""
	if generated {
		var err error
		if password, err = randomPassword(); err != nil {
			return err
		}
	} else if len(password) < minPasswordLength || len(password) > maxPasswordBytes {
		return fmt.Errorf("ADMIN_PASSWORD must be %d to %d characters", minPasswordLength, maxPasswordBytes)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if _, err := db.DB.Exec(
		`INSERT INTO users (username, password, is_admin, can_start, can_stop, can_restart, can_delete, can_shell, password_changed)
		 VALUES ('admin', ?, 1, 1, 1, 1, 1, 1, 0)`, string(hash),
	); err != nil {
		return err
	}

	switch {
	case config.AuthDisabled:
	case generated:
		log.Printf("First start: created the admin account. Username: admin  Password: %s  (shown only once; you choose a new one at first login)", password)
	default:
		log.Println("First start: created the admin account with the password from ADMIN_PASSWORD. You choose a new one at first login.")
	}
	return nil
}

func warnAboutLegacyPassword() {
	if config.AuthDisabled {
		return
	}
	var hash string
	err := db.DB.QueryRow("SELECT password FROM users WHERE username = 'admin' AND password_changed = 0").Scan(&hash)
	if err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(legacyPassword)) == nil {
		log.Println("WARNING: the admin account still has the old public password. Sign in now and change it, or run: docklog reset-password admin <new password>")
	}
}

func randomPassword() (string, error) {
	buf := make([]byte, 15)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return strings.ToLower(base32.StdEncoding.EncodeToString(buf)), nil
}
