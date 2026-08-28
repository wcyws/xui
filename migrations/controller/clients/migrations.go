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
	}
}
