package secrets

import (
	"database/sql"
	"encoding/json"
	"log"
	"strings"
)

// ChannelPrefix marks an encrypted value in the settings of a notification
// channel, which also hold values that are no secret.
const ChannelPrefix = "sealed:"

// column is where a secret is saved. owner is an SQL expression.
type column struct{ table, name, owner string }

var columns = []column{
	{"hosts", "secret", "name"},
	{"registries", "password", "'registry ' || server"},
	{"users", "totp_secret", "'totp ' || id"},
}

// Rekey encrypts every secret in a database again, from the key of another
// DockLog to the one of this. What cannot be read is left as it is, and the
// settings then ask for it again.
func Rekey(database *sql.DB, oldKey []byte) error {
	renew := func(sealed, owner string) (string, bool) {
		secret, err := openWith(oldKey, sealed, owner)
		if err != nil {
			log.Printf("Restore: a secret could not be read (%s)", owner)
			return "", false
		}
		next, err := Seal(secret, owner)
		return next, err == nil
	}
	for _, c := range columns {
		err := each(database, "SELECT rowid, "+c.name+", "+c.owner+" FROM "+c.table+" WHERE "+c.name+" <> ''", c.table, c.name, func(id int64, sealed, owner string) error {
			next, ok := renew(sealed, owner)
			if !ok {
				return nil
			}
			_, err := database.Exec("UPDATE "+c.table+" SET "+c.name+" = ? WHERE rowid = ?", next, id)
			return err
		})
		if err != nil {
			return err
		}
	}
	return each(database, "SELECT id, config, '' FROM notification_channels", "notification_channels", "config", func(id int64, config, _ string) error {
		values := map[string]any{}
		if json.Unmarshal([]byte(config), &values) != nil {
			return nil
		}
		for key, value := range values {
			text, _ := value.(string)
			if sealed, ok := strings.CutPrefix(text, ChannelPrefix); ok {
				if next, ok := renew(sealed, ChannelOwner(key)); ok {
					values[key] = ChannelPrefix + next
				}
			}
		}
		data, err := json.Marshal(values)
		if err != nil {
			return err
		}
		_, err = database.Exec("UPDATE notification_channels SET config = ? WHERE id = ?", string(data), id)
		return err
	})
}

// ChannelOwner is the owner of a secret in a notification channel.
func ChannelOwner(key string) string { return "channel " + key }

// each reads all rows first, so that change can write. A backup of an older
// version may not have the column yet.
func each(database *sql.DB, query, table, name string, change func(id int64, value, owner string) error) error {
	var exists int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, name).Scan(&exists); err != nil || exists == 0 {
		return err
	}
	rows, err := database.Query(query)
	if err != nil {
		return err
	}
	type row struct {
		id           int64
		value, owner string
	}
	found := []row{}
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.value, &r.owner); err != nil {
			rows.Close()
			return err
		}
		found = append(found, r)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, r := range found {
		if err := change(r.id, r.value, r.owner); err != nil {
			return err
		}
	}
	return rows.Err()
}
