// Package backup writes everything that DockLog has to remember into one
// encrypted file, and puts it back.
package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"docklog/config"
	"docklog/db"
	"docklog/secrets"
)

const (
	databaseName = "docklog.db"
	keyName      = "secret.key"
	manifestName = "manifest.json"
	settingsDir  = "settings/"
	stacksDir    = "stacks/"

	maxDatabase  = 20 << 30
	maxSmallFile = 1 << 20

	// pendingSuffix marks a database that takes effect at the next start.
	pendingSuffix = ".restore"
	// keptSuffix marks the database that a restore has replaced.
	keptSuffix = ".before-restore"
)

// Places says where DockLog keeps its files.
type Places struct {
	Database, Settings, Stacks string
}

type Manifest struct {
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

// smallFile matches the files next to the database that belong in a backup.
var smallFile = regexp.MustCompile(`^(settings/[a-z]+\.yaml|stacks/[a-z0-9][a-z0-9_-]{0,62}/(docker-compose\.yml|\.env))$`)

func (p Places) small(name string) string {
	if rest, ok := strings.CutPrefix(name, settingsDir); ok {
		return filepath.Join(p.Settings, rest)
	}
	return filepath.Join(p.Stacks, filepath.FromSlash(strings.TrimPrefix(name, stacksDir)))
}

func (p Places) smallFiles() []string {
	names := []string{}
	settings, _ := filepath.Glob(filepath.Join(p.Settings, "*.yaml"))
	for _, file := range settings {
		names = append(names, settingsDir+filepath.Base(file))
	}
	for _, pattern := range []string{"docker-compose.yml", ".env"} {
		files, _ := filepath.Glob(filepath.Join(p.Stacks, "*", pattern))
		for _, file := range files {
			names = append(names, stacksDir+filepath.Base(filepath.Dir(file))+"/"+pattern)
		}
	}
	return names
}

// Write makes a backup of the running DockLog.
func Write(ctx context.Context, out io.Writer, password, version string, places Places) error {
	// A copy, because the database changes all the time.
	dir, err := os.MkdirTemp(filepath.Dir(places.Database), ".backup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	copied := filepath.Join(dir, databaseName)
	if _, err := db.DB.ExecContext(ctx, "VACUUM INTO ?", copied); err != nil {
		return err
	}

	sealed, err := newEncrypter(out, password)
	if err != nil {
		return err
	}
	zipped := gzip.NewWriter(sealed)
	archive := tar.NewWriter(zipped)
	now := time.Now()
	add := func(name string, size int64, content io.Reader) error {
		if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: size, ModTime: now}); err != nil {
			return err
		}
		_, err := io.Copy(archive, content)
		return err
	}

	manifest, _ := json.Marshal(Manifest{Version: version, CreatedAt: now.UTC()})
	for name, text := range map[string]string{manifestName: string(manifest), keyName: string(config.SecretKey)} {
		if err := add(name, int64(len(text)), strings.NewReader(text)); err != nil {
			return err
		}
	}
	for _, name := range places.smallFiles() {
		data, err := os.ReadFile(places.small(name))
		if err != nil || len(data) > maxSmallFile || !smallFile.MatchString(name) {
			log.Printf("Backup: left out %s", name)
			continue
		}
		if err := add(name, int64(len(data)), strings.NewReader(string(data))); err != nil {
			return err
		}
	}
	database, err := os.Open(copied)
	if err != nil {
		return err
	}
	defer database.Close()
	info, err := database.Stat()
	if err != nil {
		return err
	}
	if err := add(databaseName, info.Size(), database); err != nil {
		return err
	}
	return errors.Join(archive.Close(), zipped.Close(), sealed.Close())
}

// Prepare checks a backup and puts its files in place. The database takes
// effect at the next start, through ApplyPending.
func Prepare(in io.Reader, password string, places Places) (Manifest, error) {
	var manifest Manifest
	opened, err := newDecrypter(in, password)
	if err != nil {
		return manifest, err
	}
	zipped, err := gzip.NewReader(opened)
	if err != nil {
		return manifest, unreadable(err)
	}
	dir, err := os.MkdirTemp(filepath.Dir(places.Database), ".restore-")
	if err != nil {
		return manifest, err
	}
	defer os.RemoveAll(dir)
	database := filepath.Join(dir, databaseName)

	var key []byte
	small := map[string][]byte{}
	found := false
	archive := tar.NewReader(zipped)
	for {
		entry, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return manifest, unreadable(err)
		}
		if entry.Name == databaseName {
			if entry.Size > maxDatabase {
				return manifest, ErrNotBackup
			}
			if err := writeFile(database, archive); err != nil {
				return manifest, unreadable(err)
			}
			found = true
			continue
		}
		if entry.Size > maxSmallFile {
			return manifest, ErrNotBackup
		}
		data, err := io.ReadAll(archive)
		if err != nil {
			return manifest, unreadable(err)
		}
		switch {
		case entry.Name == manifestName:
			if err := json.Unmarshal(data, &manifest); err != nil {
				return manifest, ErrNotBackup
			}
		case entry.Name == keyName:
			key = data
		case smallFile.MatchString(entry.Name):
			small[entry.Name] = data
		}
	}
	// Reads up to the last piece, which shows that nothing is missing.
	if _, err := io.Copy(io.Discard, opened); err != nil {
		return manifest, err
	}
	if !found || len(key) == 0 {
		return manifest, ErrNotBackup
	}
	if err := adopt(database, key); err != nil {
		return manifest, err
	}

	for name, data := range small {
		target := places.small(name)
		if old, err := os.ReadFile(target); err == nil {
			if string(old) == string(data) {
				continue
			}
			if err := os.WriteFile(target+keptSuffix, old, 0o600); err != nil {
				return manifest, err
			}
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return manifest, err
		}
		if err := os.WriteFile(target, data, 0o600); err != nil {
			return manifest, err
		}
	}
	return manifest, os.Rename(database, places.Database+pendingSuffix)
}

func unreadable(err error) error {
	if errors.Is(err, ErrPassword) {
		return err
	}
	var file *os.PathError
	if errors.As(err, &file) {
		return err
	}
	return ErrNotBackup
}

func writeFile(name string, content io.Reader) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, content)
	return errors.Join(err, file.Close())
}

// adopt makes the database of a backup usable here: it checks it, encrypts the
// saved secrets with the key of this DockLog, and ends all sessions.
func adopt(name string, oldKey []byte) error {
	database, err := sql.Open("sqlite", "file:"+(&url.URL{Path: filepath.ToSlash(name)}).EscapedPath())
	if err != nil {
		return err
	}
	defer database.Close()
	var state string
	if err := database.QueryRow("PRAGMA integrity_check").Scan(&state); err != nil || state != "ok" {
		return errors.New("The database in this backup is damaged.")
	}
	var admins int
	if err := database.QueryRow("SELECT COUNT(*) FROM users WHERE is_admin = 1 AND COALESCE(is_active, 1) = 1").Scan(&admins); err != nil || admins == 0 {
		return errors.New("This backup has no administrator who could sign in.")
	}
	// The ids in old tokens can belong to other people now.
	if _, err := database.Exec("UPDATE users SET password_version = COALESCE(password_version, 1) + ?", 1000+rand.IntN(1_000_000)); err != nil {
		return err
	}
	return secrets.Rekey(database, oldKey)
}

// ApplyPending replaces the database with the one that Prepare left. It must run
// before the database is opened.
func ApplyPending(database string) error {
	pending := database + pendingSuffix
	if _, err := os.Stat(pending); err != nil {
		return nil
	}
	// The newest changes of the old one can still be in its -wal file.
	for _, part := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(database + keptSuffix + part)
		if err := os.Rename(database+part, database+keptSuffix+part); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("keep the old database: %w", err)
		}
	}
	if err := os.Rename(pending, database); err != nil {
		return err
	}
	log.Printf("Restored the database from a backup. The one before it is kept as %s", path.Base(filepath.ToSlash(database))+keptSuffix)
	return nil
}
