// Package credentials owns the Controller persistence schema for SSH
// credentials. It exports definitions for the PM00 migration composition
// root; it does not create a database or migration metadata table itself.
package credentials

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// SSHCredentialsMigrationVersion is the stable Controller migration ID for
	// the credentials table.
	SSHCredentialsMigrationVersion = 2001
	// SSHCredentialsMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	SSHCredentialsMigrationName = "create_ssh_credentials"
)

// CreateSSHCredentialsSQL is intentionally a plain CREATE TABLE statement.
// PM00's migration runner owns metadata and atomic execution; IF NOT EXISTS
// here would hide a domain schema drift or conflict.
const CreateSSHCredentialsSQL = `
CREATE TABLE ssh_credentials (
    id               TEXT PRIMARY KEY,
    name             TEXT NOT NULL,
    kind             TEXT NOT NULL CHECK (kind IN ('password', 'private_key')),
    username         TEXT NOT NULL,
    encrypted_secret BLOB NOT NULL CHECK (length(encrypted_secret) > 0),
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL
)`

// Definitions returns a fresh list of the credentials domain migrations.
// The caller passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: SSHCredentialsMigrationVersion,
			Name:    SSHCredentialsMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateSSHCredentialsSQL)
				return err
			},
		},
	}
}
