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

	// NodeRevisionsMigrationVersion is the stable Controller migration ID for
	// the node_revisions table.
	NodeRevisionsMigrationVersion = 3003
	// NodeRevisionsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	NodeRevisionsMigrationName = "create_node_revisions"

	// NodeDraftsAppliedMigrationVersion is the stable Controller migration ID
	// for the last_applied_revision_id column on node_drafts.
	NodeDraftsAppliedMigrationVersion = 3004
	// NodeDraftsAppliedMigrationName is the stable migration name paired with
	// the version in schema_migrations.
	NodeDraftsAppliedMigrationName = "add_node_drafts_last_applied_revision"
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

// CreateNodeRevisionsSQL is intentionally a plain CREATE TABLE statement. The
// composite UNIQUE(node_id, revision_number) makes a duplicate (node_id,
// revision_number) pair surface as an INSERT exec error rather than a no-op,
// mirroring the secondary-UNIQUE conflict classification used by the Node
// repository. PM00's migration runner owns metadata and atomic execution.
const CreateNodeRevisionsSQL = `
CREATE TABLE node_revisions (
    revision_id     TEXT PRIMARY KEY,
    node_id         TEXT NOT NULL,
    revision_number INTEGER NOT NULL,
    payload         BLOB NOT NULL CHECK (length(payload) > 0),
    created_at      TEXT NOT NULL,
    UNIQUE (node_id, revision_number)
)`

// AddNodeDraftsLastAppliedRevisionSQL is intentionally a plain ALTER TABLE
// statement. The column is nullable TEXT; a NULL value means no revision has
// been applied yet. PM00's migration runner owns metadata and atomic execution.
const AddNodeDraftsLastAppliedRevisionSQL = `
ALTER TABLE node_drafts ADD COLUMN last_applied_revision_id TEXT`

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
		{
			Version: NodeRevisionsMigrationVersion,
			Name:    NodeRevisionsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeRevisionsSQL)
				return err
			},
		},
		{
			Version: NodeDraftsAppliedMigrationVersion,
			Name:    NodeDraftsAppliedMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(AddNodeDraftsLastAppliedRevisionSQL)
				return err
			},
		},
	}
}
