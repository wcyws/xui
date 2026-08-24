package traffic_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/traffic"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestCounterServiceApplyCounterDelta_PersistsAndReturnsCommittedCounter(t *testing.T) {
	db := openTrafficCounterTestDB(t)
	service := traffic.NewCounterService(counters.NewCounterRepo(db))
	scope := counters.TrafficScope{Type: "client", ID: "client-a"}

	if _, err := service.ApplyCounterDelta(scope, counters.TrafficDelta{Uplink: 11, Downlink: 7}); err != nil {
		t.Fatalf("first ApplyCounterDelta() error = %v", err)
	}

	got, err := service.ApplyCounterDelta(scope, counters.TrafficDelta{Uplink: 13, Downlink: 17})
	if err != nil {
		t.Fatalf("second ApplyCounterDelta() error = %v", err)
	}
	if got.Scope != scope {
		t.Fatalf("ApplyCounterDelta() scope = %#v, want %#v", got.Scope, scope)
	}
	if got.UplinkTotal != 24 || got.DownlinkTotal != 24 || got.CycleUsage != 48 {
		t.Fatalf("ApplyCounterDelta() committed totals = (%d, %d, %d), want (24, 24, 48)", got.UplinkTotal, got.DownlinkTotal, got.CycleUsage)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("ApplyCounterDelta() committed UpdatedAt is zero")
	}

	var (
		scopeType     string
		scopeID       string
		uplinkTotal   int64
		downlinkTotal int64
		cycleUsage    int64
		counterRows   int
	)
	if err := db.QueryRow(`
SELECT scope_type, scope_id, uplink_total, downlink_total, cycle_usage
FROM traffic_counters
WHERE scope_type = ? AND scope_id = ?`, scope.Type, scope.ID).Scan(
		&scopeType,
		&scopeID,
		&uplinkTotal,
		&downlinkTotal,
		&cycleUsage,
	); err != nil {
		t.Fatalf("read persisted counter: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM traffic_counters`).Scan(&counterRows); err != nil {
		t.Fatalf("count persisted counters: %v", err)
	}
	if scopeType != scope.Type || scopeID != scope.ID || uplinkTotal != got.UplinkTotal || downlinkTotal != got.DownlinkTotal || cycleUsage != got.CycleUsage || counterRows != 1 {
		t.Fatalf("persisted counter = (%s, %s, %d, %d, %d), rows = %d; returned = %#v", scopeType, scopeID, uplinkTotal, downlinkTotal, cycleUsage, counterRows, got)
	}
}

func TestCounterServiceApplyCounterDelta_PreservesRepositoryError(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	service := traffic.NewCounterService(counters.NewCounterRepo(db))
	_, err = service.ApplyCounterDelta(
		counters.TrafficScope{Type: "node", ID: "node-a"},
		counters.TrafficDelta{Uplink: 1},
	)
	if err == nil {
		t.Fatal("ApplyCounterDelta() error = nil on database without traffic migration")
	}

	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("ApplyCounterDelta() error = %T %v, want DomainError", err, err)
	}
	if domainErr.Code != counters.CodeCounterRepoDeltaFailed || domainErr.Err == nil {
		t.Fatalf("ApplyCounterDelta() DomainError = %#v, want repository code with cause", domainErr)
	}
	if !errors.Is(err, domainErr.Err) {
		t.Fatalf("ApplyCounterDelta() error does not preserve repository cause: %v", err)
	}
	if domainErr.Op != "counters.CounterRepo.AddDelta" {
		t.Fatalf("ApplyCounterDelta() operation = %q, want counters.CounterRepo.AddDelta", domainErr.Op)
	}
}

func openTrafficCounterTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	definitions := trafficmigrations.Definitions()
	if len(definitions) != 1 {
		t.Fatalf("traffic migration definitions = %d, want 1", len(definitions))
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin traffic migration: %v", err)
	}
	if err := definitions[0].Up(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("apply traffic migration: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit traffic migration: %v", err)
	}
	return db
}
