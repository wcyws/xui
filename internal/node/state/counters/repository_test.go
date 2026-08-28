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

	got, err := repo.AddDelta(scope, TrafficDelta{Uplink: 11, Downlink: 7}, 99, 101, 202, "boot-a")
	if err != nil {
		t.Fatalf("AddDelta() error = %v", err)
	}
	if got.Scope != scope {
		t.Fatalf("AddDelta() scope = %#v, want %#v", got.Scope, scope)
	}
	if got.UplinkTotal != 11 || got.DownlinkTotal != 7 || got.CycleUsage != 99 {
		t.Fatalf("AddDelta() totals = (%d, %d, %d), want (11, 7, 99)", got.UplinkTotal, got.DownlinkTotal, got.CycleUsage)
	}
	if got.LastRawUplink != 101 || got.LastRawDownlink != 202 || got.XrayBootID != "boot-a" {
		t.Fatalf("AddDelta() raw state = (%d, %d, %q), want (101, 202, %q)", got.LastRawUplink, got.LastRawDownlink, got.XrayBootID, "boot-a")
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("AddDelta() UpdatedAt is zero")
	}

	persisted := readCounter(t, db, scope)
	if persisted != got {
		t.Fatalf("persisted counter = %#v, returned = %#v", persisted, got)
	}
}

func TestCounterRepoAddDelta_AccumulatesAndReplacesRawIdentity(t *testing.T) {
	db := openCounterTestDB(t)
	repo := NewCounterRepo(db)
	scope := TrafficScope{Type: "inbound", ID: "inbound-a"}

	if _, err := repo.AddDelta(scope, TrafficDelta{Uplink: 5, Downlink: 3}, 41, 101, 202, "boot-a"); err != nil {
		t.Fatalf("first AddDelta() error = %v", err)
	}

	got, err := repo.AddDelta(scope, TrafficDelta{Uplink: 13, Downlink: 17}, 59, 303, 404, "boot-b")
	if err != nil {
		t.Fatalf("second AddDelta() error = %v", err)
	}
	want := TrafficCounter{
		Scope:           scope,
		UplinkTotal:     18,
		DownlinkTotal:   20,
		CycleUsage:      100,
		LastRawUplink:   303,
		LastRawDownlink: 404,
		XrayBootID:      "boot-b",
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
	if _, err := repo.AddDelta(firstScope, TrafficDelta{Uplink: 2, Downlink: 3}, 101, 0, 0, ""); err != nil {
		t.Fatalf("first scope AddDelta() error = %v", err)
	}
	if _, err := repo.AddDelta(secondScope, TrafficDelta{Uplink: 7, Downlink: 11}, 202, 0, 0, ""); err != nil {
		t.Fatalf("second scope AddDelta() error = %v", err)
	}

	if got := readCounter(t, db, firstScope); got.UplinkTotal != 2 || got.DownlinkTotal != 3 || got.CycleUsage != 101 {
		t.Fatalf("first scope counter = %#v, want (2, 3, 101)", got)
	}
	if got := readCounter(t, db, secondScope); got.UplinkTotal != 7 || got.DownlinkTotal != 11 || got.CycleUsage != 202 {
		t.Fatalf("second scope counter = %#v, want (7, 11, 202)", got)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM traffic_counters`).Scan(&count); err != nil {
		t.Fatalf("count traffic counters: %v", err)
	}
	if count != 2 {
		t.Fatalf("traffic counter row count = %d, want 2", count)
	}
}

func TestCounterRepoAddDelta_PersistsNodeUsageShapesIndependently(t *testing.T) {
	db := openCounterTestDB(t)
	repo := NewCounterRepo(db)
	directionalDelta := TrafficDelta{Uplink: 40, Downlink: 30}

	tests := []struct {
		name       string
		scope      TrafficScope
		cycleDelta int64
	}{
		{name: "max in out", scope: TrafficScope{Type: "node", ID: "max"}, cycleDelta: 40},
		{name: "sum in out", scope: TrafficScope{Type: "node", ID: "sum"}, cycleDelta: 70},
		{name: "outbound only", scope: TrafficScope{Type: "node", ID: "outbound"}, cycleDelta: 30},
		{name: "non-node directional sum", scope: TrafficScope{Type: "client", ID: "client"}, cycleDelta: 70},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.AddDelta(tt.scope, directionalDelta, tt.cycleDelta, 401, 302, "boot-shapes")
			if err != nil {
				t.Fatalf("AddDelta() error = %v", err)
			}
			if got.UplinkTotal != directionalDelta.Uplink || got.DownlinkTotal != directionalDelta.Downlink {
				t.Fatalf("AddDelta() directional totals = (%d, %d), want (%d, %d)", got.UplinkTotal, got.DownlinkTotal, directionalDelta.Uplink, directionalDelta.Downlink)
			}
			if got.CycleUsage != tt.cycleDelta {
				t.Fatalf("AddDelta() cycle usage = %d, want %d", got.CycleUsage, tt.cycleDelta)
			}
		})
	}
}

func TestCounterRepoAddDelta_FailedStatementLeavesExistingRowUnchanged(t *testing.T) {
	db := openCounterTestDB(t)
	repo := NewCounterRepo(db)
	scope := TrafficScope{Type: "node", ID: "node-a"}
	if _, err := repo.AddDelta(scope, TrafficDelta{Uplink: 10, Downlink: 20}, 30, 100, 200, "boot-a"); err != nil {
		t.Fatalf("seed AddDelta() error = %v", err)
	}
	want := readCounter(t, db, scope)

	_, err := repo.AddDelta(TrafficScope{Type: "invalid", ID: "bad"}, TrafficDelta{Uplink: 900, Downlink: 800}, 700, 600, 500, "boot-b")
	if err == nil {
		t.Fatal("AddDelta() error = nil for invalid scope")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("AddDelta() error = %T %v, want wrapped database cause", err, err)
	}

	if got := readCounter(t, db, scope); got != want {
		t.Fatalf("existing row after failed AddDelta() = %#v, want unchanged %#v", got, want)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM traffic_counters`).Scan(&count); err != nil {
		t.Fatalf("count traffic counters: %v", err)
	}
	if count != 1 {
		t.Fatalf("traffic counter row count after failed AddDelta() = %d, want 1", count)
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
			_, err := repo.AddDelta(scope, TrafficDelta{Uplink: 1, Downlink: 2}, 3, 0, 0, "")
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
	if _, err := NewCounterRepo(first).AddDelta(TrafficScope{Type: "node", ID: "node-a"}, TrafficDelta{Uplink: 23, Downlink: 29}, 101, 0, 0, ""); err != nil {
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
	got, err := NewCounterRepo(reopened).AddDelta(scope, TrafficDelta{Uplink: 31, Downlink: 37}, 103, 0, 0, "")
	if err != nil {
		t.Fatalf("reopened AddDelta() error = %v", err)
	}
	if got.UplinkTotal != 54 || got.DownlinkTotal != 66 || got.CycleUsage != 204 {
		t.Fatalf("reopened counter = %#v, want totals (54, 66, 204)", got)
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

	_, err = NewCounterRepo(db).AddDelta(TrafficScope{Type: "node", ID: "node-a"}, TrafficDelta{Uplink: 1}, 7, 0, 0, "")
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
	if _, err := NewCounterRepo(first).AddDelta(scope, TrafficDelta{Uplink: 23, Downlink: 29}, 52, 701, 809, "boot-first"); err != nil {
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
