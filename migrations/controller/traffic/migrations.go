// Package traffic owns Controller persistence schema for traffic policies.
package traffic

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// NodeQuotaPoliciesMigrationVersion is the stable Controller migration ID
	// for the independent Node A quota and usage-mode table.
	NodeQuotaPoliciesMigrationVersion = 2010
	// NodeQuotaPoliciesMigrationName is the stable migration name paired with
	// the version in schema_migrations.
	NodeQuotaPoliciesMigrationName = "create_node_quota_policies"
	// ClientQuotaPoliciesMigrationVersion is the stable Controller migration ID
	// for the independent global Client B policy table.
	ClientQuotaPoliciesMigrationVersion = 2011
	// ClientQuotaPoliciesMigrationName is the stable migration name paired with
	// the version in schema_migrations.
	ClientQuotaPoliciesMigrationName = "create_client_quota_policies"
)

// CreateNodeQuotaPoliciesSQL is intentionally a plain CREATE TABLE statement.
// PM00's migration runner owns metadata and atomic execution; IF NOT EXISTS
// here would hide schema drift or conflict.
const CreateNodeQuotaPoliciesSQL = `
CREATE TABLE node_quota_policies (
    node_id    TEXT NOT NULL PRIMARY KEY CHECK (node_id <> ''),
    quota_bytes INTEGER NOT NULL CHECK (quota_bytes >= 0),
    mode       TEXT NOT NULL CHECK (mode IN ('max_in_out', 'sum_in_out', 'outbound_only'))
)`

// CreateClientQuotaPoliciesSQL is intentionally a plain CREATE TABLE
// statement. PM00's migration runner owns metadata and atomic execution.
const CreateClientQuotaPoliciesSQL = `
CREATE TABLE client_quota_policies (
    client_id   TEXT NOT NULL PRIMARY KEY CHECK (client_id <> ''),
    quota_bytes INTEGER NOT NULL CHECK (quota_bytes >= 0),
    enabled     INTEGER NOT NULL CHECK (enabled IN (0, 1)),
    expires_at  TEXT
)`

// Definitions returns the traffic domain migrations for the Controller
// composition root. It owns no database lifecycle.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: NodeQuotaPoliciesMigrationVersion,
			Name:    NodeQuotaPoliciesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateNodeQuotaPoliciesSQL)
				return err
			},
		},
		{
			Version: ClientQuotaPoliciesMigrationVersion,
			Name:    ClientQuotaPoliciesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateClientQuotaPoliciesSQL)
				return err
			},
		},
	}
}
