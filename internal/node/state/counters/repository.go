// Package counters owns the Node-local traffic counter repository.
package counters

import (
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/state/core"
)

const (
	// EventCounterRepoGet identifies the read traffic counter operation in
	// Node state diagnostics.
	EventCounterRepoGet = "COUNTER_REPO_GET"
	// CodeCounterRepoGetFailed identifies a failed traffic counter read
	// operation while preserving its database or returned-row cause.
	CodeCounterRepoGetFailed derrors.Code = "node.counter_repo_get_failed"
	operationGet                          = "counters.CounterRepo.Get"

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

const getCounterSQL = `
SELECT
    scope_type,
    scope_id,
    uplink_total,
    downlink_total,
    cycle_usage,
    last_raw_uplink,
    last_raw_downlink,
    xray_boot_id,
    updated_at
FROM traffic_counters
WHERE scope_type = ? AND scope_id = ?`

// Get reads the exact persisted counter row for scope from the caller-owned,
// already-open and migrated Node state database.
func (r *CounterRepo) Get(scope TrafficScope) (TrafficCounter, error) {
	if r == nil {
		return TrafficCounter{}, counterRepoGetFailure(scope, "dependencies", errors.New("counter repository must not be nil"))
	}
	if r.db == nil {
		return TrafficCounter{}, counterRepoGetFailure(scope, "dependencies", errors.New("database must not be nil"))
	}

	var (
		counter      TrafficCounter
		scopeType    string
		scopeID      string
		xrayBootID   string
		updatedAtRaw string
	)
	err := r.db.QueryRow(getCounterSQL, scope.Type, scope.ID).Scan(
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
	if errors.Is(err, sql.ErrNoRows) {
		return TrafficCounter{}, counterRepoGetNotFound(scope, err)
	}
	if err != nil {
		return TrafficCounter{}, counterRepoGetFailure(scope, "read", err)
	}

	counter.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return TrafficCounter{}, counterRepoGetFailure(scope, "parse_updated_at", err)
	}
	counter.Scope = TrafficScope{Type: scopeType, ID: scopeID}
	counter.XrayBootID = xrayBootID

	slog.Debug(
		EventCounterRepoGet,
		"op", operationGet,
		"scope_type", scope.Type,
		"scope_id", scope.ID,
	)
	return counter, nil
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
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(scope_type, scope_id) DO UPDATE SET
    uplink_total = traffic_counters.uplink_total + excluded.uplink_total,
    downlink_total = traffic_counters.downlink_total + excluded.downlink_total,
    cycle_usage = traffic_counters.cycle_usage + excluded.cycle_usage,
    last_raw_uplink = excluded.last_raw_uplink,
    last_raw_downlink = excluded.last_raw_downlink,
    xray_boot_id = excluded.xray_boot_id,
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

// ForwardedTraffic contains byte counts observed independently on the
// authenticated inbound and the original outbound sides of one transfer.
type ForwardedTraffic struct {
	Inbound  TrafficDelta
	Outbound TrafficDelta
}

// AddForwardedTraffic commits all scopes for a transfer together. The
// caller's continuous owner sets the mode and resolves the stable IDs before
// admitting the connection. This data plane has no resettable raw counter.
func (r *CounterRepo) AddForwardedTraffic(nodeID, clientID, inboundID, outboundID string, observed ForwardedTraffic, cycleDelta int64) error {
	updatedAt := time.Now().UTC().Format(time.RFC3339Nano)
	return core.WithStateTx(r.db, func(tx *sql.Tx) error {
		inbound := observed.Inbound.Uplink + observed.Inbound.Downlink
		outbound := observed.Outbound.Uplink + observed.Outbound.Downlink
		deltas := []struct {
			scope TrafficScope
			bytes TrafficDelta
			cycle int64
		}{
			{TrafficScope{Type: "client", ID: clientID}, observed.Inbound, inbound},
			{TrafficScope{Type: "inbound", ID: inboundID}, observed.Inbound, inbound},
			{TrafficScope{Type: "outbound", ID: outboundID}, observed.Outbound, outbound},
			{TrafficScope{Type: "node", ID: nodeID}, TrafficDelta{Uplink: inbound, Downlink: outbound}, cycleDelta},
		}
		for _, delta := range deltas {
			if delta.bytes == (TrafficDelta{}) {
				continue
			}
			if _, err := tx.Exec(addForwardedTrafficSQL, delta.scope.Type, delta.scope.ID,
				delta.bytes.Uplink, delta.bytes.Downlink, delta.cycle, updatedAt); err != nil {
				return counterRepoDeltaFailure(delta.scope, "write", err)
			}
		}
		return nil
	})
}

const addForwardedTrafficSQL = `
INSERT INTO traffic_counters (
    scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
    last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
) VALUES (?, ?, ?, ?, ?, 0, 0, 'sing-box:forwarded', ?)
ON CONFLICT(scope_type, scope_id) DO UPDATE SET
    uplink_total = traffic_counters.uplink_total + excluded.uplink_total,
    downlink_total = traffic_counters.downlink_total + excluded.downlink_total,
    cycle_usage = traffic_counters.cycle_usage + excluded.cycle_usage,
    updated_at = excluded.updated_at`

// AddDelta atomically creates or increments the exact scope row and returns
// the row committed by the same SQLite statement.
func (r *CounterRepo) AddDelta(scope TrafficScope, directionalDelta TrafficDelta, cycleDelta, rawUplink, rawDownlink int64, xrayBootID string) (TrafficCounter, error) {
	if r == nil {
		return TrafficCounter{}, counterRepoDeltaFailure(scope, "dependencies", errors.New("counter repository must not be nil"))
	}
	if r.db == nil {
		return TrafficCounter{}, counterRepoDeltaFailure(scope, "dependencies", errors.New("database must not be nil"))
	}

	updatedAt := time.Now().UTC().Format(time.RFC3339Nano)
	var (
		counter            TrafficCounter
		scopeType          string
		scopeID            string
		returnedXrayBootID string
		updatedAtRaw       string
	)
	err := r.db.QueryRow(
		addDeltaSQL,
		scope.Type,
		scope.ID,
		directionalDelta.Uplink,
		directionalDelta.Downlink,
		cycleDelta,
		rawUplink,
		rawDownlink,
		xrayBootID,
		updatedAt,
	).Scan(
		&scopeType,
		&scopeID,
		&counter.UplinkTotal,
		&counter.DownlinkTotal,
		&counter.CycleUsage,
		&counter.LastRawUplink,
		&counter.LastRawDownlink,
		&returnedXrayBootID,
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
	counter.XrayBootID = returnedXrayBootID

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

func counterRepoGetNotFound(scope TrafficScope, cause error) error {
	return derrors.NotFound(
		"traffic counter not found",
		operationGet,
		"event", EventCounterRepoGet,
		"phase", "lookup",
		"scope_type", scope.Type,
		"scope_id", scope.ID,
	).WithWrap(cause)
}

func counterRepoGetFailure(scope TrafficScope, phase string, cause error) error {
	return derrors.New(CodeCounterRepoGetFailed, "traffic counter get failed").
		WithOp(operationGet).
		WithContext(
			"event", EventCounterRepoGet,
			"phase", phase,
			"scope_type", scope.Type,
			"scope_id", scope.ID,
		).
		WithWrap(cause)
}
