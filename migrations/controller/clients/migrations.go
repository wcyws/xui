// Package clients owns the Controller persistence schema for global clients.
// It exports definitions for the PM00 migration composition root and owns no
// database lifecycle.
package clients

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// ClientsMigrationVersion is the stable Controller migration ID for the
	// clients table.
	ClientsMigrationVersion = 2003
	// ClientsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	ClientsMigrationName = "create_clients"
	// NodeClientBindingsMigrationVersion is the stable Controller migration ID
	// for node-client bindings.
	NodeClientBindingsMigrationVersion = 2004
	// NodeClientBindingsMigrationName is the stable migration name paired with
	// the version in schema_migrations.
	NodeClientBindingsMigrationName = "create_node_client_bindings"
)

// CreateClientsSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here
// would hide schema drift or conflict.
const CreateClientsSQL = `
CREATE TABLE clients (
    id                       TEXT PRIMARY KEY,
    name                     TEXT NOT NULL,
    email                    TEXT NOT NULL,
    vless_uuid               TEXT NOT NULL UNIQUE,
    hy2_auth                 TEXT NOT NULL UNIQUE,
    xray_user_stat_identity  TEXT NOT NULL UNIQUE,
    created_at               TEXT NOT NULL,
    updated_at               TEXT NOT NULL
)`

// CreateNodeClientBindingsSQL stores the non-Traffic state of one client on
// one node. The composite primary key is the binding's unique key and both
// references are deliberately restrictive.
const CreateNodeClientBindingsSQL = `
CREATE TABLE node_client_bindings (
    node_id     TEXT NOT NULL,
    client_id   TEXT NOT NULL,
    inbound_ids TEXT NOT NULL,
    enabled     INTEGER NOT NULL CHECK (enabled IN (0, 1)),
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL,
    PRIMARY KEY (node_id, client_id),
    FOREIGN KEY (node_id)
        REFERENCES nodes(id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT,
    FOREIGN KEY (client_id)
        REFERENCES clients(id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT
)`

// Definitions returns a fresh list of the clients domain migrations. The
// caller passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: ClientsMigrationVersion,
			Name:    ClientsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateClientsSQL)
				return err
			},
		},
		{
			Version: NodeClientBindingsMigrationVersion,
			Name:    NodeClientBindingsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeClientBindingsSQL)
				return err
			},
		},
	}
}
