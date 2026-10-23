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
	// ClientContributionLedgerMigrationVersion is the Controller migration
	// that adds per-Node high-water marks and the global Client usage ledger.
	ClientContributionLedgerMigrationVersion = 2012
	// ClientContributionLedgerMigrationName is the stable migration name paired
	// with ClientContributionLedgerMigrationVersion.
	ClientContributionLedgerMigrationName     = "create_client_contribution_ledger"
	ClientContributionHistoryMigrationVersion = 2017
	ClientContributionHistoryMigrationName    = "create_client_contribution_history"
)

// No identity foreign keys: F11 also accepts historical and unbound IDs.
const CreateClientContributionHistorySQL = `
CREATE TABLE client_contribution_history (
    event_id INTEGER PRIMARY KEY AUTOINCREMENT,
    node_id TEXT NOT NULL,
    client_id TEXT NOT NULL,
    uplink_delta INTEGER NOT NULL,
    downlink_delta INTEGER NOT NULL,
    source TEXT NOT NULL,
    source_updated_at TEXT NOT NULL,
    received_at TEXT NOT NULL
)`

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

// CreateClientContributionWatermarksSQL stores the lifetime high-water mark
// for one Client as observed from one Node. Source and source_updated_at are
// Node-row provenance; received_at is Controller receipt time.
const CreateClientContributionWatermarksSQL = `
CREATE TABLE client_contribution_watermarks (
    node_id                 TEXT NOT NULL CHECK (node_id <> ''),
    client_id               TEXT NOT NULL CHECK (client_id <> ''),
    uplink_high_watermark   INTEGER NOT NULL CHECK (uplink_high_watermark >= 0),
    downlink_high_watermark INTEGER NOT NULL CHECK (downlink_high_watermark >= 0),
    source                  TEXT NOT NULL,
    source_updated_at       TEXT NOT NULL,
    received_at             TEXT NOT NULL,
    PRIMARY KEY (node_id, client_id)
)`

// CreateClientTrafficUsageSQL stores global lifetime history and the
// independent current B-cycle totals. A future reset may clear only the cycle
// columns; this repository never performs that reset.
const CreateClientTrafficUsageSQL = `
CREATE TABLE client_traffic_usage (
    client_id         TEXT NOT NULL PRIMARY KEY CHECK (client_id <> ''),
    lifetime_uplink   INTEGER NOT NULL CHECK (lifetime_uplink >= 0),
    lifetime_downlink INTEGER NOT NULL CHECK (lifetime_downlink >= 0),
    cycle_uplink      INTEGER NOT NULL CHECK (cycle_uplink >= 0),
    cycle_downlink    INTEGER NOT NULL CHECK (cycle_downlink >= 0),
    received_at       TEXT NOT NULL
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
		{
			Version: ClientContributionLedgerMigrationVersion,
			Name:    ClientContributionLedgerMigrationName,
			Up: func(tx *sql.Tx) error {
				if _, err := tx.Exec(CreateClientContributionWatermarksSQL); err != nil {
					return err
				}
				_, err := tx.Exec(CreateClientTrafficUsageSQL)
				return err
			},
		},
		{Version: 2015, Name: "add_node_a_fixed_reset", Up: func(tx *sql.Tx) error {
			if _, err := tx.Exec(`ALTER TABLE node_quota_policies ADD COLUMN reset_policy TEXT`); err != nil {
				return err
			}
			_, err := tx.Exec(`ALTER TABLE node_quota_policies ADD COLUMN recent_reset_policy TEXT`)
			return err
		}},
		{Version: 2016, Name: "add_client_b_fixed_cycle", Up: func(tx *sql.Tx) error {
			for _, statement := range []string{
				`ALTER TABLE client_quota_policies ADD COLUMN reset_policy TEXT`,
				`ALTER TABLE client_quota_policies ADD COLUMN recent_reset_policy TEXT`,
				`CREATE TABLE client_cycle_state (
                    client_id TEXT NOT NULL PRIMARY KEY,
                    progress_plan_id TEXT NOT NULL,
                    next_reset_at TEXT NOT NULL,
                    last_reset_at TEXT,
                    last_committed_at TEXT,
                    last_cycle TEXT,
                    last_failure TEXT
                )`,
			} {
				if _, err := tx.Exec(statement); err != nil {
					return err
				}
			}
			return nil
		}},
		{Version: ClientContributionHistoryMigrationVersion, Name: ClientContributionHistoryMigrationName, Up: func(tx *sql.Tx) error {
			if _, err := tx.Exec(CreateClientContributionHistorySQL); err != nil {
				return err
			}
			_, err := tx.Exec(`CREATE INDEX client_contribution_history_range ON client_contribution_history(received_at,event_id)`)
			return err
		}},
		{Version: 2018, Name: "create_client_sync_state", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE client_sync_state (
    client_id TEXT NOT NULL PRIMARY KEY,
    attempt_id TEXT NOT NULL,
    attempt TEXT NOT NULL
   )`)
			return err
		}},
	}
}
