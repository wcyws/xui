package enforcement

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/trafficpolicy"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
	"modernc.org/sqlite"
)

func TestEnforcementRepoGet_ExactLatestReadOnlyAndReopened(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db := openMigratedStateDB(t, path)
	repo := NewEnforcementRepo(db)

	counterScope := counters.TrafficScope{Type: "node", ID: "node-a"}
	wantCounter, err := counters.NewCounterRepo(db).AddDelta(counterScope, counters.TrafficDelta{Uplink: 11, Downlink: 7}, 18, 30, 40, "boot-a")
	if err != nil {
		t.Fatalf("seed counter: %v", err)
	}
	wantPolicy := contractpolicy.TrafficPolicyDocument{
		NodeUsageMode:      contractpolicy.NodeUsageModeMaxInOut,
		ClientIdentities:   []contractpolicy.ClientTrafficIdentity{},
		InboundIdentities:  []contractpolicy.TaggedTrafficIdentity{},
		OutboundIdentities: []contractpolicy.TaggedTrafficIdentity{},
	}
	if err := trafficpolicy.NewRepository(db).ReplaceCurrentTrafficPolicy(context.Background(), wantPolicy); err != nil {
		t.Fatalf("seed collection policy: %v", err)
	}

	clientScope := counters.TrafficScope{Type: "client", ID: " client-a "}
	sameIDOtherType := counters.TrafficScope{Type: "node", ID: " client-a "}
	otherID := counters.TrafficScope{Type: "client", ID: "client-b"}
	blocked := EnforcementState{Scope: clientScope, Allowed: false, Reason: "quota_exhausted"}
	for _, state := range []EnforcementState{
		blocked,
		{Scope: sameIDOtherType, Allowed: false, Reason: "node_limit"},
		{Scope: otherID, Allowed: true, Reason: "eligible"},
	} {
		if err := repo.Upsert(state); err != nil {
			t.Fatalf("seed Upsert(%#v): %v", state, err)
		}
	}
	if got, err := repo.Get(clientScope); err != nil || got != blocked {
		t.Fatalf("Get(blocked) = %#v, %v; want %#v", got, err, blocked)
	}

	missing := counters.TrafficScope{Type: "client", ID: "client-a"}
	gotMissing, err := repo.Get(missing)
	if gotMissing != (EnforcementState{}) || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Get(missing) = %#v, %v; want zero and identifiable NotFound/ErrNoRows", gotMissing, err)
	}
	var notFound *derrors.DomainError
	if !errors.As(err, &notFound) || notFound.Op != operationGet || !reflect.DeepEqual(notFound.Context, []derrors.KeyValue{
		{Key: "event", Value: EventEnforcementRepoGet},
		{Key: "phase", Value: "lookup"},
		{Key: "scope_type", Value: missing.Type},
		{Key: "scope_id", Value: missing.ID},
	}) {
		t.Fatalf("Get(missing) context = %#v; want original scope and lookup phase", notFound)
	}

	latest := EnforcementState{Scope: clientScope, Allowed: true, Reason: "quota_reset"}
	if err := repo.Upsert(latest); err != nil {
		t.Fatalf("Upsert(latest): %v", err)
	}
	beforeRows := readEnforcementStates(t, db)
	for _, want := range []EnforcementState{
		latest,
		{Scope: sameIDOtherType, Allowed: false, Reason: "node_limit"},
		{Scope: otherID, Allowed: true, Reason: "eligible"},
	} {
		if got, err := repo.Get(want.Scope); err != nil || got != want {
			t.Fatalf("Get(%#v) = %#v, %v; want %#v", want.Scope, got, err, want)
		}
	}
	if afterRows := readEnforcementStates(t, db); !reflect.DeepEqual(afterRows, beforeRows) {
		t.Fatalf("Get changed enforcement rows: before %#v, after %#v", beforeRows, afterRows)
	}
	if got, err := counters.NewCounterRepo(db).Get(counterScope); err != nil || got != wantCounter {
		t.Fatalf("counter after Get = %#v, %v; want %#v", got, err, wantCounter)
	}
	if got, err := trafficpolicy.NewRepository(db).CurrentTrafficCollectionPolicy(context.Background()); err != nil || !reflect.DeepEqual(got, wantPolicy) {
		t.Fatalf("policy after Get = %#v, %v; want %#v", got, err, wantPolicy)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}
	reopened := openMigratedStateDB(t, path)
	t.Cleanup(func() { _ = reopened.Close() })
	if got, err := NewEnforcementRepo(reopened).Get(clientScope); err != nil || got != latest {
		t.Fatalf("Get(reopened) = %#v, %v; want %#v", got, err, latest)
	}
}

func TestEnforcementRepoGet_SQLiteSelectFailurePreservesCause(t *testing.T) {
	db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
	t.Cleanup(func() { _ = db.Close() })
	scope := counters.TrafficScope{Type: "client", ID: " client-a "}
	repo := NewEnforcementRepo(db)
	if err := repo.Upsert(EnforcementState{Scope: scope, Allowed: false, Reason: "blocked"}); err != nil {
		t.Fatalf("seed Upsert: %v", err)
	}
	if _, err := db.Exec(`DROP TABLE enforcement_states`); err != nil {
		t.Fatalf("remove table to induce SELECT failure: %v", err)
	}

	got, err := repo.Get(scope)
	var domainErr *derrors.DomainError
	var sqliteErr *sqlite.Error
	if got != (EnforcementState{}) || !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoGetFailed || !errors.As(err, &sqliteErr) || sqliteErr.Code()&0xff != 1 {
		t.Fatalf("Get(failed SELECT) = %#v, %T %v; want zero and wrapped SQLite cause", got, err, err)
	}
	if domainErr.Op != operationGet || !reflect.DeepEqual(domainErr.Context, []derrors.KeyValue{
		{Key: "event", Value: EventEnforcementRepoGet},
		{Key: "phase", Value: "read"},
		{Key: "scope_type", Value: scope.Type},
		{Key: "scope_id", Value: scope.ID},
	}) {
		t.Fatalf("Get(failed SELECT) context = %#v; want original scope and read phase", domainErr)
	}
}

func TestEnforcementRepoGet_NilDependency(t *testing.T) {
	scope := counters.TrafficScope{Type: "client", ID: " client-a "}
	for _, repo := range []*EnforcementRepo{nil, NewEnforcementRepo(nil)} {
		got, err := repo.Get(scope)
		var domainErr *derrors.DomainError
		if got != (EnforcementState{}) || !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoGetFailed || domainErr.Err == nil {
			t.Fatalf("Get(nil dependency) = %#v, %T %v; want zero and dependency failure", got, err, err)
		}
		if !reflect.DeepEqual(domainErr.Context, []derrors.KeyValue{
			{Key: "event", Value: EventEnforcementRepoGet},
			{Key: "phase", Value: "dependencies"},
			{Key: "scope_type", Value: scope.Type},
			{Key: "scope_id", Value: scope.ID},
		}) {
			t.Fatalf("Get(nil dependency) context = %#v; want original scope and dependency phase", domainErr.Context)
		}
	}
}

func TestEnforcementRepoUpsert_PersistsExactScopesAndPreservesExistingState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db := openMigratedStateDB(t, path)
	var migrationName string
	if err := db.QueryRow(`SELECT name FROM schema_migrations WHERE version = ?`, trafficmigrations.EnforcementStatesMigrationVersion).Scan(&migrationName); err != nil {
		t.Fatalf("read production migration record: %v", err)
	}
	if migrationName != trafficmigrations.EnforcementStatesMigrationName {
		t.Fatalf("migration name = %q, want %q", migrationName, trafficmigrations.EnforcementStatesMigrationName)
	}

	counterScope := counters.TrafficScope{Type: "node", ID: "node-a"}
	counterRepo := counters.NewCounterRepo(db)
	beforeCounter, err := counterRepo.AddDelta(counterScope, counters.TrafficDelta{Uplink: 11, Downlink: 7}, 18, 30, 40, "boot-a")
	if err != nil {
		t.Fatalf("seed traffic counter: %v", err)
	}
	policy := contractpolicy.TrafficPolicyDocument{
		NodeUsageMode:      contractpolicy.NodeUsageModeMaxInOut,
		ClientIdentities:   []contractpolicy.ClientTrafficIdentity{},
		InboundIdentities:  []contractpolicy.TaggedTrafficIdentity{},
		OutboundIdentities: []contractpolicy.TaggedTrafficIdentity{},
	}
	if err := trafficpolicy.NewRepository(db).ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		t.Fatalf("seed collection policy: %v", err)
	}

	repo := NewEnforcementRepo(db)
	firstScope := counters.TrafficScope{Type: "client", ID: " client-a "}
	sameIDOtherType := counters.TrafficScope{Type: "node", ID: " client-a "}
	otherID := counters.TrafficScope{Type: "client", ID: "client-b"}
	for _, state := range []EnforcementState{
		{Scope: firstScope, Allowed: false, Reason: "quota_exhausted"},
		{Scope: sameIDOtherType, Allowed: false, Reason: "node_limit"},
		{Scope: otherID, Allowed: true, Reason: "eligible"},
		{Scope: firstScope, Allowed: true, Reason: "quota_reset"},
	} {
		if err := repo.Upsert(state); err != nil {
			t.Fatalf("Upsert(%#v): %v", state, err)
		}
	}
	if report, err := core.MigrateStateDB(db); err != nil || len(report.Applied) != 0 || report.CurrentVersion != trafficmigrations.EnforcementStatesMigrationVersion {
		t.Fatalf("repeat MigrateStateDB() = %#v, %v; want no changes at v7", report, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(reopened): %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	want := []EnforcementState{
		{Scope: firstScope, Allowed: true, Reason: "quota_reset"},
		{Scope: otherID, Allowed: true, Reason: "eligible"},
		{Scope: sameIDOtherType, Allowed: false, Reason: "node_limit"},
	}
	if got := readEnforcementStates(t, reopened); !reflect.DeepEqual(got, want) {
		t.Fatalf("reopened enforcement rows = %#v, want %#v", got, want)
	}
	if got, err := counters.NewCounterRepo(reopened).Get(counterScope); err != nil || got != beforeCounter {
		t.Fatalf("reopened counter = %#v, %v; want %#v", got, err, beforeCounter)
	}
	if got, err := trafficpolicy.NewRepository(reopened).CurrentTrafficCollectionPolicy(context.Background()); err != nil || !reflect.DeepEqual(got, policy) {
		t.Fatalf("reopened collection policy = %#v, %v; want %#v", got, err, policy)
	}
}

func TestEnforcementRepoUpsert_SQLiteFailureKeepsCommittedRow(t *testing.T) {
	db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
	t.Cleanup(func() { _ = db.Close() })
	repo := NewEnforcementRepo(db)
	state := EnforcementState{Scope: counters.TrafficScope{Type: "client", ID: " client-a "}, Allowed: false, Reason: "blocked"}
	if err := repo.Upsert(state); err != nil {
		t.Fatalf("seed Upsert(): %v", err)
	}

	invalid := EnforcementState{Scope: counters.TrafficScope{Type: "invalid", ID: "bad"}, Allowed: true, Reason: "allowed"}
	err := repo.Upsert(invalid)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoUpsertFailed || domainErr.Err == nil {
		t.Fatalf("Upsert(invalid) = %T %v; want wrapped domain failure", err, err)
	}
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code()&0xff != 19 {
		t.Fatalf("Upsert(invalid) = %T %v; want SQLite constraint cause", err, err)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: EventEnforcementRepoUpsert},
		{Key: "phase", Value: "write"},
		{Key: "scope_type", Value: invalid.Scope.Type},
		{Key: "scope_id", Value: invalid.Scope.ID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("failure context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if got := readEnforcementStates(t, db); !reflect.DeepEqual(got, []EnforcementState{state}) {
		t.Fatalf("rows after failed Upsert = %#v, want only %#v", got, state)
	}
}

func TestEnforcementRepoUpsert_NilDependency(t *testing.T) {
	state := EnforcementState{Scope: counters.TrafficScope{Type: "client", ID: " client-a "}}
	for _, repo := range []*EnforcementRepo{nil, NewEnforcementRepo(nil)} {
		err := repo.Upsert(state)
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoUpsertFailed || domainErr.Err == nil {
			t.Fatalf("Upsert() = %T %v; want dependency failure", err, err)
		}
		if len(domainErr.Context) < 4 || domainErr.Context[1].Value != "dependencies" || domainErr.Context[3].Value != state.Scope.ID {
			t.Fatalf("dependency error context = %#v, want phase and original scope", domainErr.Context)
		}
	}
}

func openMigratedStateDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if _, err := core.MigrateStateDB(db); err != nil {
		_ = db.Close()
		t.Fatalf("MigrateStateDB(): %v", err)
	}
	return db
}

func readEnforcementStates(t *testing.T, db *sql.DB) []EnforcementState {
	t.Helper()
	rows, err := db.Query(`SELECT scope_type, scope_id, allowed, reason FROM enforcement_states ORDER BY scope_type, scope_id`)
	if err != nil {
		t.Fatalf("direct SQL read enforcement states: %v", err)
	}
	defer rows.Close()
	var states []EnforcementState
	for rows.Next() {
		var state EnforcementState
		if err := rows.Scan(&state.Scope.Type, &state.Scope.ID, &state.Allowed, &state.Reason); err != nil {
			t.Fatalf("scan enforcement state: %v", err)
		}
		states = append(states, state)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read enforcement states: %v", err)
	}
	return states
}
