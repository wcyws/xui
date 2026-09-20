package traffic

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"modernc.org/sqlite"
)

func TestTrafficCollectorCollectTrafficOnceMapsAndCommitsCanonicalScopes(t *testing.T) {
	policy := trafficpolicy.TrafficCollectionPolicy{
		NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities: []trafficpolicy.ClientTrafficIdentity{
			{
				ClientID:             "client-a",
				XrayUserStatIdentity: "same-user@example.test",
			},
			{
				ClientID:             "client-unused",
				XrayUserStatIdentity: "unused@example.test",
			},
		},
		InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{
			ObjectID: "in-a",
			XrayTag:  "inbound-a",
		}},
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{
			ObjectID: "out-a",
			XrayTag:  "outbound-a",
		}},
	}
	reader := &recordingCounterReader{}
	applier := &recordingCounterApplier{}
	collector := NewTrafficCollector(
		"node-a",
		&staticCollectionPolicyProvider{policy: policy},
		&sequenceBootProvider{values: []string{"boot-a", "boot-a"}},
		&staticStatsProvider{stats: []xray.RawStat{
			{Name: "user>>>same-user@example.test>>>traffic>>>uplink", Value: 100},
			{Name: "user>>>same-user@example.test>>>traffic>>>downlink", Value: 60},
			{Name: "inbound>>>inbound-a>>>traffic>>>uplink", Value: 20},
			{Name: "inbound>>>inbound-a>>>traffic>>>downlink", Value: 10},
			{Name: "outbound>>>outbound-a>>>traffic>>>uplink", Value: 7},
			{Name: "outbound>>>outbound-a>>>traffic>>>downlink", Value: 13},
			{Name: "user>>>unmapped@example.test>>>traffic>>>uplink", Value: 999},
		}},
		reader,
		applier,
	)

	got, err := collector.CollectTrafficOnce(context.Background())
	if err != nil {
		t.Fatalf("CollectTrafficOnce() error = %v", err)
	}
	wantReport := TrafficCollectReport{
		RawStats:                7,
		IgnoredStats:            1,
		CountersUpdated:         4,
		CommittedNodeUsageDelta: 50,
		BootChanged:             false,
	}
	if !reflect.DeepEqual(got, wantReport) {
		t.Fatalf("CollectTrafficOnce() report = %#v, want %#v", got, wantReport)
	}

	wantScopes := []counters.TrafficScope{
		{Type: "client", ID: "client-a"},
		{Type: "inbound", ID: "in-a"},
		{Type: "outbound", ID: "out-a"},
		{Type: "node", ID: "node-a"},
	}
	var gotScopes []counters.TrafficScope
	for _, call := range applier.calls {
		gotScopes = append(gotScopes, call.scope)
	}
	if !reflect.DeepEqual(gotScopes, wantScopes) {
		t.Fatalf("ApplyCounterDelta() scopes = %#v, want %#v", gotScopes, wantScopes)
	}
	wantReads := []counters.TrafficScope{
		{Type: "client", ID: "client-a"},
		{Type: "client", ID: "client-unused"},
		{Type: "inbound", ID: "in-a"},
		{Type: "outbound", ID: "out-a"},
		{Type: "node", ID: "node-a"},
	}
	if !reflect.DeepEqual(reader.scopes, wantReads) {
		t.Fatalf("baseline reads = %#v, want all mapped scopes pre-read in order %#v", reader.scopes, wantReads)
	}

	if got := applier.calls[0].directional; got != (counters.TrafficDelta{Uplink: 100, Downlink: 60}) || applier.calls[0].cycle != 160 {
		t.Fatalf("client delta = %#v/%d, want (100,60)/160", got, applier.calls[0].cycle)
	}
	if got := applier.calls[1].directional; got != (counters.TrafficDelta{Uplink: 20, Downlink: 10}) || applier.calls[1].cycle != 30 {
		t.Fatalf("inbound delta = %#v/%d, want (20,10)/30", got, applier.calls[1].cycle)
	}
	if got := applier.calls[2].directional; got != (counters.TrafficDelta{Uplink: 7, Downlink: 13}) || applier.calls[2].cycle != 20 {
		t.Fatalf("outbound delta = %#v/%d, want (7,13)/20", got, applier.calls[2].cycle)
	}
	node := applier.calls[3]
	if node.directional != (counters.TrafficDelta{Uplink: 30, Downlink: 20}) || node.cycle != 50 || node.rawUplink != 30 || node.rawDownlink != 20 {
		t.Fatalf("node delta = %#v cycle=%d raw=(%d,%d), want lanes (30,20) cycle=50 raw=(30,20)", node.directional, node.cycle, node.rawUplink, node.rawDownlink)
	}
	statsCalls := collector.statsProvider.(*staticStatsProvider).calls
	if len(statsCalls) != 1 || statsCalls[0].pattern != "" || statsCalls[0].reset {
		t.Fatalf("QueryStats() calls = %#v, want exactly one (pattern=%q, reset=false)", statsCalls, "")
	}
}

func TestTrafficCollectorNodeUsageModesUseAsymmetricLanes(t *testing.T) {
	for _, test := range []struct {
		mode trafficpolicy.NodeUsageMode
		want int64
	}{
		{mode: trafficpolicy.NodeUsageModeSumInOut, want: 15},
		{mode: trafficpolicy.NodeUsageModeMaxInOut, want: 10},
		{mode: trafficpolicy.NodeUsageModeOutboundOnly, want: 5},
	} {
		t.Run(string(test.mode), func(t *testing.T) {
			policy := trafficpolicy.TrafficCollectionPolicy{
				NodeUsageMode:      test.mode,
				InboundIdentities:  []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "in-a", XrayTag: "inbound-a"}},
				OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "out-a", XrayTag: "outbound-a"}},
			}
			applier := &recordingCounterApplier{}
			collector := NewTrafficCollector(
				"node-a",
				&staticCollectionPolicyProvider{policy: policy},
				&sequenceBootProvider{values: []string{"boot-a", "boot-a"}},
				&staticStatsProvider{stats: []xray.RawStat{
					{Name: "inbound>>>inbound-a>>>traffic>>>uplink", Value: 4},
					{Name: "inbound>>>inbound-a>>>traffic>>>downlink", Value: 6},
					{Name: "outbound>>>outbound-a>>>traffic>>>uplink", Value: 2},
					{Name: "outbound>>>outbound-a>>>traffic>>>downlink", Value: 3},
				}},
				&recordingCounterReader{},
				applier,
			)
			got, err := collector.CollectTrafficOnce(context.Background())
			if err != nil {
				t.Fatalf("CollectTrafficOnce() error = %v", err)
			}
			if got.CommittedNodeUsageDelta != test.want {
				t.Fatalf("node usage = %d, want %d for asymmetric lanes (10,5)", got.CommittedNodeUsageDelta, test.want)
			}
			node := applier.calls[len(applier.calls)-1]
			if node.directional != (counters.TrafficDelta{Uplink: 10, Downlink: 5}) {
				t.Fatalf("node directional lanes = %#v, want inbound-total=10/outbound-total=5", node.directional)
			}
		})
	}
}

func TestTrafficCollectorNodeLanesHandleRawDropAndNodeWriteRetry(t *testing.T) {
	policy := trafficpolicy.TrafficCollectionPolicy{
		NodeUsageMode:    trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities: []trafficpolicy.ClientTrafficIdentity{{ClientID: "client-a", XrayUserStatIdentity: "user-a"}},
		InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{
			{ObjectID: "in-a", XrayTag: "inbound-a"},
			{ObjectID: "in-b", XrayTag: "inbound-b"},
		},
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "out-a", XrayTag: "outbound-a"}},
	}
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}
	if err := statepolicy.NewRepository(db).ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		t.Fatalf("ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	counterRepository := counters.NewCounterRepo(db)
	stats := []xray.RawStat{
		{Name: "user>>>user-a>>>traffic>>>uplink", Value: 100},
		{Name: "user>>>user-a>>>traffic>>>downlink", Value: 60},
		{Name: "inbound>>>inbound-a>>>traffic>>>uplink", Value: 90},
		{Name: "inbound>>>inbound-a>>>traffic>>>downlink", Value: 10},
		{Name: "inbound>>>inbound-b>>>traffic>>>uplink", Value: 100},
		{Name: "outbound>>>outbound-a>>>traffic>>>uplink", Value: 20},
		{Name: "outbound>>>outbound-a>>>traffic>>>downlink", Value: 20},
	}
	bootProvider := &sequenceBootProvider{values: []string{"boot-a", "boot-a", "boot-a", "boot-a", "boot-b", "boot-b", "boot-b", "boot-b"}}
	statsProvider := &staticStatsProvider{stats: stats}
	collector := NewTrafficCollector(
		"node-a",
		statepolicy.NewRepository(db),
		bootProvider,
		statsProvider,
		counterRepository,
		NewCounterService(counterRepository),
	)
	initial, err := collector.CollectTrafficOnce(context.Background())
	if err != nil {
		t.Fatalf("initial real collection error = %v", err)
	}
	if initial.CommittedNodeUsageDelta != 240 {
		t.Fatalf("initial real report = %#v, want node usage 240", initial)
	}

	statsProvider.stats = []xray.RawStat{
		{Name: "user>>>user-a>>>traffic>>>uplink", Value: 150},
		{Name: "user>>>user-a>>>traffic>>>downlink", Value: 90},
		{Name: "inbound>>>inbound-a>>>traffic>>>uplink", Value: 10},
		{Name: "inbound>>>inbound-b>>>traffic>>>uplink", Value: 250},
		{Name: "outbound>>>outbound-a>>>traffic>>>uplink", Value: 25},
		{Name: "outbound>>>outbound-a>>>traffic>>>downlink", Value: 25},
	}
	sameBoot, err := collector.CollectTrafficOnce(context.Background())
	if err != nil {
		t.Fatalf("same-boot raw-drop collection error = %v", err)
	}
	if sameBoot.CountersUpdated != 5 || sameBoot.CommittedNodeUsageDelta != 170 || sameBoot.BootChanged {
		t.Fatalf("same-boot report = %#v, want five writes, node usage 170, boot unchanged", sameBoot)
	}
	sameBootClient := mustTrafficTestCounter(t, counterRepository, counters.TrafficScope{Type: "client", ID: "client-a"})
	sameBootNode := mustTrafficTestCounter(t, counterRepository, counters.TrafficScope{Type: "node", ID: "node-a"})
	if sameBootClient.UplinkTotal != 150 || sameBootClient.DownlinkTotal != 90 || sameBootClient.CycleUsage != 240 || sameBootClient.LastRawUplink != 150 || sameBootClient.LastRawDownlink != 90 {
		t.Fatalf("same-boot client = %#v, want totals/raw (150,90), cycle 240", sameBootClient)
	}
	if sameBootNode.UplinkTotal != 360 || sameBootNode.DownlinkTotal != 50 || sameBootNode.CycleUsage != 410 || sameBootNode.LastRawUplink != 260 || sameBootNode.LastRawDownlink != 50 {
		t.Fatalf("same-boot node = %#v, want lanes (360,50), raw (260,50), cycle 410", sameBootNode)
	}

	statsProvider.stats = []xray.RawStat{
		{Name: "user>>>user-a>>>traffic>>>uplink", Value: 10},
		{Name: "user>>>user-a>>>traffic>>>downlink", Value: 10},
		{Name: "inbound>>>inbound-a>>>traffic>>>uplink", Value: 10},
		{Name: "inbound>>>inbound-b>>>traffic>>>uplink", Value: 250},
		{Name: "outbound>>>outbound-a>>>traffic>>>uplink", Value: 25},
		{Name: "outbound>>>outbound-a>>>traffic>>>downlink", Value: 25},
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_node_traffic_insert BEFORE INSERT ON traffic_counters WHEN NEW.scope_type = 'node' BEGIN SELECT RAISE(ABORT, 'injected node write failure'); END`); err != nil {
		t.Fatalf("create node insert failure trigger: %v", err)
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_node_traffic_update BEFORE UPDATE ON traffic_counters WHEN NEW.scope_type = 'node' BEGIN SELECT RAISE(ABORT, 'injected node write failure'); END`); err != nil {
		t.Fatalf("create node update failure trigger: %v", err)
	}
	first, err := collector.CollectTrafficOnce(context.Background())
	if err == nil {
		t.Fatal("first CollectTrafficOnce() error = nil, want node write failure")
	}
	var sqliteWriteError *sqlite.Error
	if !errors.As(err, &sqliteWriteError) || sqliteWriteError == nil {
		t.Fatalf("node write error = %T %v, want concrete *sqlite.Error cause", err, err)
	}
	if first.CountersUpdated != 4 || first.CommittedNodeUsageDelta != 0 || !first.BootChanged {
		t.Fatalf("first report = %#v, want four committed source writes, zero node usage, boot changed", first)
	}
	failedClient := mustTrafficTestCounter(t, counterRepository, counters.TrafficScope{Type: "client", ID: "client-a"})
	if failedClient.UplinkTotal != 160 || failedClient.DownlinkTotal != 100 || failedClient.CycleUsage != 260 || failedClient.LastRawUplink != 10 || failedClient.LastRawDownlink != 10 {
		t.Fatalf("client after failed node write = %#v, want committed totals/raw (160,100)/(10,10), cycle 260", failedClient)
	}
	snapshot, err := NewTrafficSnapshotter("node-a", counterRepository).SnapshotTraffic()
	if err != nil {
		t.Fatalf("SnapshotTraffic() after partial commit error = %v", err)
	}
	if len(snapshot.Clients) != 1 || snapshot.Clients[0].ScopeID != "client-a" || snapshot.Clients[0].UplinkTotal != failedClient.UplinkTotal || snapshot.Clients[0].DownlinkTotal != failedClient.DownlinkTotal || snapshot.Clients[0].CycleUsage != failedClient.CycleUsage || snapshot.Clients[0].UpdatedAt != failedClient.UpdatedAt {
		t.Fatalf("partial-commit client snapshot = %#v, want newly committed client %#v", snapshot.Clients, failedClient)
	}
	if snapshot.Node == nil || snapshot.Node.InboundTotal != sameBootNode.UplinkTotal || snapshot.Node.OutboundTotal != sameBootNode.DownlinkTotal || snapshot.Node.CycleUsage != sameBootNode.CycleUsage || snapshot.Node.UpdatedAt != sameBootNode.UpdatedAt {
		t.Fatalf("partial-commit node snapshot = %#v, want old node %#v", snapshot.Node, sameBootNode)
	}

	if _, err := db.Exec(`DROP TRIGGER fail_node_traffic_insert`); err != nil {
		t.Fatalf("drop node insert failure trigger: %v", err)
	}
	if _, err := db.Exec(`DROP TRIGGER fail_node_traffic_update`); err != nil {
		t.Fatalf("drop node update failure trigger: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close SQLite after partial commit: %v", err)
	}
	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("reopen SQLite after partial commit: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if report, err := statecore.MigrateStateDB(reopened); err != nil {
		t.Fatalf("MigrateStateDB() after partial-commit reopen: %v", err)
	} else if len(report.Applied) != 0 {
		t.Fatalf("MigrateStateDB() after partial-commit reopen applied = %#v, want no-op", report.Applied)
	}
	reopenedCounters := counters.NewCounterRepo(reopened)
	reopenedCollector := NewTrafficCollector(
		"node-a",
		statepolicy.NewRepository(reopened),
		bootProvider,
		&staticStatsProvider{stats: statsProvider.stats},
		reopenedCounters,
		NewCounterService(reopenedCounters),
	)
	second, err := reopenedCollector.CollectTrafficOnce(context.Background())
	if err != nil {
		t.Fatalf("retry CollectTrafficOnce() error = %v", err)
	}
	if second.CountersUpdated != 5 || second.CommittedNodeUsageDelta != 310 || !second.BootChanged {
		t.Fatalf("retry report = %#v, want five writes, node usage 310, boot changed", second)
	}

	client := mustTrafficTestCounter(t, reopenedCounters, counters.TrafficScope{Type: "client", ID: "client-a"})
	inboundA := mustTrafficTestCounter(t, reopenedCounters, counters.TrafficScope{Type: "inbound", ID: "in-a"})
	inboundB := mustTrafficTestCounter(t, reopenedCounters, counters.TrafficScope{Type: "inbound", ID: "in-b"})
	outbound := mustTrafficTestCounter(t, reopenedCounters, counters.TrafficScope{Type: "outbound", ID: "out-a"})
	node := mustTrafficTestCounter(t, reopenedCounters, counters.TrafficScope{Type: "node", ID: "node-a"})
	if client.UplinkTotal != 160 || client.DownlinkTotal != 100 || client.CycleUsage != 260 || client.LastRawUplink != 10 || client.LastRawDownlink != 10 {
		t.Fatalf("client totals after retry = %#v, want no duplicate of committed client delta", client)
	}
	if inboundA.UplinkTotal != 110 || inboundA.DownlinkTotal != 10 || inboundB.UplinkTotal != 500 || outbound.UplinkTotal != 50 || outbound.DownlinkTotal != 50 {
		t.Fatalf("source totals after retry = inbound-a=%#v inbound-b=%#v outbound=%#v", inboundA, inboundB, outbound)
	}
	if node.UplinkTotal != 620 || node.DownlinkTotal != 100 || node.CycleUsage != 720 || node.LastRawUplink != 260 || node.LastRawDownlink != 50 || node.XrayBootID != "boot-b" {
		t.Fatalf("node after retry = %#v, want lifetime lanes (620,100), cycle 720, raw (260,50), boot-b", node)
	}
	recoveredSnapshot, err := NewTrafficSnapshotter("node-a", reopenedCounters).SnapshotTraffic()
	if err != nil {
		t.Fatalf("SnapshotTraffic() after recovered collection error = %v", err)
	}
	if len(recoveredSnapshot.Clients) != 1 || recoveredSnapshot.Clients[0].ScopeID != client.Scope.ID || recoveredSnapshot.Clients[0].UplinkTotal != client.UplinkTotal || recoveredSnapshot.Clients[0].DownlinkTotal != client.DownlinkTotal || recoveredSnapshot.Clients[0].CycleUsage != client.CycleUsage || recoveredSnapshot.Clients[0].UpdatedAt != client.UpdatedAt {
		t.Fatalf("recovered client snapshot = %#v, want persisted client %#v", recoveredSnapshot.Clients, client)
	}
	if recoveredSnapshot.Node == nil || recoveredSnapshot.Node.InboundTotal != node.UplinkTotal || recoveredSnapshot.Node.OutboundTotal != node.DownlinkTotal || recoveredSnapshot.Node.CycleUsage != node.CycleUsage || recoveredSnapshot.Node.UpdatedAt != node.UpdatedAt {
		t.Fatalf("recovered node snapshot = %#v, want persisted node %#v", recoveredSnapshot.Node, node)
	}
}

func TestTrafficCollectorProviderAndBaselineFailuresWriteNothing(t *testing.T) {
	policy := trafficpolicy.TrafficCollectionPolicy{
		NodeUsageMode:     trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities:  []trafficpolicy.ClientTrafficIdentity{{ClientID: "client-a", XrayUserStatIdentity: "user-a"}},
		InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "in-a", XrayTag: "inbound-a"}},
	}
	statsError := errors.New("stats provider failed")
	statsProvider := &staticStatsProvider{err: statsError}
	reader := &mapCounterReader{}
	applier := &recordingCounterApplier{}
	collector := NewTrafficCollector(
		"node-a",
		&staticCollectionPolicyProvider{policy: policy},
		&sequenceBootProvider{values: []string{"boot-a"}},
		statsProvider,
		reader,
		applier,
	)
	if _, err := collector.CollectTrafficOnce(context.Background()); err == nil || !errors.Is(err, statsError) {
		t.Fatalf("stats failure = %v, want wrapped provider cause", err)
	}
	if len(reader.calls) != 0 || len(applier.calls) != 0 {
		t.Fatalf("stats failure side effects = reads=%#v writes=%#v, want none", reader.calls, applier.calls)
	}

	baselineError := errors.New("baseline provider failed")
	reader = &mapCounterReader{failures: map[counters.TrafficScope]error{
		{Type: "client", ID: "client-a"}: baselineError,
	}}
	statsProvider = &staticStatsProvider{stats: []xray.RawStat{{Name: "user>>>user-a>>>traffic>>>uplink", Value: 1}}}
	applier = &recordingCounterApplier{}
	collector = NewTrafficCollector(
		"node-a",
		&staticCollectionPolicyProvider{policy: policy},
		&sequenceBootProvider{values: []string{"boot-a", "boot-a"}},
		statsProvider,
		reader,
		applier,
	)
	if _, err := collector.CollectTrafficOnce(context.Background()); err == nil || !errors.Is(err, baselineError) {
		t.Fatalf("baseline failure = %v, want wrapped provider cause", err)
	}
	if len(applier.calls) != 0 {
		t.Fatalf("baseline failure writes = %#v, want none", applier.calls)
	}

	missingPolicy := derrors.NotFound("traffic policy is missing", "test.policy.Get")
	reader = &mapCounterReader{}
	applier = &recordingCounterApplier{}
	collector = NewTrafficCollector(
		"node-a",
		&staticCollectionPolicyProvider{err: missingPolicy},
		&sequenceBootProvider{values: []string{"boot-a"}},
		&staticStatsProvider{stats: statsProvider.stats},
		reader,
		applier,
	)
	if _, err := collector.CollectTrafficOnce(context.Background()); err == nil || !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("missing policy = %v, want not-found policy cause", err)
	}
	if len(reader.calls) != 0 || len(applier.calls) != 0 {
		t.Fatalf("missing policy side effects = reads=%#v writes=%#v, want none", reader.calls, applier.calls)
	}

	invalidPolicy := policy
	invalidPolicy.NodeUsageMode = trafficpolicy.NodeUsageMode("invalid")
	reader = &mapCounterReader{}
	applier = &recordingCounterApplier{}
	collector = NewTrafficCollector(
		"node-a",
		&staticCollectionPolicyProvider{policy: invalidPolicy},
		&sequenceBootProvider{values: []string{"boot-a"}},
		&staticStatsProvider{stats: statsProvider.stats},
		reader,
		applier,
	)
	if _, err := collector.CollectTrafficOnce(context.Background()); err == nil {
		t.Fatal("invalid policy error = nil, want validation error")
	}
	if len(reader.calls) != 0 || len(applier.calls) != 0 {
		t.Fatalf("invalid policy side effects = reads=%#v writes=%#v, want none", reader.calls, applier.calls)
	}

	reader = &mapCounterReader{}
	applier = &recordingCounterApplier{}
	bootChangeCollector := NewTrafficCollector(
		"node-a",
		&staticCollectionPolicyProvider{policy: policy},
		&sequenceBootProvider{values: []string{"boot-a", "boot-b"}},
		&staticStatsProvider{stats: statsProvider.stats},
		reader,
		applier,
	)
	bootChangeReport, err := bootChangeCollector.CollectTrafficOnce(context.Background())
	if err == nil || !bootChangeReport.BootChanged {
		t.Fatalf("boot change report = %#v, error = %v, want boot change error", bootChangeReport, err)
	}
	if len(reader.calls) != 0 || len(applier.calls) != 0 {
		t.Fatalf("boot change side effects = reads=%#v writes=%#v, want none", reader.calls, applier.calls)
	}
}

type staticCollectionPolicyProvider struct {
	policy trafficpolicy.TrafficCollectionPolicy
	err    error
}

func (p *staticCollectionPolicyProvider) CurrentTrafficCollectionPolicy(context.Context) (trafficpolicy.TrafficCollectionPolicy, error) {
	return p.policy, p.err
}

type sequenceBootProvider struct {
	values []string
	index  int
}

func (p *sequenceBootProvider) GetXrayBootID(context.Context) (string, error) {
	if p.index >= len(p.values) {
		return "", errors.New("unexpected boot provider call")
	}
	value := p.values[p.index]
	p.index++
	return value, nil
}

type staticStatsProvider struct {
	stats []xray.RawStat
	err   error
	calls []statsCall
}

type statsCall struct {
	pattern string
	reset   bool
}

func (p *staticStatsProvider) QueryStats(_ context.Context, pattern string, reset bool) ([]xray.RawStat, error) {
	p.calls = append(p.calls, statsCall{pattern: pattern, reset: reset})
	return p.stats, p.err
}

type recordingCounterReader struct {
	scopes []counters.TrafficScope
}

func (r *recordingCounterReader) Get(scope counters.TrafficScope) (counters.TrafficCounter, error) {
	r.scopes = append(r.scopes, scope)
	return counters.TrafficCounter{}, derrors.NotFound("missing test counter", "test.counter.Get")
}

type appliedCounterCall struct {
	scope       counters.TrafficScope
	directional counters.TrafficDelta
	cycle       int64
	rawUplink   int64
	rawDownlink int64
	bootID      string
}

type recordingCounterApplier struct {
	calls []appliedCounterCall
}

func (a *recordingCounterApplier) ApplyCounterDelta(scope counters.TrafficScope, directional counters.TrafficDelta, cycle, rawUplink, rawDownlink int64, bootID string) (counters.TrafficCounter, error) {
	a.calls = append(a.calls, appliedCounterCall{
		scope:       scope,
		directional: directional,
		cycle:       cycle,
		rawUplink:   rawUplink,
		rawDownlink: rawDownlink,
		bootID:      bootID,
	})
	return counters.TrafficCounter{Scope: scope}, nil
}

type mapCounterReader struct {
	counters map[counters.TrafficScope]counters.TrafficCounter
	failures map[counters.TrafficScope]error
	calls    []counters.TrafficScope
}

func (r *mapCounterReader) Get(scope counters.TrafficScope) (counters.TrafficCounter, error) {
	r.calls = append(r.calls, scope)
	if err := r.failures[scope]; err != nil {
		return counters.TrafficCounter{}, err
	}
	counter, ok := r.counters[scope]
	if !ok {
		return counters.TrafficCounter{}, derrors.NotFound("missing test counter", "test.counter.Get")
	}
	return counter, nil
}

func mustTrafficTestCounter(t *testing.T, repository *counters.CounterRepo, scope counters.TrafficScope) counters.TrafficCounter {
	t.Helper()
	counter, err := repository.Get(scope)
	if err != nil {
		t.Fatalf("CounterRepo.Get(%#v) error = %v", scope, err)
	}
	return counter
}
