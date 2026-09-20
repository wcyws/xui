package metrics_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/metrics"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
)

func TestTrafficSnapshotCollectorDelegatesExactSnapshotAndErrorOnce(t *testing.T) {
	node := &trafficcontract.NodeTrafficObservation{InboundTotal: 1, OutboundTotal: 2, CycleUsage: 3}
	clients := []trafficcontract.DirectionalTrafficObservation{{ScopeID: "client-a"}}
	inbounds := []trafficcontract.DirectionalTrafficObservation{{ScopeID: "inbound-a"}}
	outbounds := []trafficcontract.DirectionalTrafficObservation{{ScopeID: "outbound-a"}}
	want := trafficcontract.TrafficContributionSnapshot{
		NodeID:    "node-a",
		Source:    "persisted_node_counters",
		Node:      node,
		Clients:   clients,
		Inbounds:  inbounds,
		Outbounds: outbounds,
	}
	wantErr := errors.New("snapshot provider failed")
	provider := &trafficSnapshotProvider{snapshot: want, err: wantErr}

	got, gotErr := metrics.NewTrafficSnapshotCollector(provider).CollectTrafficSnapshot()

	if got.Node != node {
		t.Fatalf("CollectTrafficSnapshot() node pointer = %p, want %p", got.Node, node)
	}
	if &got.Clients[0] != &clients[0] || &got.Inbounds[0] != &inbounds[0] || &got.Outbounds[0] != &outbounds[0] {
		t.Fatal("CollectTrafficSnapshot() did not preserve slice backing")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CollectTrafficSnapshot() = %#v, want %#v", got, want)
	}
	if gotErr != wantErr {
		t.Fatalf("CollectTrafficSnapshot() error = %v, want exact %v", gotErr, wantErr)
	}
	if provider.calls != 1 {
		t.Fatalf("SnapshotTraffic() calls = %d, want 1", provider.calls)
	}
}

func TestTrafficSnapshotCollectorUsesRealSnapshotTrafficProvider(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	const nodeID = "node-a"
	meta := statecore.NewMetaRepository(db)
	if err := meta.SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatalf("SetMeta() error = %v", err)
	}
	stableNodeID, err := meta.GetMeta(statecore.NodeIDMetaKey)
	if err != nil {
		t.Fatalf("GetMeta() error = %v", err)
	}

	repo := counters.NewCounterRepo(db)
	collector := metrics.NewTrafficSnapshotCollector(
		nodetraffic.NewTrafficSnapshotter(stableNodeID, repo),
	)

	empty, err := collector.CollectTrafficSnapshot()
	if err != nil {
		t.Fatalf("empty CollectTrafficSnapshot() error = %v", err)
	}
	wantEmpty := trafficcontract.TrafficContributionSnapshot{
		NodeID:    nodeID,
		Source:    "persisted_node_counters",
		Clients:   []trafficcontract.DirectionalTrafficObservation{},
		Inbounds:  []trafficcontract.DirectionalTrafficObservation{},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{},
	}
	if !reflect.DeepEqual(empty, wantEmpty) {
		t.Fatalf("empty CollectTrafficSnapshot() = %#v, want %#v", empty, wantEmpty)
	}

	clientTime := time.Date(2026, 9, 20, 12, 0, 1, 1, time.UTC)
	if _, err := repo.AddDelta(
		counters.TrafficScope{Type: "client", ID: "client-old"},
		counters.TrafficDelta{Uplink: 100, Downlink: 60},
		20, 101, 61, "boot-client",
	); err != nil {
		t.Fatalf("AddDelta(client) error = %v", err)
	}
	setCounterUpdatedAt(t, db, "client", "client-old", clientTime)

	clientOnlyBefore, err := repo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("List(client-only before) error = %v", err)
	}
	clientOnly, err := collector.CollectTrafficSnapshot()
	if err != nil {
		t.Fatalf("client-only CollectTrafficSnapshot() error = %v", err)
	}
	clientOnlyAfter, err := repo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("List(client-only after) error = %v", err)
	}
	if !reflect.DeepEqual(clientOnlyBefore, clientOnlyAfter) {
		t.Fatalf("client-only counters changed: before=%#v after=%#v", clientOnlyBefore, clientOnlyAfter)
	}
	wantClientOnly := trafficcontract.TrafficContributionSnapshot{
		NodeID:    nodeID,
		Source:    "persisted_node_counters",
		Clients:   []trafficcontract.DirectionalTrafficObservation{{ScopeID: "client-old", UplinkTotal: 100, DownlinkTotal: 60, CycleUsage: 20, UpdatedAt: clientTime}},
		Inbounds:  []trafficcontract.DirectionalTrafficObservation{},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{},
	}
	if !reflect.DeepEqual(clientOnly, wantClientOnly) {
		t.Fatalf("client-only CollectTrafficSnapshot() = %#v, want %#v", clientOnly, wantClientOnly)
	}

	rows := []struct {
		scope       counters.TrafficScope
		delta       counters.TrafficDelta
		cycle       int64
		rawUplink   int64
		rawDownlink int64
		bootID      string
		updatedAt   time.Time
	}{
		{
			scope: counters.TrafficScope{Type: "inbound", ID: "inbound-a"}, delta: counters.TrafficDelta{Uplink: 30, Downlink: 40},
			cycle: 5, rawUplink: 31, rawDownlink: 41, bootID: "boot-inbound", updatedAt: time.Date(2026, 9, 20, 12, 0, 2, 2, time.UTC),
		},
		{
			scope: counters.TrafficScope{Type: "outbound", ID: "outbound-a"}, delta: counters.TrafficDelta{Uplink: 50, Downlink: 70},
			cycle: 6, rawUplink: 51, rawDownlink: 71, bootID: "boot-outbound", updatedAt: time.Date(2026, 9, 20, 12, 0, 3, 3, time.UTC),
		},
		{
			scope: counters.TrafficScope{Type: "node", ID: nodeID}, delta: counters.TrafficDelta{Uplink: 300, Downlink: 180},
			cycle: 40, rawUplink: 301, rawDownlink: 181, bootID: "boot-node", updatedAt: time.Date(2026, 9, 20, 12, 0, 4, 4, time.UTC),
		},
	}
	for _, row := range rows {
		if _, err := repo.AddDelta(row.scope, row.delta, row.cycle, row.rawUplink, row.rawDownlink, row.bootID); err != nil {
			t.Fatalf("AddDelta(%s/%s) error = %v", row.scope.Type, row.scope.ID, err)
		}
		setCounterUpdatedAt(t, db, row.scope.Type, row.scope.ID, row.updatedAt)
	}

	fullBefore, err := repo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("List(full before) error = %v", err)
	}
	full, err := collector.CollectTrafficSnapshot()
	if err != nil {
		t.Fatalf("full CollectTrafficSnapshot() error = %v", err)
	}
	fullAfter, err := repo.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("List(full after) error = %v", err)
	}
	if !reflect.DeepEqual(fullBefore, fullAfter) {
		t.Fatalf("full counters changed: before=%#v after=%#v", fullBefore, fullAfter)
	}
	wantFull := trafficcontract.TrafficContributionSnapshot{
		NodeID: nodeID,
		Source: "persisted_node_counters",
		Node:   &trafficcontract.NodeTrafficObservation{InboundTotal: 300, OutboundTotal: 180, CycleUsage: 40, UpdatedAt: rows[2].updatedAt},
		Clients: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "client-old", UplinkTotal: 100, DownlinkTotal: 60, CycleUsage: 20, UpdatedAt: clientTime,
		}},
		Inbounds: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "inbound-a", UplinkTotal: 30, DownlinkTotal: 40, CycleUsage: 5, UpdatedAt: rows[0].updatedAt,
		}},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "outbound-a", UplinkTotal: 50, DownlinkTotal: 70, CycleUsage: 6, UpdatedAt: rows[1].updatedAt,
		}},
	}
	if !reflect.DeepEqual(full, wantFull) {
		t.Fatalf("full CollectTrafficSnapshot() = %#v, want %#v", full, wantFull)
	}

	if _, err := db.Exec(`UPDATE traffic_counters SET updated_at = ? WHERE scope_type = ? AND scope_id = ?`, "not-a-time", "node", nodeID); err != nil {
		t.Fatalf("corrupt node updated_at: %v", err)
	}
	_, err = collector.CollectTrafficSnapshot()
	var parseErr *time.ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("invalid updated_at error = %v, want time.ParseError cause", err)
	}
}

func setCounterUpdatedAt(t *testing.T, db *sql.DB, scopeType, scopeID string, updatedAt time.Time) {
	t.Helper()
	_, err := db.Exec(
		`UPDATE traffic_counters SET updated_at = ? WHERE scope_type = ? AND scope_id = ?`,
		updatedAt.Format(time.RFC3339Nano), scopeType, scopeID,
	)
	if err != nil {
		t.Fatalf("set updated_at for %s/%s: %v", scopeType, scopeID, err)
	}
}

type trafficSnapshotProvider struct {
	snapshot trafficcontract.TrafficContributionSnapshot
	err      error
	calls    int
}

func (p *trafficSnapshotProvider) SnapshotTraffic() (trafficcontract.TrafficContributionSnapshot, error) {
	p.calls++
	return p.snapshot, p.err
}
