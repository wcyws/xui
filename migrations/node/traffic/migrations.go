// Package traffic owns the Node-local traffic counter schema.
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
