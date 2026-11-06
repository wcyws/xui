// Package systemops owns Controller persistence for System operations.
package systemops

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func Definitions() []storecore.Migration {
	return []storecore.Migration{{
		Version: 3015,
		Name:    "create_system_command_presets",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE system_command_presets (
				id         TEXT NOT NULL PRIMARY KEY,
				name       TEXT NOT NULL UNIQUE,
				command    TEXT NOT NULL,
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL
			)`)
			return err
		},
	}}
}
