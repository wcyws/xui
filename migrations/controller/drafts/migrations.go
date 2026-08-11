// Package drafts owns the Controller persistence schema for PM17 Node drafts.
// It exports definitions for the PM00 migration composition root; it does not
// create a database or migration metadata table itself.
package drafts

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// NodeDraftsMigrationVersion is the stable Controller migration ID for the
	// node_drafts table.
	NodeDraftsMigrationVersion = 3002
	// NodeDraftsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	NodeDraftsMigrationName = "create_node_drafts"
)

// CreateNodeDraftsSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here would
// hide a domain schema drift or conflict.
const CreateNodeDraftsSQL = `
CREATE TABLE node_drafts (
    node_id    TEXT PRIMARY KEY,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)`

// Definitions returns a fresh list of the drafts domain migrations. The caller
// passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: NodeDraftsMigrationVersion,
			Name:    NodeDraftsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeDraftsSQL)
				return err
			},
		},
	}
}
