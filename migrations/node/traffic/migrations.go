// Package traffic owns the Node-local traffic state schemas.
package traffic

import (
	"database/sql"

	nodemigrations "github.com/wcyws/xui/migrations/node/core"
)

const (
	// TrafficCountersMigrationVersion is the stable Node migration ID for the
	// traffic counter table after the Node core migration.
	TrafficCountersMigrationVersion = 2
	// TrafficCountersMigrationName is the stable migration name paired with the
	// traffic counter migration version.
	TrafficCountersMigrationName = "create_traffic_counters"

	// CurrentTrafficPolicyMigrationVersion is the stable Node migration ID for
	// the PM10 current traffic policy table after the counter migration.
	CurrentTrafficPolicyMigrationVersion = 3
	// CurrentTrafficPolicyMigrationName is the stable migration name paired
	// with the current traffic policy migration version.
	CurrentTrafficPolicyMigrationName = "create_current_traffic_policy"
	// CurrentTrafficPolicyTable is the singleton table read and written by the
	// PM10 current traffic policy repository.
	CurrentTrafficPolicyTable = "current_traffic_policy"
)

// CreateTrafficCountersSQL creates one counter row per exact traffic scope.
// The composite primary key is the uniqueness boundary for AddDelta.
const CreateTrafficCountersSQL = `
CREATE TABLE traffic_counters (
    scope_type       TEXT NOT NULL CHECK (scope_type IN ('node', 'inbound', 'client', 'outbound')),
    scope_id         TEXT NOT NULL,
    uplink_total     INTEGER NOT NULL DEFAULT 0,
    downlink_total   INTEGER NOT NULL DEFAULT 0,
    cycle_usage      INTEGER NOT NULL DEFAULT 0,
    last_raw_uplink  INTEGER NOT NULL DEFAULT 0,
    last_raw_downlink INTEGER NOT NULL DEFAULT 0,
    xray_boot_id     TEXT NOT NULL DEFAULT '',
    updated_at       TEXT NOT NULL,
    PRIMARY KEY (scope_type, scope_id)
)`

// CreateCurrentTrafficPolicySQL creates the one-row Node-local current policy
// table. The mode is intentionally not constrained in SQLite so the reader
// can report a structured error if a corrupt stored value is encountered.
const CreateCurrentTrafficPolicySQL = `
CREATE TABLE current_traffic_policy (
    singleton_id    INTEGER PRIMARY KEY CHECK (singleton_id = 1),
    node_usage_mode TEXT NOT NULL
)`

// Definitions returns the explicit traffic migration definitions. The Node
// core migration runner remains the composition owner; this package only
// supplies the domain migration.
func Definitions() []nodemigrations.Migration {
	return []nodemigrations.Migration{
		{
			Version: TrafficCountersMigrationVersion,
			Name:    TrafficCountersMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateTrafficCountersSQL)
				return err
			},
		},
	}
}

// CurrentPolicyDefinitions returns the explicit PM10 current traffic policy
// migration. It is separate from Definitions so existing callers that apply
// the counter migration remain unchanged; the Node state composition owner
// applies both domain definition sets to the caller-owned state database.
func CurrentPolicyDefinitions() []nodemigrations.Migration {
	return []nodemigrations.Migration{
		{
			Version: CurrentTrafficPolicyMigrationVersion,
			Name:    CurrentTrafficPolicyMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateCurrentTrafficPolicySQL)
				return err
			},
		},
	}
}
