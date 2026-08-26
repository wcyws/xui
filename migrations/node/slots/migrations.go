// Package slots owns the Node-local A/B slot schema.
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
	// CoreSlotsTable is the Node-local table containing the two Core slots.
	CoreSlotsTable = "core_slots"
	// CoreSlotsActiveIndexName is the partial unique index enforcing one active
	// slot at most.
	CoreSlotsActiveIndexName = "idx_core_slots_single_active"
)

// CreateCoreSlotsSQL creates the exact seven-field A/B Core slot table.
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

// Definitions returns a fresh explicit migration definition. The Node core
// migration runner owns transaction boundaries and migration records; this
// package only provides the slot schema definition.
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
	}
}
