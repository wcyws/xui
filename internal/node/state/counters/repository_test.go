package counters

import (
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestCounterRepoAddDelta_CreatesAndReturnsCommittedState(t *testing.T) {
	db := openCounterTestDB(t)
	repo := NewCounterRepo(db)
	scope := TrafficScope{Type: "client", ID: "client-a"}

	got, err := repo.AddDelta(scope, TrafficDelta{Uplink: 11, Downlink: 7})
	if err != nil {
		t.Fatalf("AddDelta() error = %v", err)
	}
	if got.Scope != scope {
		t.Fatalf("AddDelta() scope = %#v, want %#v", got.Scope, scope)
	}
	if got.UplinkTotal != 11 || got.DownlinkTotal != 7 || got.CycleUsage != 18 {
		t.Fatalf("AddDelta() totals = (%d, %d, %d), want (11, 7, 18)", got.UplinkTotal, got.DownlinkTotal, got.CycleUsage)
	}
	if got.LastRawUplink != 0 || got.LastRawDownlink != 0 || got.XrayBootID != "" {
		t.Fatalf("AddDelta() initialized raw state = (%d, %d, %q), want zero values", got.LastRawUplink, got.LastRawDownlink, got.XrayBootID)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("AddDelta() UpdatedAt is zero")
	}

	persisted := readCounter(t, db, scope)
	if persisted != got {
		t.Fatalf("persisted counter = %#v, returned = %#v", persisted, got)
	}
}

func TestCounterRepoAddDelta_AccumulatesAndPreservesRawIdentity(t *testing.T) {
	db := openCounterTestDB(t)
	repo := NewCounterRepo(db)
	scope := TrafficScope{Type: "inbound", ID: "inbound-a"}

	if _, err := repo.AddDelta(scope, TrafficDelta{Uplink: 5, Downlink: 3}); err != nil {
		t.Fatalf("first AddDelta() error = %v", err)
	}
	if _, err := db.Exec(
		`UPDATE traffic_counters SET last_raw_uplink = ?, last_raw_downlink = ?, xray_boot_id = ? WHERE scope_type = ? AND scope_id = ?`,
		101,
		202,
		"boot-a",
		scope.Type,
		scope.ID,
	); err != nil {
		t.Fatalf("seed raw identity: %v", err)
	}

	got, err := repo.AddDelta(scope, TrafficDelta{Uplink: 13, Downlink: 17})
	if err != nil {
		t.Fatalf("second AddDelta() error = %v", err)
	}
	want := TrafficCounter{
		Scope:           scope,
		UplinkTotal:     18,
		DownlinkTotal:   20,
		CycleUsage:      38,
		LastRawUplink:   101,
		LastRawDownlink: 202,
		XrayBootID:      "boot-a",
	}
	if got.Scope != want.Scope || got.UplinkTotal != want.UplinkTotal || got.DownlinkTotal != want.DownlinkTotal || got.CycleUsage != want.CycleUsage || got.LastRawUplink != want.LastRawUplink || got.LastRawDownlink != want.LastRawDownlink || got.XrayBootID != want.XrayBootID || got.UpdatedAt.IsZero() {
		t.Fatalf("second AddDelta() = %#v, want values %#v with non-zero UpdatedAt", got, want)
	}
}

func TestCounterRepoAddDelta_IsolatesExactScopes(t *testing.T) {
	db := openCounterTestDB(t)
	repo := NewCounterRepo(db)

	firstScope := TrafficScope{Type: "node", ID: "same-id"}
	secondScope := TrafficScope{Type: "client", ID: "same-id"}
	if _, err := repo.AddDelta(firstScope, TrafficDelta{Uplink: 2, Downlink: 3}); err != nil {
		t.Fatalf("first scope AddDelta() error = %v", err)
	}
	if _, err := repo.AddDelta(secondScope, TrafficDelta{Uplink: 7, Downlink: 11}); err != nil {
		t.Fatalf("second scope AddDelta() error = %v", err)
	}

	if got := readCounter(t, db, firstScope); got.UplinkTotal != 2 || got.DownlinkTotal != 3 || got.CycleUsage != 5 {
		t.Fatalf("first scope counter = %#v, want (2, 3, 5)", got)
	}
	if got := readCounter(t, db, secondScope); got.UplinkTotal != 7 || got.DownlinkTotal != 11 || got.CycleUsage != 18 {
		t.Fatalf("second scope counter = %#v, want (7, 11, 18)", got)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM traffic_counters`).Scan(&count); err != nil {
		t.Fatalf("count traffic counters: %v", err)
	}
	if count != 2 {
		t.Fatalf("traffic counter row count = %d, want 2", count)
	}
}

func TestCounterRepoAddDelta_ConcurrentCallsDoNotLoseDeltas(t *testing.T) {
	db := openCounterTestDB(t)
	db.SetMaxOpenConns(16)
	repo := NewCounterRepo(db)
	scope := TrafficScope{Type: "outbound", ID: "outbound-a"}
	const calls = 32

	var wg sync.WaitGroup
	errs := make(chan error, calls)
	for range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.AddDelta(scope, TrafficDelta{Uplink: 1, Downlink: 2})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent AddDelta() error = %v", err)
		}
	}

	got := readCounter(t, db, scope)
	if got.UplinkTotal != calls || got.DownlinkTotal != calls*2 || got.CycleUsage != calls*3 {
		t.Fatalf("concurrent counter = %#v, want totals (%d, %d, %d)", got, calls, calls*2, calls*3)
	}
}

func TestCounterRepoAddDelta_PersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	first, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(first): %v", err)
	}
	applyTrafficMigration(t, first)
	if _, err := NewCounterRepo(first).AddDelta(TrafficScope{Type: "node", ID: "node-a"}, TrafficDelta{Uplink: 23, Downlink: 29}); err != nil {
		t.Fatalf("first AddDelta() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(reopened): %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	scope := TrafficScope{Type: "node", ID: "node-a"}
	got, err := NewCounterRepo(reopened).AddDelta(scope, TrafficDelta{Uplink: 31, Downlink: 37})
	if err != nil {
		t.Fatalf("reopened AddDelta() error = %v", err)
	}
	if got.UplinkTotal != 54 || got.DownlinkTotal != 66 || got.CycleUsage != 120 {
		t.Fatalf("reopened counter = %#v, want totals (54, 66, 120)", got)
	}
	if persisted := readCounter(t, reopened, scope); persisted != got {
		t.Fatalf("reopened persisted counter = %#v, returned = %#v", persisted, got)
	}
}

func TestCounterRepoAddDelta_PreservesDatabaseCause(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = NewCounterRepo(db).AddDelta(TrafficScope{Type: "node", ID: "node-a"}, TrafficDelta{Uplink: 1})
	if err == nil {
		t.Fatal("AddDelta() error = nil on database without traffic migration")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("AddDelta() error = %T %v, want DomainError", err, err)
	}
	if domainErr.Code != CodeCounterRepoDeltaFailed || domainErr.Err == nil {
		t.Fatalf("AddDelta() DomainError = %#v, want failed code with cause", domainErr)
	}
	if domainErr.Context[0].Key != "event" || domainErr.Context[0].Value != EventCounterRepoDelta {
		t.Fatalf("AddDelta() error context = %#v, want event %q", domainErr.Context, EventCounterRepoDelta)
	}
}

func TestCounterRepoGetReadsExactScopeAndAllPersistedFields(t *testing.T) {
	db := openCounterTestDB(t)
	target := TrafficScope{Type: "client", ID: "same-id"}
	adjacent := TrafficScope{Type: "node", ID: "same-id"}
	const targetUpdatedAtRaw = "2026-08-24T12:13:14.123456789Z"

	for _, row := range []struct {
		scope                          TrafficScope
		uplink, downlink, cycle        int64
		lastRawUplink, lastRawDownlink int64
		bootID, updatedAt              string
	}{
		{target, 101, 202, 303, 404, 505, "boot-target", targetUpdatedAtRaw},
		{adjacent, 1, 2, 3, 4, 5, "boot-adjacent", "2026-08-24T01:02:03Z"},
	} {
		_, err := db.Exec(`
INSERT INTO traffic_counters (
    scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
    last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row.scope.Type,
			row.scope.ID,
			row.uplink,
			row.downlink,
			row.cycle,
			row.lastRawUplink,
			row.lastRawDownlink,
			row.bootID,
			row.updatedAt,
		)
		if err != nil {
			t.Fatalf("seed %s/%s: %v", row.scope.Type, row.scope.ID, err)
		}
	}

	updatedAt, err := time.Parse(time.RFC3339Nano, targetUpdatedAtRaw)
	if err != nil {
		t.Fatalf("parse expected updated_at: %v", err)
	}
	want := TrafficCounter{
		Scope:           target,
		UplinkTotal:     101,
		DownlinkTotal:   202,
		CycleUsage:      303,
		LastRawUplink:   404,
		LastRawDownlink: 505,
		XrayBootID:      "boot-target",
		UpdatedAt:       updatedAt,
	}

	got, err := NewCounterRepo(db).Get(target)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != want {
		t.Fatalf("Get() = %#v, want %#v", got, want)
	}
}

func TestCounterRepoGetNotFoundPreservesIdentityAndCause(t *testing.T) {
	db := openCounterTestDB(t)
	scope := TrafficScope{Type: "client", ID: "missing"}

	got, err := NewCounterRepo(db).Get(scope)
	if got != (TrafficCounter{}) {
		t.Fatalf("Get() result = %#v, want zero value", got)
	}
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Get() error = %v, want not-found identity", err)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Get() error = %v, want sql.ErrNoRows cause", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("Get() error = %T %v, want DomainError", err, err)
	}
	if domainErr.Code != derrors.CodeNotFound || domainErr.Err == nil {
		t.Fatalf("Get() DomainError = %#v, want not-found code with cause", domainErr)
	}
	if len(domainErr.Context) < 2 || domainErr.Context[0].Key != "event" || domainErr.Context[0].Value != EventCounterRepoGet || domainErr.Context[1].Key != "phase" || domainErr.Context[1].Value != "lookup" {
		t.Fatalf("Get() error context = %#v, want event/lookup", domainErr.Context)
	}
}

func TestCounterRepoGetPreservesDatabaseCause(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = NewCounterRepo(db).Get(TrafficScope{Type: "node", ID: "node-a"})
	if err == nil {
		t.Fatal("Get() error = nil on database without traffic migration")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("Get() error = %T %v, want DomainError", err, err)
	}
	if domainErr.Code != CodeCounterRepoGetFailed || domainErr.Err == nil {
		t.Fatalf("Get() DomainError = %#v, want failed code with cause", domainErr)
	}
	if domainErr.Context[0].Key != "event" || domainErr.Context[0].Value != EventCounterRepoGet {
		t.Fatalf("Get() error context = %#v, want event %q", domainErr.Context, EventCounterRepoGet)
	}
}

func TestCounterRepoGetPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	first, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(first): %v", err)
	}
	t.Cleanup(func() { _ = first.Close() })
	applyTrafficMigration(t, first)
	scope := TrafficScope{Type: "outbound", ID: "outbound-a"}
	if _, err := NewCounterRepo(first).AddDelta(scope, TrafficDelta{Uplink: 23, Downlink: 29}); err != nil {
		t.Fatalf("seed AddDelta() error = %v", err)
	}
	const updatedAtRaw = "2026-08-24T15:16:17.123456789Z"
	if _, err := first.Exec(`
UPDATE traffic_counters
SET uplink_total = ?, downlink_total = ?, cycle_usage = ?,
    last_raw_uplink = ?, last_raw_downlink = ?, xray_boot_id = ?, updated_at = ?
WHERE scope_type = ? AND scope_id = ?`,
		231,
		293,
		524,
		701,
		809,
		"boot-reopened",
		updatedAtRaw,
		scope.Type,
		scope.ID,
	); err != nil {
		t.Fatalf("seed persisted counter: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(reopened): %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		t.Fatalf("parse expected updated_at: %v", err)
	}
	want := TrafficCounter{
		Scope:           scope,
		UplinkTotal:     231,
		DownlinkTotal:   293,
		CycleUsage:      524,
		LastRawUplink:   701,
		LastRawDownlink: 809,
		XrayBootID:      "boot-reopened",
		UpdatedAt:       updatedAt,
	}

	got, err := NewCounterRepo(reopened).Get(scope)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}
	if got != want {
		t.Fatalf("Get() after reopen = %#v, want %#v", got, want)
	}
}

func openCounterTestDB(t *testing.T) *sql.DB {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	applyTrafficMigration(t, db)
	return db
}

func applyTrafficMigration(t *testing.T, db *sql.DB) {
	t.Helper()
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
}

func readCounter(t *testing.T, db *sql.DB, scope TrafficScope) TrafficCounter {
	t.Helper()
	var (
		counter      TrafficCounter
		scopeType    string
		scopeID      string
		xrayBootID   string
		updatedAtRaw string
	)
	err := db.QueryRow(`
SELECT scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
       last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
FROM traffic_counters
WHERE scope_type = ? AND scope_id = ?`, scope.Type, scope.ID).Scan(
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
		t.Fatalf("read counter %s/%s: %v", scope.Type, scope.ID, err)
	}
	counter.Scope = TrafficScope{Type: scopeType, ID: scopeID}
	counter.XrayBootID = xrayBootID
	counter.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		t.Fatalf("parse counter updated_at %q: %v", updatedAtRaw, err)
	}
	return counter
}
