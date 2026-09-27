package quota

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	policyrepo "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

func TestEvaluateNodePolicyPersistedNodeCycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.db")
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB(): %v", err)
	}
	policy := fullNodePolicy(5)
	if err := policyrepo.NewRepository(db).ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		t.Fatalf("ReplaceCurrentTrafficPolicy(): %v", err)
	}
	nodeScope := counters.TrafficScope{Type: "node", ID: "node-a"}
	otherScope := counters.TrafficScope{Type: "client", ID: "node-a"}
	writer := counters.NewCounterRepo(db)
	if _, err := writer.AddDelta(nodeScope, counters.TrafficDelta{Uplink: 100, Downlink: 80}, 4, 120, 90, "boot-a"); err != nil {
		t.Fatalf("AddDelta(node): %v", err)
	}
	if _, err := writer.AddDelta(otherScope, counters.TrafficDelta{Uplink: 200, Downlink: 150}, 99, 220, 170, "boot-a"); err != nil {
		t.Fatalf("AddDelta(client): %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close seeded database: %v", err)
	}

	db, err = core.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(reopen): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	policyReader := policyrepo.NewRepository(db)
	counterReader := counters.NewCounterRepo(db)
	storedPolicy, err := policyReader.CurrentTrafficPolicy(context.Background())
	if err != nil || !reflect.DeepEqual(storedPolicy, policy) {
		t.Fatalf("CurrentTrafficPolicy(reopen) = %#v, %v; want %#v", storedPolicy, err, policy)
	}
	nodeCounter, err := counterReader.Get(nodeScope)
	if err != nil || nodeCounter.CycleUsage != 4 || nodeCounter.UplinkTotal != 100 || nodeCounter.DownlinkTotal != 80 || nodeCounter.LastRawUplink != 120 || nodeCounter.LastRawDownlink != 90 {
		t.Fatalf("Get(node) = %#v, %v; want cycle 4 distinct from lifetime/raw", nodeCounter, err)
	}
	otherCounter, err := counterReader.Get(otherScope)
	if err != nil || otherCounter.CycleUsage != 99 {
		t.Fatalf("Get(client with same ID) = %#v, %v; want cycle 99", otherCounter, err)
	}
	assertPersistedNodeDecision(t, db, nodeScope, Decision{Allowed: true})

	policy = fullNodePolicy(4)
	if err := policyReader.ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		t.Fatalf("set equal quota: %v", err)
	}
	assertPersistedNodeDecision(t, db, nodeScope, Decision{Reason: "node_quota"})

	policy = fullNodePolicy(0)
	if err := policyReader.ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		t.Fatalf("set zero quota: %v", err)
	}
	if _, err := db.Exec(`UPDATE traffic_counters SET cycle_usage = 0 WHERE scope_type = 'node' AND scope_id = 'node-a'`); err != nil {
		t.Fatalf("set zero cycle usage: %v", err)
	}
	assertPersistedNodeDecision(t, db, nodeScope, Decision{Reason: "node_quota"})

	oldPolicy := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut}
	if err := policyReader.ReplaceCurrentTrafficPolicy(context.Background(), oldPolicy); err != nil {
		t.Fatalf("store four-field collection policy: %v", err)
	}
	if _, err := policyReader.CurrentTrafficCollectionPolicy(context.Background()); err != nil {
		t.Fatalf("four-field collection read: %v", err)
	}
	gotPolicy, err := policyReader.CurrentTrafficPolicy(context.Background())
	var domainErr *derrors.DomainError
	if !reflect.DeepEqual(gotPolicy, trafficpolicy.TrafficPolicyDocument{}) || !errors.As(err, &domainErr) || domainErr.Code != policyrepo.CodeCurrentTrafficPolicyInvalid || domainErr.Err == nil || !strings.Contains(domainErr.Err.Error(), "required together") {
		t.Fatalf("four-field full read = %#v, %v; want zero policy with validation cause", gotPolicy, err)
	}

	if err := policyReader.ReplaceCurrentTrafficPolicy(context.Background(), fullNodePolicy(5)); err != nil {
		t.Fatalf("restore full policy: %v", err)
	}
	decision, err := evaluateNodeFromReaders(context.Background(), policyReader, counterReader, "missing-node")
	if decision != (Decision{}) || !errors.Is(err, sql.ErrNoRows) || !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("missing node counter = %#v, %v; want zero decision and original read cause", decision, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close read database: %v", err)
	}
	decision, err = evaluateNodeFromReaders(context.Background(), policyReader, counterReader, nodeScope.ID)
	if decision != (Decision{}) || !errors.As(err, &domainErr) || domainErr.Code != policyrepo.CodeCurrentTrafficPolicyReadFailed || domainErr.Err == nil || !strings.Contains(domainErr.Err.Error(), "database is closed") {
		t.Fatalf("closed database read = %#v, %v; want zero decision and database cause", decision, err)
	}
}

func assertPersistedNodeDecision(t *testing.T, db *sql.DB, scope counters.TrafficScope, want Decision) {
	t.Helper()
	policyReader := policyrepo.NewRepository(db)
	counterReader := counters.NewCounterRepo(db)
	beforePolicy, err := policyReader.CurrentTrafficPolicy(context.Background())
	if err != nil {
		t.Fatalf("read policy before evaluation: %v", err)
	}
	beforeCounter, err := counterReader.Get(scope)
	if err != nil {
		t.Fatalf("read counter before evaluation: %v", err)
	}
	got, err := evaluateNodeFromReaders(context.Background(), policyReader, counterReader, scope.ID)
	if err != nil || got != want {
		t.Fatalf("evaluate persisted node = %#v, %v; want %#v, nil", got, err, want)
	}
	afterPolicy, err := policyReader.CurrentTrafficPolicy(context.Background())
	if err != nil {
		t.Fatalf("read policy after evaluation: %v", err)
	}
	afterCounter, err := counterReader.Get(scope)
	if err != nil {
		t.Fatalf("read counter after evaluation: %v", err)
	}
	if !reflect.DeepEqual(afterPolicy, beforePolicy) || afterCounter != beforeCounter {
		t.Fatalf("evaluation changed persisted state: policy %#v -> %#v, counter %#v -> %#v", beforePolicy, afterPolicy, beforeCounter, afterCounter)
	}
}

func evaluateNodeFromReaders(ctx context.Context, policyReader *policyrepo.Repository, counterReader *counters.CounterRepo, nodeID string) (Decision, error) {
	policy, err := policyReader.CurrentTrafficPolicy(ctx)
	if err != nil {
		return Decision{}, err
	}
	counter, err := counterReader.Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil {
		return Decision{}, err
	}
	return EvaluateNodePolicy(policy, counter.CycleUsage)
}
