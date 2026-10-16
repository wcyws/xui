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
		{Version: 3010, Name: "create_node_traffic_history", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE node_traffic_history (
 sample_id INTEGER PRIMARY KEY AUTOINCREMENT,
 node_id TEXT NOT NULL REFERENCES nodes(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
 received_at TEXT NOT NULL,
 raw BLOB NOT NULL
 );
 CREATE INDEX node_traffic_history_range ON node_traffic_history(node_id,received_at,sample_id)`)
			return err
		}},
		{Version: 3009, Name: "create_node_proxy_probes", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE node_proxy_probes (
    node_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE RESTRICT,
    inbound_id TEXT NOT NULL,
    version TEXT NOT NULL,
    selection BLOB NOT NULL,
    next_due TEXT NOT NULL,
    attempt_at TEXT,
    result BLOB,
    PRIMARY KEY(node_id,inbound_id)
   )`)
			return err
		}},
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
