// Package relay owns the Controller persistence schema for relay links. It
// exports definitions for the PM00 migration composition root; it does not
// create a database or migration metadata table itself.
package relay

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// RelayLinksMigrationVersion is the stable Controller migration ID for the
	// relay_links table.
	RelayLinksMigrationVersion = 3007
	// RelayLinksMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	RelayLinksMigrationName = "create_relay_links"
)

// CreateRelayLinksSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here
// would hide a domain schema drift or conflict.
const CreateRelayLinksSQL = `
CREATE TABLE relay_links (
    id              TEXT PRIMARY KEY,
    source_node_id  TEXT NOT NULL,
    landing_node_id TEXT NOT NULL,
    payload         BLOB NOT NULL CHECK (length(payload) > 0),
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
)`

// Definitions returns a fresh list of the relay domain migrations. The caller
// passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: RelayLinksMigrationVersion,
			Name:    RelayLinksMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateRelayLinksSQL)
				return err
			},
		},
	}
}
