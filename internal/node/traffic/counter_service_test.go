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
	repo := counters.NewCounterRepo(db)
	service := traffic.NewCounterService(repo)
	scope := counters.TrafficScope{Type: "client", ID: "client-a"}

	if _, err := service.ApplyCounterDelta(scope, counters.TrafficDelta{Uplink: 11, Downlink: 7}, 101, 202, "boot-a"); err != nil {
		t.Fatalf("first ApplyCounterDelta() error = %v", err)
	}

	got, err := service.ApplyCounterDelta(scope, counters.TrafficDelta{Uplink: 13, Downlink: 17}, 303, 404, "boot-b")
	if err != nil {
		t.Fatalf("second ApplyCounterDelta() error = %v", err)
	}
	if got.Scope != scope {
		t.Fatalf("ApplyCounterDelta() scope = %#v, want %#v", got.Scope, scope)
	}
	if got.UplinkTotal != 24 || got.DownlinkTotal != 24 || got.CycleUsage != 48 {
		t.Fatalf("ApplyCounterDelta() committed totals = (%d, %d, %d), want (24, 24, 48)", got.UplinkTotal, got.DownlinkTotal, got.CycleUsage)
	}
	if got.LastRawUplink != 303 || got.LastRawDownlink != 404 || got.XrayBootID != "boot-b" {
		t.Fatalf("ApplyCounterDelta() committed raw state = (%d, %d, %q), want (303, 404, %q)", got.LastRawUplink, got.LastRawDownlink, got.XrayBootID, "boot-b")
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("ApplyCounterDelta() committed UpdatedAt is zero")
	}

	persisted, err := repo.Get(scope)
	if err != nil {
		t.Fatalf("read persisted counter: %v", err)
	}
	if persisted != got {
		t.Fatalf("persisted counter = %#v, returned = %#v", persisted, got)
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
		0,
		0,
		"",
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
	if len(definitions) == 0 {
		t.Fatal("traffic migration definitions = 0, want canonical traffic migrations")
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin traffic migration: %v", err)
	}
	for _, definition := range definitions {
		if err := definition.Up(tx); err != nil {
			_ = tx.Rollback()
			t.Fatalf("apply traffic migration %d (%s): %v", definition.Version, definition.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit traffic migration: %v", err)
	}
	return db
}
