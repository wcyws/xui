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
	TasksMigrationName       = "create_tasks"
	TaskLogsMigrationVersion = 3008
	TaskLogsMigrationName    = "create_task_logs"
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

const CreateTaskLogsSQL = `CREATE TABLE task_logs (
    task_id    TEXT NOT NULL REFERENCES tasks(id),
    sequence   INTEGER NOT NULL CHECK (sequence > 0),
    stream     TEXT NOT NULL,
    source     TEXT NOT NULL,
    message    TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (task_id, sequence)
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
		{
			Version: TaskLogsMigrationVersion,
			Name:    TaskLogsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateTaskLogsSQL)
				return err
			},
		},
	}
}
