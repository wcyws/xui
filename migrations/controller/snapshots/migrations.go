// Package snapshots owns the Controller persistence schema for Node snapshots.
// It exports definitions for the PM00 migration composition root and owns no
// database lifecycle.
package snapshots

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// NodeSnapshotsMigrationVersion is the stable Controller migration ID for
	// the latest persisted Node snapshot table.
	NodeSnapshotsMigrationVersion = 2007
	// NodeSnapshotsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	NodeSnapshotsMigrationName = "create_node_snapshots"
)

// CreateNodeSnapshotsSQL stores exactly one latest snapshot per configured
// Node. PM00's migration runner owns metadata and atomic execution.
const CreateNodeSnapshotsSQL = `
CREATE TABLE node_snapshots (
    node_id     TEXT PRIMARY KEY,
    state       TEXT NOT NULL CHECK (state IN ('ready', 'not_ready', 'offline')),
    observed_at TEXT NOT NULL,
    FOREIGN KEY (node_id)
        REFERENCES nodes(id)
        ON UPDATE RESTRICT
        ON DELETE CASCADE
)`

// Definitions returns a fresh list of the Node snapshot domain migration. The
// caller passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: NodeSnapshotsMigrationVersion,
			Name:    NodeSnapshotsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeSnapshotsSQL)
				return err
			},
		},
		{
			Version: 3007,
			Name:    "create_node_observations",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`CREATE TABLE node_observations (
					node_id TEXT PRIMARY KEY,
					received_at TEXT NOT NULL,
					raw BLOB NOT NULL,
					FOREIGN KEY(node_id) REFERENCES nodes(id) ON UPDATE RESTRICT ON DELETE RESTRICT
				)`)
				return err
			},
		},
	}
}
