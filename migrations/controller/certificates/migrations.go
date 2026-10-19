// Package certificates owns the Controller persistence schema for Cloudflare
// DNS providers. It exports definitions for the PM00 migration composition
// root; it does not create a database or migration metadata table itself.
package certificates

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// DNSProvidersMigrationVersion is the stable Controller migration ID for
	// the dns_providers table.
	DNSProvidersMigrationVersion = 3008
	// DNSProvidersMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	DNSProvidersMigrationName = "create_dns_providers"
)

// CreateDNSProvidersSQL is intentionally a plain CREATE TABLE statement.
// PM00's migration runner owns metadata and atomic execution; IF NOT EXISTS
// here would hide a domain schema drift or conflict.
const CreateDNSProvidersSQL = `
CREATE TABLE dns_providers (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)`

// Definitions returns a fresh list of the certificates domain migrations.
// The caller passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: DNSProvidersMigrationVersion,
			Name:    DNSProvidersMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateDNSProvidersSQL)
				return err
			},
		},
	}
}
