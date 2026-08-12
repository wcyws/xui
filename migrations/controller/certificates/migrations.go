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

	// HostnamesMigrationVersion is the stable Controller migration ID for
	// the hostnames table.
	HostnamesMigrationVersion = 3009
	// HostnamesMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	HostnamesMigrationName = "create_hostnames"

	// CertificateProfilesMigrationVersion is the stable Controller migration ID
	// for the certificate_profiles table.
	CertificateProfilesMigrationVersion = 3010
	// CertificateProfilesMigrationName is the stable migration name paired with
	// the version in schema_migrations.
	CertificateProfilesMigrationName = "create_certificate_profiles"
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

// CreateHostnamesSQL is intentionally a plain CREATE TABLE statement.
// PM00's migration runner owns metadata and atomic execution; IF NOT EXISTS
// here would hide a domain schema drift or conflict. provider_id is a loose
// relationship to dns_providers.id; no foreign key is enforced so a hostname
// may be persisted before its provider (callee validates existence).
const CreateHostnamesSQL = `
CREATE TABLE hostnames (
    id          TEXT PRIMARY KEY,
    provider_id TEXT NOT NULL,
    payload     BLOB NOT NULL CHECK (length(payload) > 0),
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
)`

// CreateCertificateProfilesSQL is intentionally a plain CREATE TABLE statement.
// PM00's migration runner owns metadata and atomic execution; IF NOT EXISTS
// here would hide a domain schema drift or conflict.
const CreateCertificateProfilesSQL = `
CREATE TABLE certificate_profiles (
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
		{
			Version: HostnamesMigrationVersion,
			Name:    HostnamesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateHostnamesSQL)
				return err
			},
		},
		{
			Version: CertificateProfilesMigrationVersion,
			Name:    CertificateProfilesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateCertificateProfilesSQL)
				return err
			},
		},
	}
}
