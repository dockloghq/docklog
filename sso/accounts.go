package sso

import (
	"database/sql"
	"errors"
	"slices"

	"docklog/db"
)

// Refusals that the sign-in page explains. The value is the code it receives.
type Refusal string

func (r Refusal) Error() string { return string(r) }

const (
	NotInGroup  Refusal = "group"
	NoUsername  Refusal = "username"
	NoAccount   Refusal = "account"
	NameTaken   Refusal = "taken"
	Deactivated Refusal = "inactive"
)

// Account returns the DockLog user for an identity. Users are recognized by
// the provider's permanent id, never by name alone: at many providers, people
// choose their own name, so a stranger could call themselves "admin".
func (c Config) Account(identity Identity) (int, error) {
	inGroup := func(name string) bool { return slices.Contains(identity.Groups, name) }
	if len(c.AllowedGroups) > 0 && !slices.ContainsFunc(c.AllowedGroups, inGroup) &&
		(c.AdminGroup == "" || !inGroup(c.AdminGroup)) {
		return 0, NotInGroup
	}
	isAdmin := c.AdminGroup != "" && inGroup(c.AdminGroup)

	tx, err := db.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var id int
	var active, created bool
	err = tx.QueryRow(`SELECT id, is_active, sso_created FROM users WHERE sso_issuer = ? AND sso_subject = ?`,
		identity.Issuer, identity.Subject).Scan(&id, &active, &created)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if id, active, created, err = c.firstSignIn(tx, identity); err != nil {
			return 0, err
		}
	case err != nil:
		return 0, err
	}
	if !active {
		return 0, Deactivated
	}
	// The group decides only for accounts that came from the provider, so it
	// cannot take the role from an administrator who was set up in DockLog.
	if c.AdminGroup != "" && created {
		if _, err := tx.Exec(`UPDATE users SET is_admin = ? WHERE id = ?`, isAdmin, id); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

func (c Config) firstSignIn(tx *sql.Tx, identity Identity) (id int, active, created bool, err error) {
	if identity.Username == "" {
		return 0, false, false, NoUsername
	}

	var linked bool
	err = tx.QueryRow(`SELECT id, is_active, sso_subject IS NOT NULL FROM users WHERE lower(username) = lower(?) LIMIT 1`,
		identity.Username).Scan(&id, &active, &linked)
	switch {
	case err == nil:
		if linked || !c.LinkByUsername {
			return 0, false, false, NameTaken
		}
		_, err = tx.Exec(`UPDATE users SET sso_issuer = ?, sso_subject = ? WHERE id = ?`, identity.Issuer, identity.Subject, id)
		return id, active, false, err
	case !errors.Is(err, sql.ErrNoRows):
		return 0, false, false, err
	case !c.AutoCreate:
		return 0, false, false, NoAccount
	}

	// A new user sees no container until an administrator allows some. The empty
	// password matches nothing, so the account opens only through the provider.
	result, err := tx.Exec(`INSERT INTO users (username, password, is_admin, password_changed, is_restricted_access, allowed_containers, is_active, sso_issuer, sso_subject, sso_created)
		VALUES (?, '', 0, 1, 1, '', 1, ?, ?, 1)`, identity.Username, identity.Issuer, identity.Subject)
	if err != nil {
		return 0, false, false, err
	}
	newID, err := result.LastInsertId()
	return int(newID), true, true, err
}
