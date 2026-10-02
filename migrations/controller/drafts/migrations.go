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
	NodeDraftsMigrationVersion = 2008
	// NodeDraftsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	NodeDraftsMigrationName = "create_node_drafts"
	// NodeRevisionsMigrationVersion is the stable Controller migration ID for
	// immutable typed NodeRevision rows.
	NodeRevisionsMigrationVersion = 2009
	// NodeRevisionsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	NodeRevisionsMigrationName          = "create_node_revisions"
	NodeAppliedRevisionMigrationVersion = 2013
	NodeAppliedRevisionMigrationName    = "add_node_applied_revision"
)

// CreateNodeDraftsSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here
// would hide schema drift or conflict.
const CreateNodeDraftsSQL = `
CREATE TABLE node_drafts (
    node_id       TEXT PRIMARY KEY,
    draft_version INTEGER NOT NULL,
    document      TEXT NOT NULL CHECK (json_valid(document) AND json_type(document) = 'object'),
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
)`

// CreateNodeRevisionsSQL stores one complete typed FrozenCompilation per
// caller-provided revision ID. The migration intentionally has no mutable or
// policy state and no uniqueness constraint beyond the revision ID.
const CreateNodeRevisionsSQL = `
CREATE TABLE node_revisions (
    revision_id TEXT PRIMARY KEY,
    node_id     TEXT NOT NULL,
    frozen      TEXT NOT NULL CHECK (json_valid(frozen) AND json_type(frozen) = 'object'),
    created_at  TEXT NOT NULL
)`

// Definitions returns a fresh list of the drafts domain migration. The caller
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
		{
			Version: NodeRevisionsMigrationVersion,
			Name:    NodeRevisionsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeRevisionsSQL)
				return err
			},
		},
		{
			Version: NodeAppliedRevisionMigrationVersion,
			Name:    NodeAppliedRevisionMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`ALTER TABLE node_drafts ADD COLUMN last_applied_revision TEXT NOT NULL DEFAULT ''`)
				return err
			},
		},
	}
}
