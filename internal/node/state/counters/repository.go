// Package counters owns the Node-local traffic counter repository.
package counters

import (
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCounterRepoDelta identifies the atomic traffic counter delta
	// operation in Node state diagnostics.
	EventCounterRepoDelta = "COUNTER_REPO_DELTA"
	// CodeCounterRepoDeltaFailed identifies a failed traffic counter delta
	// operation while preserving its database or returned-row cause.
	CodeCounterRepoDeltaFailed derrors.Code = "node.counter_repo_delta_failed"
	operationAddDelta                       = "counters.CounterRepo.AddDelta"
)

// TrafficScope identifies one Node-local traffic counter namespace.
type TrafficScope struct {
	Type string
	ID   string
}

// TrafficDelta contains directional traffic bytes added to a counter.
type TrafficDelta struct {
	Uplink   int64
	Downlink int64
}

// TrafficCounter is the committed Node-local traffic counter state.
type TrafficCounter struct {
	Scope           TrafficScope
	UplinkTotal     int64
	DownlinkTotal   int64
	CycleUsage      int64
	LastRawUplink   int64
	LastRawDownlink int64
	XrayBootID      string
	UpdatedAt       time.Time
}

// CounterRepo binds a caller-owned, already-open and migrated Node state DB.
// It does not open, migrate, configure, or close the database.
type CounterRepo struct {
	db *sql.DB
}

// NewCounterRepo binds db without taking ownership of its lifecycle.
func NewCounterRepo(db *sql.DB) *CounterRepo {
	return &CounterRepo{db: db}
}

const addDeltaSQL = `
INSERT INTO traffic_counters (
    scope_type,
    scope_id,
    uplink_total,
    downlink_total,
    cycle_usage,
    last_raw_uplink,
    last_raw_downlink,
    xray_boot_id,
    updated_at
)
VALUES (?, ?, ?, ?, ? + ?, 0, 0, '', ?)
ON CONFLICT(scope_type, scope_id) DO UPDATE SET
    uplink_total = traffic_counters.uplink_total + excluded.uplink_total,
    downlink_total = traffic_counters.downlink_total + excluded.downlink_total,
    cycle_usage = traffic_counters.cycle_usage + excluded.uplink_total + excluded.downlink_total,
    updated_at = excluded.updated_at
RETURNING
    scope_type,
    scope_id,
    uplink_total,
    downlink_total,
    cycle_usage,
    last_raw_uplink,
    last_raw_downlink,
    xray_boot_id,
    updated_at`

// AddDelta atomically creates or increments the exact scope row and returns
// the row committed by the same SQLite statement. Raw baselines and the Xray
// boot identity are initialized only on first creation and are never changed.
func (r *CounterRepo) AddDelta(scope TrafficScope, delta TrafficDelta) (TrafficCounter, error) {
	if r == nil {
		return TrafficCounter{}, counterRepoDeltaFailure(scope, "dependencies", errors.New("counter repository must not be nil"))
	}
	if r.db == nil {
		return TrafficCounter{}, counterRepoDeltaFailure(scope, "dependencies", errors.New("database must not be nil"))
	}

	updatedAt := time.Now().UTC().Format(time.RFC3339Nano)
	var (
		counter      TrafficCounter
		scopeType    string
		scopeID      string
		xrayBootID   string
		updatedAtRaw string
	)
	err := r.db.QueryRow(
		addDeltaSQL,
		scope.Type,
		scope.ID,
		delta.Uplink,
		delta.Downlink,
		delta.Uplink,
		delta.Downlink,
		updatedAt,
	).Scan(
		&scopeType,
		&scopeID,
		&counter.UplinkTotal,
		&counter.DownlinkTotal,
		&counter.CycleUsage,
		&counter.LastRawUplink,
		&counter.LastRawDownlink,
		&xrayBootID,
		&updatedAtRaw,
	)
	if err != nil {
		return TrafficCounter{}, counterRepoDeltaFailure(scope, "write", err)
	}

	counter.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return TrafficCounter{}, counterRepoDeltaFailure(scope, "return", err)
	}
	counter.Scope = TrafficScope{Type: scopeType, ID: scopeID}
	counter.XrayBootID = xrayBootID

	slog.Debug(
		EventCounterRepoDelta,
		"op", operationAddDelta,
		"scope_type", scope.Type,
		"scope_id", scope.ID,
	)
	return counter, nil
}

func counterRepoDeltaFailure(scope TrafficScope, phase string, cause error) error {
	return derrors.New(CodeCounterRepoDeltaFailed, "traffic counter delta failed").
		WithOp(operationAddDelta).
		WithContext(
			"event", EventCounterRepoDelta,
			"phase", phase,
			"scope_type", scope.Type,
			"scope_id", scope.ID,
		).
		WithWrap(cause)
}
