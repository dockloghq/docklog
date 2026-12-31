package db

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"docklog/models"
)

// RemoteUserIssuer marks the accounts of people who come from the main DockLog.
// They have no password here and are not shown in the user list.
const RemoteUserIssuer = "docklog-main"

var remoteUsers struct {
	sync.Mutex
	saved map[int]models.UserClaims
	db    *sql.DB
}

// SaveRemoteUser copies a user of the main DockLog into this database, so that
// every permission check here works on the same table. It returns the local id.
func SaveRemoteUser(user models.UserClaims) (int, error) {
	remoteUsers.Lock()
	defer remoteUsers.Unlock()
	if remoteUsers.db != DB {
		remoteUsers.db, remoteUsers.saved = DB, map[int]models.UserClaims{}
	}

	key := user.ID
	user.RegisteredClaims, user.TokenType = models.UserClaims{}.RegisteredClaims, ""
	saved, known := remoteUsers.saved[key]
	localID := saved.ID
	saved.ID = key
	if known && samePermissions(saved, user) {
		return localID, nil
	}

	subject := fmt.Sprint(key)
	name := user.Username + "@main"
	var taken int
	err := DB.QueryRow(`SELECT id FROM users WHERE lower(username) = lower(?) AND (sso_issuer IS NOT ? OR sso_subject IS NOT ?)`,
		name, RemoteUserIssuer, subject).Scan(&taken)
	if err == nil {
		name = fmt.Sprintf("%s@main#%s", user.Username, subject)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	err = DB.QueryRow(`INSERT INTO users (username, password, password_changed, password_version, is_active, sso_issuer, sso_subject,
			is_admin, can_start, can_stop, can_restart, can_delete, can_shell, can_view_system, is_restricted_access, allowed_containers)
		VALUES (?, '', 1, 1, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (sso_issuer, sso_subject) WHERE sso_subject IS NOT NULL DO UPDATE SET
			username = excluded.username, is_active = 1, is_admin = excluded.is_admin,
			can_start = excluded.can_start, can_stop = excluded.can_stop, can_restart = excluded.can_restart,
			can_delete = excluded.can_delete, can_shell = excluded.can_shell, can_view_system = excluded.can_view_system,
			is_restricted_access = excluded.is_restricted_access, allowed_containers = excluded.allowed_containers
		RETURNING id`,
		name, RemoteUserIssuer, subject, user.IsAdmin, user.CanStart, user.CanStop, user.CanRestart,
		user.CanDelete, user.CanShell, user.CanViewSystem, user.IsRestrictedAccess, user.AllowedContainers,
	).Scan(&localID)
	if err != nil {
		return 0, err
	}
	user.ID = localID
	remoteUsers.saved[key] = user
	return localID, nil
}

func samePermissions(a, b models.UserClaims) bool {
	return a.Username == b.Username && a.SamePermissions(&b)
}
