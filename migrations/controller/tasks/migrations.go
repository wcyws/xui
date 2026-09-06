// Package tasks owns the Controller persistence schema for tasks.
package tasks

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// TasksMigrationVersion is the stable Controller migration ID for the
	// tasks table.
	TasksMigrationVersion = 2006
	// TasksMigrationName is the stable migration name paired with the version
	// in schema_migrations.
	TasksMigrationName = "create_tasks"
)

// CreateTasksSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here
// would hide schema drift or conflict.
const CreateTasksSQL = `
CREATE TABLE tasks (
    id         TEXT PRIMARY KEY,
    kind       TEXT NOT NULL,
    node_id    TEXT,
    payload    TEXT NOT NULL,
    status     TEXT NOT NULL,
    phase      TEXT NOT NULL,
    progress   INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)`

// Definitions returns a fresh list of the task domain migration. The caller
// passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: TasksMigrationVersion,
			Name:    TasksMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateTasksSQL)
				return err
			},
		},
	}
}
