// Package core owns the metadata schema and explicit definitions for the
// Node-local state database.
package core

import "database/sql"

const (
	// SchemaMigrationsTable is the only table used to record Node migration
	// versions. It is independent from Controller migration metadata.
	SchemaMigrationsTable = "schema_migrations"
	// NodeMetaTable is the Node-local key/value metadata table.
	NodeMetaTable = "node_meta"
	// CreateNodeMetaMigrationName is the stable name recorded for v1.
	CreateNodeMetaMigrationName = "create_node_meta"
)

// CreateSchemaMigrationsSQL creates the Node migration metadata table.
const CreateSchemaMigrationsSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

// CreateNodeMetaSQL creates the first Node state table. It deliberately does
// not seed any metadata values or create domain tables.
const CreateNodeMetaSQL = `
CREATE TABLE node_meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL,
	updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

// Migration is one explicit versioned Node schema change. The runner records
// Version and Name only after Up succeeds in the same transaction.
type Migration struct {
	Version int
	Name    string
	Up      func(*sql.Tx) error
}

// Definitions returns the explicit Node core migration definitions. Returning
// a fresh slice keeps callers from mutating the source definition list and
// avoids an init-time registry.
func Definitions() []Migration {
	return []Migration{
		{
			Version: 1,
			Name:    CreateNodeMetaMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeMetaSQL)
				return err
			},
		},
	}
}
