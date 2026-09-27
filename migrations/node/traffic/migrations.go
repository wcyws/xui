// Package traffic owns the Node-local traffic state schemas.
package traffic

import (
	"database/sql"
	"encoding/json"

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
	// CurrentTrafficPolicyCollectionMigrationVersion is the forward migration
	// that adds storage for the complete collection policy. Version 4 is owned
	// by the Node slot domain, so this PM10 migration follows it at version 5.
	CurrentTrafficPolicyCollectionMigrationVersion = 5
	// CurrentTrafficPolicyCollectionMigrationName is the stable migration name
	// paired with the complete collection-policy upgrade.
	CurrentTrafficPolicyCollectionMigrationName = "upgrade_current_traffic_policy_collection"
	// EnforcementStatesMigrationVersion follows the Node core and slot migrations.
	EnforcementStatesMigrationVersion = 7
	EnforcementStatesMigrationName    = "create_enforcement_states"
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

// AddCurrentTrafficPolicyJSONSQL adds the complete policy payload to the v3
// singleton. The temporary empty default lets SQLite add the NOT NULL column
// to an already-populated v3 table; the upgrade immediately backfills every
// existing row with a typed empty-map document.
const AddCurrentTrafficPolicyJSONSQL = `
ALTER TABLE current_traffic_policy
ADD COLUMN policy_json TEXT NOT NULL DEFAULT ''`

// CreateEnforcementStatesSQL stores the last reported executed result for each exact scope.
const CreateEnforcementStatesSQL = `
CREATE TABLE enforcement_states (
    scope_type TEXT NOT NULL CHECK (scope_type IN ('node', 'inbound', 'client', 'outbound')),
    scope_id   TEXT NOT NULL,
    allowed    INTEGER NOT NULL CHECK (allowed IN (0, 1)),
    reason     TEXT NOT NULL,
    PRIMARY KEY (scope_type, scope_id)
)`

type legacyCurrentTrafficPolicy struct {
	NodeUsageMode      string     `json:"node_usage_mode"`
	ClientIdentities   []struct{} `json:"client_identities"`
	InboundIdentities  []struct{} `json:"inbound_identities"`
	OutboundIdentities []struct{} `json:"outbound_identities"`
}

type legacyCurrentTrafficPolicyRow struct {
	singletonID int
	policyJSON  []byte
}

func upgradeCurrentTrafficPolicyCollection(tx *sql.Tx) error {
	if _, err := tx.Exec(AddCurrentTrafficPolicyJSONSQL); err != nil {
		return err
	}

	rows, err := tx.Query(
		"SELECT singleton_id, node_usage_mode FROM " + CurrentTrafficPolicyTable,
	)
	if err != nil {
		return err
	}
	var legacyRows []legacyCurrentTrafficPolicyRow
	for rows.Next() {
		var singletonID int
		var mode string
		if err := rows.Scan(&singletonID, &mode); err != nil {
			_ = rows.Close()
			return err
		}
		policyJSON, err := json.Marshal(legacyCurrentTrafficPolicy{
			NodeUsageMode:      mode,
			ClientIdentities:   make([]struct{}, 0),
			InboundIdentities:  make([]struct{}, 0),
			OutboundIdentities: make([]struct{}, 0),
		})
		if err != nil {
			_ = rows.Close()
			return err
		}
		legacyRows = append(legacyRows, legacyCurrentTrafficPolicyRow{
			singletonID: singletonID,
			policyJSON:  policyJSON,
		})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, row := range legacyRows {
		if _, err := tx.Exec(
			"UPDATE "+CurrentTrafficPolicyTable+" SET policy_json = ? WHERE singleton_id = ?",
			row.policyJSON,
			row.singletonID,
		); err != nil {
			return err
		}
	}
	return nil
}

// Definitions returns the ordered explicit traffic migration definitions. The
// Node core migration runner remains the composition owner; this package only
// supplies the domain migrations.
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
		{
			Version: CurrentTrafficPolicyMigrationVersion,
			Name:    CurrentTrafficPolicyMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateCurrentTrafficPolicySQL)
				return err
			},
		},
		{
			Version: CurrentTrafficPolicyCollectionMigrationVersion,
			Name:    CurrentTrafficPolicyCollectionMigrationName,
			Up:      upgradeCurrentTrafficPolicyCollection,
		},
		{
			Version: EnforcementStatesMigrationVersion,
			Name:    EnforcementStatesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateEnforcementStatesSQL)
				return err
			},
		},
	}
}
