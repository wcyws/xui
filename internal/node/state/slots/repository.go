// Package slots owns the read-only Node-local A/B Core slot repository.
package slots

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventSlotRepoPair is the stable diagnostic event for reading the slot
	// pair.
	EventSlotRepoPair = "NODE_SLOT_REPO_PAIR"
	// CodeSlotRepoPairFailed identifies a failed slot-pair read that is not a
	// missing-row or active-invariant result.
	CodeSlotRepoPairFailed derrors.Code = "node.slot_repo_pair_failed"
	slotRepoPairOperation               = "slots.SlotRepo.GetPair"
)

const (
	// SlotA and SlotB are the only persisted Node slots.
	SlotA Slot = "A"
	SlotB Slot = "B"

	// CoreXray is the only Core persisted by the P0 slot schema.
	CoreXray = "xray"

	// The slot state vocabulary is frozen by the N03-F06 contract.
	SlotStateEmpty   SlotState = "empty"
	SlotStateStaged  SlotState = "staged"
	SlotStateActive  SlotState = "active"
	SlotStateStandby SlotState = "standby"
	SlotStateFailed  SlotState = "failed"
)

// Slot identifies one of the two persisted A/B slots.
type Slot string

// SlotState identifies the lifecycle state persisted for one slot.
type SlotState string

// CoreSlot is the exact persisted state of one Core slot.
type CoreSlot struct {
	Slot       Slot
	Core       string
	Version    string
	BinaryPath string
	ConfigPath string
	RevisionID string
	State      SlotState
}

// SlotPair contains both fixed slots and the optional unique active slot.
type SlotPair struct {
	A, B   CoreSlot
	Active *CoreSlot
}

// SlotRepo binds a caller-owned, already-open and already-migrated Node state
// database. It does not open, migrate, close, seed, repair, or rewrite it.
type SlotRepo struct {
	db *sql.DB
}

// NewSlotRepo binds db without taking ownership of its lifecycle.
func NewSlotRepo(db *sql.DB) *SlotRepo {
	return &SlotRepo{db: db}
}

const selectSlotPairSQL = `
SELECT slot, core, version, binary_path, config_path, revision_id, state
FROM core_slots
WHERE slot IN (?, ?)
ORDER BY CASE slot WHEN 'A' THEN 0 WHEN 'B' THEN 1 END`

const selectActiveSlotSQL = `
SELECT slot, core, version, binary_path, config_path, revision_id, state
FROM core_slots
WHERE state = ?`

// GetPair reads the exact A/B rows and the optional unique active row from the
// caller-owned state database. The returned Active pointer points at the
// corresponding row in the returned pair.
func (r *SlotRepo) GetPair() (SlotPair, error) {
	if r == nil {
		return SlotPair{}, slotRepoPairFailure("dependencies", errors.New("slot repository must not be nil"))
	}
	if r.db == nil {
		return SlotPair{}, slotRepoPairFailure("dependencies", errors.New("database must not be nil"))
	}

	rows, err := r.db.Query(selectSlotPairSQL, string(SlotA), string(SlotB))
	if err != nil {
		return SlotPair{}, slotRepoPairFailure("query", err)
	}
	persisted, phase, err := readSlotRows(rows)
	if err != nil {
		return SlotPair{}, slotRepoPairFailure(phase, err)
	}

	bySlot := make(map[Slot]CoreSlot, len(persisted))
	for _, row := range persisted {
		if _, exists := bySlot[row.Slot]; exists {
			return SlotPair{}, slotRepoPairConflict(errors.New("duplicate persisted slot row"))
		}
		bySlot[row.Slot] = row
	}

	missing := make([]string, 0, 2)
	if _, ok := bySlot[SlotA]; !ok {
		missing = append(missing, string(SlotA))
	}
	if _, ok := bySlot[SlotB]; !ok {
		missing = append(missing, string(SlotB))
	}
	if len(missing) != 0 {
		return SlotPair{}, slotRepoPairNotFound(strings.Join(missing, ","))
	}

	pair := SlotPair{A: bySlot[SlotA], B: bySlot[SlotB]}
	activeRows, phase, err := r.readActiveRows()
	if err != nil {
		return SlotPair{}, slotRepoPairFailure(phase, err)
	}
	if len(activeRows) > 1 {
		return SlotPair{}, slotRepoPairConflict(errors.New("more than one active slot"))
	}
	if len(activeRows) == 1 {
		switch activeRows[0].Slot {
		case SlotA:
			pair.Active = &pair.A
		case SlotB:
			pair.Active = &pair.B
		}
	}

	return pair, nil
}

func (r *SlotRepo) readActiveRows() ([]CoreSlot, string, error) {
	rows, err := r.db.Query(selectActiveSlotSQL, string(SlotStateActive))
	if err != nil {
		return nil, "query", err
	}
	return readSlotRows(rows)
}

func readSlotRows(rows *sql.Rows) ([]CoreSlot, string, error) {
	var result []CoreSlot
	for rows.Next() {
		var (
			slot       string
			core       string
			version    string
			binaryPath string
			configPath string
			revisionID string
			state      string
		)
		if err := rows.Scan(&slot, &core, &version, &binaryPath, &configPath, &revisionID, &state); err != nil {
			_ = rows.Close()
			return nil, "scan", err
		}
		row, err := validateStoredSlot(slot, core, version, binaryPath, configPath, revisionID, state)
		if err != nil {
			_ = rows.Close()
			return nil, "stored_value", err
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, "rows", err
	}
	if err := rows.Close(); err != nil {
		return nil, "rows", err
	}
	return result, "", nil
}

func validateStoredSlot(slot, core, version, binaryPath, configPath, revisionID, state string) (CoreSlot, error) {
	row := CoreSlot{
		Slot:       Slot(slot),
		Core:       core,
		Version:    version,
		BinaryPath: binaryPath,
		ConfigPath: configPath,
		RevisionID: revisionID,
		State:      SlotState(state),
	}
	switch row.Slot {
	case SlotA, SlotB:
	default:
		return CoreSlot{}, fmt.Errorf("stored slot %q is invalid", slot)
	}
	if row.Core != CoreXray {
		return CoreSlot{}, fmt.Errorf("stored core %q is invalid", core)
	}
	switch row.State {
	case SlotStateEmpty, SlotStateStaged, SlotStateActive, SlotStateStandby, SlotStateFailed:
	default:
		return CoreSlot{}, fmt.Errorf("stored state %q is invalid", state)
	}
	return row, nil
}

func slotRepoPairFailure(phase string, cause error) *derrors.DomainError {
	return derrors.New(CodeSlotRepoPairFailed, "node slot pair read failed").
		WithOp(slotRepoPairOperation).
		WithContext("event", EventSlotRepoPair, "phase", phase).
		WithWrap(cause)
}

func slotRepoPairNotFound(missing string) error {
	return derrors.NotFound(
		"node slot pair is missing",
		slotRepoPairOperation,
		"event", EventSlotRepoPair,
		"phase", "lookup",
		"missing", missing,
	).WithWrap(sql.ErrNoRows)
}

func slotRepoPairConflict(cause error) error {
	return derrors.Conflict(
		"node slot pair violates the active invariant",
		slotRepoPairOperation,
		"event", EventSlotRepoPair,
		"phase", "invariant",
	).WithWrap(cause)
}
