// Package slots owns the historical v4 A/B schema and v6 singleton running
// configuration schema for Node-local state.
package slots

import (
	"database/sql"

	nodemigrations "github.com/wcyws/xui/migrations/node/core"
)

const (
	// CoreSlotsMigrationVersion is the stable Node migration ID for the slot
	// table after the existing Node core and traffic migrations.
	CoreSlotsMigrationVersion = 4
	// CoreSlotsMigrationName is the stable migration name paired with version 4.
	CoreSlotsMigrationName = "create_core_slots"
	// CoreSlotsTable is the historical v4 table containing the two Core slots.
	CoreSlotsTable = "core_slots"
	// CoreSlotsActiveIndexName is the partial unique index enforcing one active
	// slot at most.
	CoreSlotsActiveIndexName = "idx_core_slots_single_active"

	// RunningConfigMigrationVersion is the forward migration that replaces the
	// historical A/B slot table with the singleton running configuration row.
	RunningConfigMigrationVersion = 6
	// RunningConfigMigrationName is the stable name paired with version 6.
	RunningConfigMigrationName = "migrate_core_slots_to_running_config"
	// RunningConfigTable stores the single persisted running configuration
	// observation.
	RunningConfigTable = "running_config"
)

// CreateCoreSlotsSQL creates the historical v4 seven-field A/B Core slot table.
const CreateCoreSlotsSQL = `
CREATE TABLE core_slots (
    slot        TEXT NOT NULL CHECK (slot IN ('A', 'B')),
    core        TEXT NOT NULL CHECK (core = 'xray'),
    version     TEXT NOT NULL,
    binary_path TEXT NOT NULL,
    config_path TEXT NOT NULL,
    revision_id TEXT NOT NULL,
    state       TEXT NOT NULL CHECK (state IN ('empty', 'staged', 'active', 'standby', 'failed')),
    PRIMARY KEY (slot)
)`

// CreateCoreSlotsActiveIndexSQL makes the active state globally unique while
// leaving the other four states unconstrained.
const CreateCoreSlotsActiveIndexSQL = `
CREATE UNIQUE INDEX idx_core_slots_single_active
ON core_slots (state)
WHERE state = 'active'`

// SeedCoreSlotsSQL creates the initial empty Xray slots in the same migration
// transaction as the table and index.
const SeedCoreSlotsSQL = `
INSERT INTO core_slots (
    slot,
    core,
    version,
    binary_path,
    config_path,
    revision_id,
    state
)
VALUES
    ('A', 'xray', '', '', '', '', 'empty'),
    ('B', 'xray', '', '', '', '', 'empty')`

// CreateRunningConfigSQL creates the singleton running configuration table.
// Empty strings represent fields that are not known for a stored observation;
// the repository validates the result vocabulary when it reads the row.
const CreateRunningConfigSQL = `
CREATE TABLE running_config (
    singleton_id          INTEGER PRIMARY KEY CHECK (singleton_id = 1),
    source_revision_id    TEXT NOT NULL DEFAULT '',
    requested_revision_id TEXT NOT NULL DEFAULT '',
    running_revision_id   TEXT NOT NULL DEFAULT '',
    core_type             TEXT NOT NULL DEFAULT '',
    core_version          TEXT NOT NULL DEFAULT '',
    binary_path           TEXT NOT NULL DEFAULT '',
    config_path           TEXT NOT NULL DEFAULT '',
    runtime_state         TEXT NOT NULL,
    status                TEXT NOT NULL DEFAULT ''
)`

// Definitions returns fresh explicit historical v4 and v6 migration
// definitions. The Node core migration runner owns transaction boundaries and
// migration records; this package only provides the slot schemas.
func Definitions() []nodemigrations.Migration {
	return []nodemigrations.Migration{
		{
			Version: CoreSlotsMigrationVersion,
			Name:    CoreSlotsMigrationName,
			Up: func(tx *sql.Tx) error {
				if _, err := tx.Exec(CreateCoreSlotsSQL); err != nil {
					return err
				}
				if _, err := tx.Exec(CreateCoreSlotsActiveIndexSQL); err != nil {
					return err
				}
				_, err := tx.Exec(SeedCoreSlotsSQL)
				return err
			},
		},
		{
			Version: RunningConfigMigrationVersion,
			Name:    RunningConfigMigrationName,
			Up: func(tx *sql.Tx) error {
				if _, err := tx.Exec(CreateRunningConfigSQL); err != nil {
					return err
				}
				if _, err := tx.Exec(`
INSERT INTO running_config (
    singleton_id,
    source_revision_id,
    core_type,
    core_version,
    binary_path,
    config_path,
    runtime_state
)
SELECT 1, revision_id, core, version, binary_path, config_path, 'unknown'
FROM core_slots
WHERE state = 'active'`); err != nil {
					return err
				}
				_, err := tx.Exec("DROP TABLE " + CoreSlotsTable)
				return err
			},
		},
	}
}
