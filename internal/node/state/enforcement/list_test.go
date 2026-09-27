package enforcement

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"modernc.org/sqlite"
)

func TestEnforcementRepoList_ProductionRowsReadOnlyAndReopened(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db := openMigratedStateDB(t, path)
	repo := NewEnforcementRepo(db)

	if empty, err := repo.List(); err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("List(empty) = %#v, %v; want non-nil empty list", empty, err)
	}

	counterScope := counters.TrafficScope{Type: "node", ID: "counter-node"}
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

	sharedID := " shared ID "
	for _, state := range []EnforcementState{
		{Scope: counters.TrafficScope{Type: "outbound", ID: "z"}, Allowed: true, Reason: "outbound allowed"},
		{Scope: counters.TrafficScope{Type: "node", ID: sharedID}, Allowed: false, Reason: " node blocked "},
		{Scope: counters.TrafficScope{Type: "client", ID: "z"}, Allowed: false, Reason: "client blocked"},
		{Scope: counters.TrafficScope{Type: "inbound", ID: "a"}, Allowed: true, Reason: "inbound allowed"},
		{Scope: counters.TrafficScope{Type: "client", ID: sharedID}, Allowed: false, Reason: "first report"},
		{Scope: counters.TrafficScope{Type: "client", ID: sharedID}, Allowed: true, Reason: " latest report "},
	} {
		if err := repo.Upsert(state); err != nil {
			t.Fatalf("seed Upsert(%#v): %v", state, err)
		}
	}
	want := []EnforcementState{
		{Scope: counters.TrafficScope{Type: "client", ID: sharedID}, Allowed: true, Reason: " latest report "},
		{Scope: counters.TrafficScope{Type: "client", ID: "z"}, Allowed: false, Reason: "client blocked"},
		{Scope: counters.TrafficScope{Type: "inbound", ID: "a"}, Allowed: true, Reason: "inbound allowed"},
		{Scope: counters.TrafficScope{Type: "node", ID: sharedID}, Allowed: false, Reason: " node blocked "},
		{Scope: counters.TrafficScope{Type: "outbound", ID: "z"}, Allowed: true, Reason: "outbound allowed"},
	}
	beforeRows := readEnforcementStates(t, db)
	if got, err := repo.List(); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, %v; want %#v", got, err, want)
	}
	if afterRows := readEnforcementStates(t, db); !reflect.DeepEqual(afterRows, beforeRows) {
		t.Fatalf("List changed enforcement rows: before %#v, after %#v", beforeRows, afterRows)
	}
	if got, err := counters.NewCounterRepo(db).Get(counterScope); err != nil || got != wantCounter {
		t.Fatalf("counter after List = %#v, %v; want %#v", got, err, wantCounter)
	}
	if got, err := trafficpolicy.NewRepository(db).CurrentTrafficCollectionPolicy(context.Background()); err != nil || !reflect.DeepEqual(got, wantPolicy) {
		t.Fatalf("policy after List = %#v, %v; want %#v", got, err, wantPolicy)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}
	reopened := openMigratedStateDB(t, path)
	t.Cleanup(func() { _ = reopened.Close() })
	if got, err := NewEnforcementRepo(reopened).List(); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("List(reopened) = %#v, %v; want %#v", got, err, want)
	}
}

func TestEnforcementRepoList_SQLiteQueryFailurePreservesCause(t *testing.T) {
	db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`DROP TABLE enforcement_states`); err != nil {
		t.Fatalf("drop table: %v", err)
	}
	got, err := NewEnforcementRepo(db).List()
	var domainErr *derrors.DomainError
	var sqliteErr *sqlite.Error
	if got != nil || !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoListFailed || !errors.As(err, &sqliteErr) || sqliteErr.Code()&0xff != 1 {
		t.Fatalf("List(missing table) = %#v, %T %v; want nil and wrapped SQLite cause", got, err, err)
	}
	if domainErr.Op != operationList || !reflect.DeepEqual(domainErr.Context, []derrors.KeyValue{
		{Key: "event", Value: EventEnforcementRepoList},
		{Key: "phase", Value: "query"},
	}) {
		t.Fatalf("query failure context = %#v", domainErr)
	}
}

func TestEnforcementRepoList_ScanFailureDropsEarlierRows(t *testing.T) {
	db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	repo := NewEnforcementRepo(db)
	for _, state := range []EnforcementState{
		{Scope: counters.TrafficScope{Type: "client", ID: "a"}, Allowed: true, Reason: "valid first row"},
		{Scope: counters.TrafficScope{Type: "node", ID: "z"}, Allowed: false, Reason: "to be corrupted"},
	} {
		if err := repo.Upsert(state); err != nil {
			t.Fatalf("seed Upsert(%#v): %v", state, err)
		}
	}
	if _, err := db.Exec(`PRAGMA ignore_check_constraints = ON`); err != nil {
		t.Fatalf("allow test corruption: %v", err)
	}
	if _, err := db.Exec(`UPDATE enforcement_states SET allowed = 'broken' WHERE scope_type = 'node'`); err != nil {
		t.Fatalf("corrupt allowed: %v", err)
	}

	got, err := repo.List()
	var domainErr *derrors.DomainError
	if got != nil || !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoListFailed || domainErr.Err == nil || !strings.Contains(domainErr.Err.Error(), `couldn't convert "broken" into type bool`) {
		t.Fatalf("List(corrupt second row) = %#v, %T %v; want nil and wrapped bool scan cause", got, err, err)
	}
	if domainErr.Op != operationList || !reflect.DeepEqual(domainErr.Context, []derrors.KeyValue{
		{Key: "event", Value: EventEnforcementRepoList},
		{Key: "phase", Value: "scan"},
	}) {
		t.Fatalf("scan failure context = %#v", domainErr)
	}
}

func TestEnforcementRepoList_NilDependency(t *testing.T) {
	for _, repo := range []*EnforcementRepo{nil, NewEnforcementRepo(nil)} {
		got, err := repo.List()
		var domainErr *derrors.DomainError
		if got != nil || !errors.As(err, &domainErr) || domainErr.Code != CodeEnforcementRepoListFailed || domainErr.Err == nil {
			t.Fatalf("List(nil dependency) = %#v, %T %v; want nil and dependency failure", got, err, err)
		}
		if domainErr.Op != operationList || !reflect.DeepEqual(domainErr.Context, []derrors.KeyValue{
			{Key: "event", Value: EventEnforcementRepoList},
			{Key: "phase", Value: "dependencies"},
		}) {
			t.Fatalf("dependency failure context = %#v", domainErr)
		}
	}
}
