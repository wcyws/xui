// Package nodes owns the Controller persistence schema for Nodes. It exports
// definitions for PM00's migration composition root and owns no database
// lifecycle.
package nodes

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// NodesMigrationVersion is the stable Controller migration ID for the Nodes
	// table.
	NodesMigrationVersion = 2002
	// NodesMigrationName is the stable migration name paired with the version in
	// schema_migrations.
	NodesMigrationName = "create_nodes"
	// NodeSSHHostKeysMigrationVersion is the stable Controller migration ID
	// for the per-Node SSH host-key trust table.
	NodeSSHHostKeysMigrationVersion = 2005
	// NodeSSHHostKeysMigrationName is the stable migration name paired with
	// the host-key table version in schema_migrations.
	NodeSSHHostKeysMigrationName = "create_node_ssh_host_keys"
	NodeSSHTrustMigrationVersion = 2014
	NodeSSHTrustMigrationName    = "add_node_ssh_trust_endpoint"
)

// CreateNodesSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here
// would hide schema drift or conflict.
const CreateNodesSQL = `
CREATE TABLE nodes (
    id            TEXT PRIMARY KEY,
    alias         TEXT NOT NULL,
    host          TEXT NOT NULL,
    ssh_port      INTEGER NOT NULL CHECK (ssh_port BETWEEN 1 AND 65535),
    credential_id TEXT NOT NULL,
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    FOREIGN KEY (credential_id)
        REFERENCES ssh_credentials(id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT
);
CREATE INDEX idx_nodes_credential_id ON nodes(credential_id)`

// CreateNodeSSHHostKeysSQL stores exactly one current, complete public key per
// Node. PM00's migration runner owns metadata and atomic execution.
const CreateNodeSSHHostKeysSQL = `
CREATE TABLE node_ssh_host_keys (
    node_id       TEXT PRIMARY KEY,
    algorithm     TEXT NOT NULL,
    public_key    BLOB NOT NULL,
    fingerprint   TEXT NOT NULL,
    first_seen_at TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    FOREIGN KEY (node_id)
        REFERENCES nodes(id)
        ON UPDATE RESTRICT
        ON DELETE CASCADE
)`

const AddNodeSSHTrustSQL = `
ALTER TABLE node_ssh_host_keys ADD COLUMN endpoint TEXT;
ALTER TABLE node_ssh_host_keys ADD COLUMN confirmed INTEGER NOT NULL DEFAULT 0 CHECK (confirmed IN (0,1));
ALTER TABLE node_ssh_host_keys ADD COLUMN trust_version INTEGER NOT NULL DEFAULT 1 CHECK (trust_version > 0)`

const RemoveRegistrationSQL = `CREATE TABLE removed_node_registrations (
                node_id TEXT PRIMARY KEY REFERENCES nodes(id) ON DELETE CASCADE)`

// Definitions returns a fresh list of the Nodes domain migrations. The caller
// passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: NodesMigrationVersion,
			Name:    NodesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodesSQL)
				return err
			},
		},
		{
			Version: NodeSSHHostKeysMigrationVersion,
			Name:    NodeSSHHostKeysMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeSSHHostKeysSQL)
				return err
			},
		},
		{Version: NodeSSHTrustMigrationVersion, Name: NodeSSHTrustMigrationName, Up: func(tx *sql.Tx) error { _, err := tx.Exec(AddNodeSSHTrustSQL); return err }},
		{Version: 3016, Name: "remove_failed_node_registration", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(RemoveRegistrationSQL)
			return err
		}},
	}
}
