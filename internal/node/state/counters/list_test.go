package counters

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestCounterRepoListFiltersOrdersAndPreservesFields(t *testing.T) {
	db := openCounterListProductionDB(t)
	repo := NewCounterRepo(db)

	seed := []struct {
		scope                          TrafficScope
		uplink, downlink, cycle        int64
		lastRawUplink, lastRawDownlink int64
		bootID                         string
	}{
		{TrafficScope{Type: "outbound", ID: "z"}, 801, 802, 803, 804, 805, "boot-outbound"},
		{TrafficScope{Type: "client", ID: "z"}, 601, 602, 603, 604, 605, "boot-client-z"},
		{TrafficScope{Type: "node", ID: "n"}, 401, 402, 403, 404, 405, "boot-node"},
		{TrafficScope{Type: "client", ID: "a"}, 201, 202, 203, 204, 205, "boot-client-a"},
		{TrafficScope{Type: "inbound", ID: "a"}, 101, 102, 103, 104, 105, "boot-inbound"},
	}
	wantByScope := make(map[TrafficScope]TrafficCounter, len(seed))
	for _, row := range seed {
		committed, err := repo.AddDelta(
			row.scope,
			TrafficDelta{Uplink: row.uplink, Downlink: row.downlink},
			row.cycle,
			row.lastRawUplink,
			row.lastRawDownlink,
			row.bootID,
		)
		if err != nil {
			t.Fatalf("AddDelta(%#v) error = %v", row.scope, err)
		}
		got, err := repo.Get(row.scope)
		if err != nil {
			t.Fatalf("Get(%#v) error = %v", row.scope, err)
		}
		if !reflect.DeepEqual(got, committed) {
			t.Fatalf("Get(%#v) = %#v, want committed %#v", row.scope, got, committed)
		}
		wantByScope[row.scope] = got
	}

	orderedScopes := []TrafficScope{
		{Type: "client", ID: "a"},
		{Type: "client", ID: "z"},
		{Type: "inbound", ID: "a"},
		{Type: "node", ID: "n"},
		{Type: "outbound", ID: "z"},
	}
	all, err := repo.List(CounterFilter{})
	if err != nil {
		t.Fatalf("List(all) error = %v", err)
	}
	if len(all) != len(orderedScopes) {
		t.Fatalf("List(all) length = %d, want %d", len(all), len(orderedScopes))
	}
	for i, scope := range orderedScopes {
		if !reflect.DeepEqual(all[i], wantByScope[scope]) {
			t.Fatalf("List(all)[%d] = %#v, want %#v", i, all[i], wantByScope[scope])
		}
	}

	tests := []struct {
		name   string
		filter CounterFilter
		want   []TrafficScope
	}{
		{
			name:   "scope type",
			filter: CounterFilter{ScopeType: "client"},
			want:   []TrafficScope{{Type: "client", ID: "a"}, {Type: "client", ID: "z"}},
		},
		{
			name:   "scope id",
			filter: CounterFilter{ScopeID: "a"},
			want:   []TrafficScope{{Type: "client", ID: "a"}, {Type: "inbound", ID: "a"}},
		},
		{
			name:   "and",
			filter: CounterFilter{ScopeType: "client", ScopeID: "z"},
			want:   []TrafficScope{{Type: "client", ID: "z"}},
		},
		{
			name:   "exact case and whitespace",
			filter: CounterFilter{ScopeType: " CLIENT ", ScopeID: "a"},
			want:   []TrafficScope{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.List(tt.filter)
			if err != nil {
				t.Fatalf("List(%#v) error = %v", tt.filter, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("List(%#v) length = %d, want %d", tt.filter, len(got), len(tt.want))
			}
			for i, scope := range tt.want {
				if !reflect.DeepEqual(got[i], wantByScope[scope]) {
					t.Fatalf("List(%#v)[%d] = %#v, want %#v", tt.filter, i, got[i], wantByScope[scope])
				}
			}
		})
	}

	empty, err := repo.List(CounterFilter{ScopeType: "missing", ScopeID: "missing"})
	if err != nil {
		t.Fatalf("List(no match) error = %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("List(no match) = %#v, want non-nil empty collection", empty)
	}
}

func TestCounterRepoListPersistsAcrossReopenAndMigrateIsUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	first, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(first): %v", err)
	}
	t.Cleanup(func() { _ = first.Close() })

	firstReport, err := statecore.MigrateStateDB(first)
	if err != nil {
		t.Fatalf("MigrateStateDB(first): %v", err)
	}
	if len(firstReport.Applied) == 0 || firstReport.CurrentVersion == 0 {
		t.Fatalf("first migration report = %#v, want applied production migrations", firstReport)
	}
	scope := TrafficScope{Type: "node", ID: "reopened"}
	want, err := NewCounterRepo(first).AddDelta(scope, TrafficDelta{Uplink: 31, Downlink: 37}, 41, 1001, 2002, "boot-reopen")
	if err != nil {
		t.Fatalf("AddDelta(first): %v", err)
	}
	firstList, err := NewCounterRepo(first).List(CounterFilter{ScopeType: scope.Type, ScopeID: scope.ID})
	if err != nil {
		t.Fatalf("List(first): %v", err)
	}
	if !reflect.DeepEqual(firstList, []TrafficCounter{want}) {
		t.Fatalf("List(first) = %#v, want %#v", firstList, []TrafficCounter{want})
	}
	beforeMigrations := readCounterMigrationState(t, first)
	if err := first.Close(); err != nil {
		t.Fatalf("Close(first): %v", err)
	}

	reopened, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(reopened): %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	reopenReport, err := statecore.MigrateStateDB(reopened)
	if err != nil {
		t.Fatalf("MigrateStateDB(reopened): %v", err)
	}
	if len(reopenReport.Applied) != 0 || reopenReport.CurrentVersion != firstReport.CurrentVersion {
		t.Fatalf("reopen migration report = %#v, want no-op at version %d", reopenReport, firstReport.CurrentVersion)
	}
	afterMigrations := readCounterMigrationState(t, reopened)
	if !reflect.DeepEqual(afterMigrations, beforeMigrations) {
		t.Fatalf("migration state after reopen = %#v, want %#v", afterMigrations, beforeMigrations)
	}

	reopenedRepo := NewCounterRepo(reopened)
	got, err := reopenedRepo.List(CounterFilter{ScopeType: scope.Type, ScopeID: scope.ID})
	if err != nil {
		t.Fatalf("List(reopened) error = %v", err)
	}
	if !reflect.DeepEqual(got, []TrafficCounter{want}) {
		t.Fatalf("List(reopened) = %#v, want %#v", got, []TrafficCounter{want})
	}
	reopenedGet, err := reopenedRepo.Get(scope)
	if err != nil {
		t.Fatalf("Get(reopened) error = %v", err)
	}
	if !reflect.DeepEqual(reopenedGet, want) {
		t.Fatalf("Get(reopened) = %#v, want %#v", reopenedGet, want)
	}
}

func TestCounterRepoListPreservesSQLiteReadAndTimestampCauses(t *testing.T) {
	withoutMigration, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "unmigrated.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(unmigrated): %v", err)
	}
	t.Cleanup(func() { _ = withoutMigration.Close() })

	got, err := NewCounterRepo(withoutMigration).List(CounterFilter{})
	if got != nil {
		t.Fatalf("List(unmigrated) result = %#v, want nil", got)
	}
	assertCounterRepoListFailure(t, err, "query")
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr == nil {
		t.Fatalf("List(unmigrated) error = %T %v, want concrete *sqlite.Error cause", err, err)
	}
	if sqliteErr.Code() != sqlite3.SQLITE_ERROR {
		t.Fatalf("List(unmigrated) sqlite error code = %d, want SQLITE_ERROR (%d)", sqliteErr.Code(), sqlite3.SQLITE_ERROR)
	}

	db := openCounterListProductionDB(t)
	repo := NewCounterRepo(db)
	if _, err := repo.AddDelta(TrafficScope{Type: "client", ID: "valid"}, TrafficDelta{Uplink: 1, Downlink: 2}, 3, 4, 5, "boot-valid"); err != nil {
		t.Fatalf("AddDelta(valid): %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO traffic_counters (
    scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
    last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"node", "invalid-time", 6, 7, 8, 9, 10, "boot-invalid", "not-a-timestamp",
	); err != nil {
		t.Fatalf("seed invalid timestamp: %v", err)
	}

	got, err = repo.List(CounterFilter{})
	if got != nil {
		t.Fatalf("List(invalid timestamp) result = %#v, want nil", got)
	}
	assertCounterRepoListFailure(t, err, "parse_updated_at")
	var parseErr *time.ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("List(invalid timestamp) error = %v, want time.ParseError cause", err)
	}
}

func openCounterListProductionDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if report, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB(): %v", err)
	} else if report.CurrentVersion == 0 {
		t.Fatalf("MigrateStateDB() report = %#v, want production migrations", report)
	}
	return db
}

func readCounterMigrationState(t *testing.T, db *sql.DB) []statecore.AppliedMigration {
	t.Helper()
	rows, err := db.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	defer rows.Close()

	var records []statecore.AppliedMigration
	for rows.Next() {
		var record statecore.AppliedMigration
		if err := rows.Scan(&record.Version, &record.Name); err != nil {
			t.Fatalf("scan schema_migrations: %v", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate schema_migrations: %v", err)
	}
	return records
}

func assertCounterRepoListFailure(t *testing.T, err error, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("List() error = nil, want phase %q failure", wantPhase)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("List() error = %T %v, want DomainError", err, err)
	}
	if domainErr.Code != CodeCounterRepoListFailed || domainErr.Err == nil {
		t.Fatalf("List() DomainError = %#v, want list failure code with cause", domainErr)
	}
	if len(domainErr.Context) < 2 || domainErr.Context[0].Key != "event" || domainErr.Context[0].Value != EventCounterRepoList || domainErr.Context[1].Key != "phase" || domainErr.Context[1].Value != wantPhase {
		t.Fatalf("List() error context = %#v, want event=%q phase=%q", domainErr.Context, EventCounterRepoList, wantPhase)
	}
}
