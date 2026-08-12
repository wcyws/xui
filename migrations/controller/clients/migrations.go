// Package clients owns the Controller persistence schema for global clients.
// It exports definitions for the PM00 migration composition root; it does not
// create a database or migration metadata table itself.
package clients

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// ClientsMigrationVersion is the stable Controller migration ID for the
	// global clients table.
	ClientsMigrationVersion = 3001
	// ClientsMigrationName is the stable migration name paired with the version
	// in schema_migrations.
	ClientsMigrationName = "create_global_clients"
	// NodeClientBindingsMigrationVersion is the stable Controller migration ID
	// for the node-client bindings table.
	NodeClientBindingsMigrationVersion = 3005
	// NodeClientBindingsMigrationName is the stable migration name paired with
	// the version in schema_migrations.
	NodeClientBindingsMigrationName = "create_node_client_bindings"
)

// CreateGlobalClientsSQL is intentionally a plain CREATE TABLE statement.
// PM00's migration runner owns metadata and atomic execution; IF NOT EXISTS
// here would hide a domain schema drift or conflict.
const CreateGlobalClientsSQL = `
CREATE TABLE global_clients (
    id         TEXT PRIMARY KEY,
    vless_id   TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)`

// CreateNodeClientBindingsSQL is a plain CREATE TABLE statement for the
// PM04 node-client bindings. The composite PRIMARY KEY (node_id, client_id)
// is the upsert identity; enabled is a CHECK-constrained 0/1 flag.
const CreateNodeClientBindingsSQL = `
CREATE TABLE node_client_bindings (
    node_id    TEXT NOT NULL,
    client_id  TEXT NOT NULL,
    enabled    INTEGER NOT NULL CHECK (enabled IN (0,1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (node_id, client_id)
)`

// Definitions returns a fresh list of the clients domain migrations.
// The caller passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: ClientsMigrationVersion,
			Name:    ClientsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateGlobalClientsSQL)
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
