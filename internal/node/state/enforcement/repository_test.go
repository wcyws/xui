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
