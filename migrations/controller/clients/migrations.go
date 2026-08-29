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
	}
}
