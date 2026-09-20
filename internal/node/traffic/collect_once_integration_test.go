package traffic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const collectOncePinnedXraySHA256 = "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d"

func TestCollectTrafficOnceAgainstPinnedXrayAndReopenedState(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray CollectTrafficOnce integration test")
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("XRAY_BINARY is not usable: %v", err)
	}
	versionOutput, err := exec.Command(binary, "version").Output()
	if err != nil {
		t.Fatalf("read pinned Xray version: %v", err)
	}
	version := strings.TrimSpace(string(versionOutput))
	if !strings.Contains(version, "26.7.28") || !strings.Contains(version, "5ca6f4b") {
		t.Fatalf("XRAY_BINARY version = %q, want pinned v26.7.28 / 5ca6f4b", version)
	}
	binaryBytes, err := os.ReadFile(binary)
	if err != nil {
		t.Fatalf("read pinned Xray binary: %v", err)
	}
	digest := sha256.Sum256(binaryBytes)
	if got := hex.EncodeToString(digest[:]); got != collectOncePinnedXraySHA256 {
		t.Fatalf("XRAY_BINARY sha256 = %s, want pinned %s", got, collectOncePinnedXraySHA256)
	}
	t.Logf("pinned Xray: %s; sha256=%s", version, collectOncePinnedXraySHA256)

	apiPort := trafficFreeTCPPort(t)
	inboundAPort := trafficFreeTCPPort(t)
	inboundBPort := trafficFreeTCPPort(t)
	apiEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	clientID := "collect-client"
	clientUUID := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	clientStatIdentity := "collect-once@example.test"
	compiled := compileCollectTrafficNode(t, apiEndpoint, inboundAPort, inboundBPort, clientID, clientUUID, clientStatIdentity)
	if !json.Valid(compiled.JSON) {
		t.Fatalf("CompileNode() returned invalid JSON: %s", compiled.JSON)
	}
	policy := collectTrafficPolicyFromCompiled(t, compiled)
	t.Logf("compiler JSON/maps: client=%#v inbounds=%#v outbounds=%#v", compiled.ClientIdentities, compiled.InboundBindings, compiled.OutboundIdentities)
	if len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != clientID || compiled.ClientIdentities[0].CoreEmail != clientStatIdentity {
		t.Fatalf("compiled client map = %#v, want one %s -> %s identity", compiled.ClientIdentities, clientID, clientStatIdentity)
	}
	if len(compiled.InboundBindings) != 2 {
		t.Fatalf("compiled inbound bindings = %#v, want two", compiled.InboundBindings)
	}
	for _, binding := range compiled.InboundBindings {
		if len(binding.ClientIDs) != 1 || binding.ClientIDs[0] != clientID {
			t.Fatalf("compiled binding = %#v, want the same single client %q", binding, clientID)
		}
	}

	configPath := filepath.Join(t.TempDir(), "compiled-xray.json")
	if err := os.WriteFile(configPath, compiled.JSON, 0o600); err != nil {
		t.Fatalf("write compiler JSON: %v", err)
	}
	if output, err := exec.Command(binary, "run", "-test", "-c", configPath).CombinedOutput(); err != nil {
		t.Fatalf("pinned Xray rejected actual CompileNode JSON: %v\n%s", err, output)
	}

	process := exec.Command(binary, "run", "-c", configPath)
	var xrayLogs bytes.Buffer
	process.Stdout = &xrayLogs
	process.Stderr = &xrayLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray with compiler JSON: %v", err)
	}
	processDone := make(chan struct{})
	go func() {
		_ = process.Wait()
		close(processDone)
	}()
	t.Cleanup(func() {
		_ = process.Process.Kill()
		select {
		case <-processDone:
		case <-time.After(2 * time.Second):
			t.Error("pinned Xray did not exit after cleanup")
		}
		if t.Failed() && xrayLogs.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", xrayLogs.String())
		}
	})

	inboundAEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(inboundAPort))
	inboundBEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(inboundBPort))
	trafficWaitForTCP(t, apiEndpoint, processDone)
	trafficWaitForTCP(t, inboundAEndpoint, processDone)
	trafficWaitForTCP(t, inboundBEndpoint, processDone)
	echo := startCollectTrafficEcho(t)
	payloadA := []byte("collect-once-real-inbound-a")
	payloadB := []byte("collect-once-real-inbound-b")
	if got, err := collectTrafficVLESSRoundTrip(inboundAEndpoint, clientUUID, echo.endpoint, payloadA); err != nil {
		t.Fatalf("real VLESS traffic through compiled inbound A: %v", err)
	} else if !bytes.Equal(got, payloadA) {
		t.Fatalf("inbound A VLESS response = %q, want %q", got, payloadA)
	}
	if got, err := collectTrafficVLESSRoundTrip(inboundBEndpoint, clientUUID, echo.endpoint, payloadB); err != nil {
		t.Fatalf("real VLESS traffic through compiled inbound B: %v", err)
	} else if !bytes.Equal(got, payloadB) {
		t.Fatalf("inbound B VLESS response = %q, want %q", got, payloadB)
	}
	if !echo.waitForConnections(2, time.Second) {
		t.Fatal("both real VLESS requests did not reach the loopback destination")
	}

	dbPath := filepath.Join(t.TempDir(), "node-state.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	migrationReport, err := statecore.MigrateStateDB(db)
	if err != nil {
		_ = db.Close()
		t.Fatalf("MigrateStateDB() error = %v", err)
	}
	t.Logf("production MigrateStateDB applied=%#v current_version=%d", migrationReport.Applied, migrationReport.CurrentVersion)
	meta := statecore.NewMetaRepository(db)
	const expectedNodeID = "collect-node-real"
	if err := meta.SetMeta(statecore.NodeIDMetaKey, expectedNodeID); err != nil {
		_ = db.Close()
		t.Fatalf("SetMeta(node.id) error = %v", err)
	}
	nodeID, err := meta.GetMeta(statecore.NodeIDMetaKey)
	if err != nil {
		_ = db.Close()
		t.Fatalf("GetMeta(node.id) error = %v", err)
	}
	if nodeID != expectedNodeID {
		_ = db.Close()
		t.Fatalf("GetMeta(node.id) = %q, want %q", nodeID, expectedNodeID)
	}
	policyRepository := statepolicy.NewRepository(db)
	if err := policyRepository.ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		_ = db.Close()
		t.Fatalf("ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	counterRepository := counters.NewCounterRepo(db)
	statsProvider := &recordingIntegrationStatsProvider{delegate: xray.NewStatsProvider(apiEndpoint)}
	bootProvider := &processBootProvider{pid: process.Process.Pid}
	collector := NewTrafficCollector(
		nodeID,
		policyRepository,
		bootProvider,
		statsProvider,
		counterRepository,
		NewCounterService(counterRepository),
	)

	firstContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	first, err := collector.CollectTrafficOnce(firstContext)
	cancel()
	if err != nil {
		t.Fatalf("first real CollectTrafficOnce() error = %v", err)
	}
	if first.RawStats == 0 || first.CountersUpdated != 5 || first.CommittedNodeUsageDelta <= 0 || first.BootChanged {
		t.Fatalf("first real collection report = %#v, want mapped five writes, positive node usage, stable boot", first)
	}
	if len(statsProvider.calls) != 1 || statsProvider.calls[0].pattern != "" || statsProvider.calls[0].reset {
		t.Fatalf("first real QueryStats calls = %#v, want exactly (pattern=%q, reset=false)", statsProvider.calls, "")
	}
	userUplink, userDownlink := uniqueIntegrationUserStats(t, statsProvider.responses[0], clientStatIdentity)
	bootID, starttime, err := bootProvider.readProcessIdentity()
	if err != nil {
		t.Fatalf("read real Core /proc identity: %v", err)
	}
	t.Logf("real Core resource: pid=%d /proc/%d starttime=%d boot_id=%s", bootProvider.pid, bootProvider.pid, starttime, bootID)

	clientCounter := mustIntegrationCounter(t, counterRepository, counters.TrafficScope{Type: "client", ID: clientID})
	inboundACounter := mustIntegrationCounter(t, counterRepository, counters.TrafficScope{Type: "inbound", ID: "inbound-a"})
	inboundBCounter := mustIntegrationCounter(t, counterRepository, counters.TrafficScope{Type: "inbound", ID: "inbound-b"})
	outboundCounter := mustIntegrationCounter(t, counterRepository, counters.TrafficScope{Type: "outbound", ID: "collect-direct"})
	nodeCounter := mustIntegrationCounter(t, counterRepository, counters.TrafficScope{Type: "node", ID: nodeID})
	if clientCounter.UplinkTotal != userUplink || clientCounter.DownlinkTotal != userDownlink || clientCounter.LastRawUplink != userUplink || clientCounter.LastRawDownlink != userDownlink || clientCounter.CycleUsage != userUplink+userDownlink {
		t.Fatalf("real user counter = %#v, want one aggregate user stat (%d,%d) with matching raw/cycle", clientCounter, userUplink, userDownlink)
	}
	t.Logf("real unique user stat %q=(uplink=%d,downlink=%d); client counter=%#v", clientStatIdentity, userUplink, userDownlink, clientCounter)
	if inboundACounter.UplinkTotal+inboundACounter.DownlinkTotal <= 0 || inboundBCounter.UplinkTotal+inboundBCounter.DownlinkTotal <= 0 {
		t.Fatalf("real inbound counters = A %#v B %#v, want positive traffic through both entries", inboundACounter, inboundBCounter)
	}
	if outboundCounter.UplinkTotal+outboundCounter.DownlinkTotal <= 0 {
		t.Fatalf("real outbound counter = %#v, want positive traffic", outboundCounter)
	}
	if nodeCounter.UplinkTotal != inboundACounter.UplinkTotal+inboundACounter.DownlinkTotal+inboundBCounter.UplinkTotal+inboundBCounter.DownlinkTotal {
		t.Fatalf("real node inbound-total lane = %d, want mapped inbound total %d", nodeCounter.UplinkTotal, inboundACounter.UplinkTotal+inboundACounter.DownlinkTotal+inboundBCounter.UplinkTotal+inboundBCounter.DownlinkTotal)
	}
	if nodeCounter.DownlinkTotal != outboundCounter.UplinkTotal+outboundCounter.DownlinkTotal {
		t.Fatalf("real node outbound-total lane = %d, want mapped outbound total %d", nodeCounter.DownlinkTotal, outboundCounter.UplinkTotal+outboundCounter.DownlinkTotal)
	}
	if nodeCounter.LastRawUplink != inboundACounter.LastRawUplink+inboundACounter.LastRawDownlink+inboundBCounter.LastRawUplink+inboundBCounter.LastRawDownlink || nodeCounter.LastRawDownlink != outboundCounter.LastRawUplink+outboundCounter.LastRawDownlink || nodeCounter.XrayBootID != bootID {
		t.Fatalf("real node raw/boot = (%d,%d,%q), want mapped lanes (%d,%d) and process boot %q", nodeCounter.LastRawUplink, nodeCounter.LastRawDownlink, nodeCounter.XrayBootID, inboundACounter.LastRawUplink+inboundACounter.LastRawDownlink+inboundBCounter.LastRawUplink+inboundBCounter.LastRawDownlink, outboundCounter.LastRawUplink+outboundCounter.LastRawDownlink, bootID)
	}
	t.Logf("real mapped counters: inbound-a=%#v inbound-b=%#v outbound=%#v node=%#v", inboundACounter, inboundBCounter, outboundCounter, nodeCounter)
	beforeSnapshotCounters, err := counterRepository.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List() before SnapshotTraffic() error = %v", err)
	}
	snapshotter := NewTrafficSnapshotter(nodeID, counterRepository)
	firstSnapshot, err := snapshotter.SnapshotTraffic()
	if err != nil {
		t.Fatalf("first SnapshotTraffic() error = %v", err)
	}
	wantSnapshot := trafficContributionSnapshotFromCounters(nodeID, clientCounter, inboundACounter, inboundBCounter, outboundCounter, nodeCounter)
	if !reflect.DeepEqual(firstSnapshot, wantSnapshot) {
		t.Fatalf("first SnapshotTraffic() = %#v, want %#v", firstSnapshot, wantSnapshot)
	}
	secondSnapshot, err := snapshotter.SnapshotTraffic()
	if err != nil {
		t.Fatalf("second SnapshotTraffic() error = %v", err)
	}
	if !reflect.DeepEqual(secondSnapshot, firstSnapshot) {
		t.Fatalf("second SnapshotTraffic() = %#v, want unchanged first snapshot %#v", secondSnapshot, firstSnapshot)
	}
	afterSnapshotCounters, err := counterRepository.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List() after SnapshotTraffic() error = %v", err)
	}
	if !reflect.DeepEqual(afterSnapshotCounters, beforeSnapshotCounters) {
		t.Fatalf("counters changed across pure snapshots: before=%#v after=%#v", beforeSnapshotCounters, afterSnapshotCounters)
	}
	if len(statsProvider.calls) != 1 {
		t.Fatalf("SnapshotTraffic() changed QueryStats calls = %#v, want one collection call", statsProvider.calls)
	}
	beforeClient := clientCounter
	beforeNode := nodeCounter

	if err := db.Close(); err != nil {
		t.Fatalf("close first production SQLite handle: %v", err)
	}
	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("reopen production SQLite state: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	reopenMigrationReport, err := statecore.MigrateStateDB(reopened)
	if err != nil {
		t.Fatalf("MigrateStateDB() after reopen error = %v", err)
	}
	if len(reopenMigrationReport.Applied) != 0 || reopenMigrationReport.CurrentVersion != migrationReport.CurrentVersion {
		t.Fatalf("reopen migration report = %#v, want no-op version %d", reopenMigrationReport, migrationReport.CurrentVersion)
	}
	reopenedCounters := counters.NewCounterRepo(reopened)
	beforeRetry := mustIntegrationCounter(t, reopenedCounters, counters.TrafficScope{Type: "node", ID: nodeID})
	reopenedSnapshot, err := NewTrafficSnapshotter(nodeID, reopenedCounters).SnapshotTraffic()
	if err != nil {
		t.Fatalf("SnapshotTraffic() after reopen before collection error = %v", err)
	}
	if !reflect.DeepEqual(reopenedSnapshot, firstSnapshot) {
		t.Fatalf("reopened SnapshotTraffic() = %#v, want first persisted snapshot %#v", reopenedSnapshot, firstSnapshot)
	}
	afterReopenSnapshotCounters, err := reopenedCounters.List(counters.CounterFilter{})
	if err != nil {
		t.Fatalf("CounterRepo.List() after reopen SnapshotTraffic() error = %v", err)
	}
	if !reflect.DeepEqual(afterReopenSnapshotCounters, beforeSnapshotCounters) {
		t.Fatalf("counters changed across reopen SnapshotTraffic(): before=%#v after=%#v", beforeSnapshotCounters, afterReopenSnapshotCounters)
	}
	if len(statsProvider.calls) != 1 {
		t.Fatalf("reopened SnapshotTraffic() changed QueryStats calls = %#v, want one collection call before retry", statsProvider.calls)
	}
	reopenedPolicy := statepolicy.NewRepository(reopened)
	reopenedCollector := NewTrafficCollector(
		nodeID,
		reopenedPolicy,
		bootProvider,
		statsProvider,
		reopenedCounters,
		NewCounterService(reopenedCounters),
	)
	secondContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	second, err := reopenedCollector.CollectTrafficOnce(secondContext)
	cancel()
	if err != nil {
		t.Fatalf("repeated CollectTrafficOnce() after SQLite reopen error = %v", err)
	}
	if second.RawStats == 0 || second.CountersUpdated != 5 || second.CommittedNodeUsageDelta != 0 || second.BootChanged {
		t.Fatalf("repeated real collection report = %#v, want five zero-delta writes and stable boot", second)
	}
	if len(statsProvider.calls) != 2 || statsProvider.calls[1].pattern != "" || statsProvider.calls[1].reset {
		t.Fatalf("repeated real QueryStats calls = %#v, want two exact reset=false calls", statsProvider.calls)
	}
	afterRetry := mustIntegrationCounter(t, reopenedCounters, counters.TrafficScope{Type: "node", ID: nodeID})
	afterClient := mustIntegrationCounter(t, reopenedCounters, counters.TrafficScope{Type: "client", ID: clientID})
	if afterRetry.UplinkTotal != beforeRetry.UplinkTotal || afterRetry.DownlinkTotal != beforeRetry.DownlinkTotal || afterRetry.CycleUsage != beforeRetry.CycleUsage || afterRetry.LastRawUplink != beforeRetry.LastRawUplink || afterRetry.LastRawDownlink != beforeRetry.LastRawDownlink || afterRetry.XrayBootID != beforeRetry.XrayBootID {
		t.Fatalf("repeated real node counter changed: before=%#v after=%#v", beforeRetry, afterRetry)
	}
	if afterClient.UplinkTotal != beforeClient.UplinkTotal || afterClient.DownlinkTotal != beforeClient.DownlinkTotal || afterClient.CycleUsage != beforeClient.CycleUsage || afterClient.LastRawUplink != beforeClient.LastRawUplink || afterClient.LastRawDownlink != beforeClient.LastRawDownlink || afterClient.XrayBootID != beforeClient.XrayBootID {
		t.Fatalf("repeated real client counter changed: before=%#v after=%#v", beforeClient, afterClient)
	}
	if afterRetry.LastRawUplink != beforeNode.LastRawUplink || afterRetry.LastRawDownlink != beforeNode.LastRawDownlink || afterRetry.XrayBootID != beforeNode.XrayBootID {
		t.Fatalf("repeated real node raw/boot changed: before=%#v after=%#v", beforeNode, afterRetry)
	}
}

func trafficContributionSnapshotFromCounters(nodeID string, client, inboundA, inboundB, outbound, node counters.TrafficCounter) trafficcontract.TrafficContributionSnapshot {
	observation := func(counter counters.TrafficCounter) trafficcontract.DirectionalTrafficObservation {
		return trafficcontract.DirectionalTrafficObservation{
			ScopeID:       counter.Scope.ID,
			UplinkTotal:   counter.UplinkTotal,
			DownlinkTotal: counter.DownlinkTotal,
			CycleUsage:    counter.CycleUsage,
			UpdatedAt:     counter.UpdatedAt,
		}
	}
	return trafficcontract.TrafficContributionSnapshot{
		NodeID: nodeID,
		Source: "persisted_node_counters",
		Node: &trafficcontract.NodeTrafficObservation{
			InboundTotal:  node.UplinkTotal,
			OutboundTotal: node.DownlinkTotal,
			CycleUsage:    node.CycleUsage,
			UpdatedAt:     node.UpdatedAt,
		},
		Clients:   []trafficcontract.DirectionalTrafficObservation{observation(client)},
		Inbounds:  []trafficcontract.DirectionalTrafficObservation{observation(inboundA), observation(inboundB)},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{observation(outbound)},
	}
}

func compileCollectTrafficNode(t *testing.T, apiAddress string, inboundAPort, inboundBPort int, clientID, clientUUID, clientStatIdentity string) compiler.CompiledNode {
	t.Helper()
	directOutboundID := "collect-direct"
	draft := ir.NodeDraft{
		NodeID:        "collect-node-real",
		SchemaVersion: ir.SchemaVersionV1,
		Inbounds: []ir.InboundConfig{
			{
				ID:                "inbound-a",
				Tag:               "collect-inbound-a",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              inboundAPort,
				ClientRefs:        []ir.ClientRef{{ClientID: clientID, Email: "display-a"}},
				DefaultOutboundID: directOutboundID,
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			},
			{
				ID:                "inbound-b",
				Tag:               "collect-inbound-b",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              inboundBPort,
				ClientRefs:        []ir.ClientRef{{ClientID: clientID, Email: "display-b"}},
				DefaultOutboundID: directOutboundID,
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			},
		},
		Outbounds: []ir.OutboundConfig{{
			ID:       directOutboundID,
			Tag:      directOutboundID,
			Protocol: ir.ProtocolFreedom,
		}},
	}
	client := ir.GlobalClient{
		ID:       clientID,
		Name:     "collect client",
		Identity: json.RawMessage(fmt.Sprintf(`{"uuid":%q}`, clientUUID)),
	}
	makeInbound := func(config ir.InboundConfig) inbound.ResolvedInbound {
		return inbound.ResolvedInbound{
			ResolvedInbound: ir.ResolvedInbound{InboundConfig: config, Clients: []ir.GlobalClient{client}},
			Transport:       transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:        security.SecurityConfig{Kind: security.KindNone},
		}
	}
	outboundCarrier := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: draft.Outbounds[0]},
		Freedom: outbound.FreedomConfig{
			DomainStrategy: "UseIPv4",
			FinalRules: []outbound.FreedomFinalRule{{
				Action:  "allow",
				Network: []string{"tcp"},
				IP:      []string{"127.0.0.0/8"},
			}},
		},
	}
	node, err := xraymodel.BuildNodeIR(xraymodel.NodeBuildInput{
		Draft:     draft,
		Inbounds:  []inbound.ResolvedInbound{makeInbound(draft.Inbounds[0]), makeInbound(draft.Inbounds[1])},
		Outbounds: []outbound.ResolvedOutbound{outboundCarrier},
	})
	if err != nil {
		t.Fatalf("BuildNodeIR() error = %v", err)
	}
	compiled, err := compiler.CompileNode(compiler.CompileInput{
		Node:                 node,
		ClientStatIdentities: []compiler.ClientStatIdentity{{ClientID: clientID, XrayUserStatIdentity: clientStatIdentity}},
		CoreType:             "xray",
		TargetVersion:        "26.7.28",
		APIAddress:           apiAddress,
	})
	if err != nil {
		t.Fatalf("CompileNode() error = %v", err)
	}
	return compiled
}

func collectTrafficPolicyFromCompiled(t *testing.T, compiled compiler.CompiledNode) trafficpolicy.TrafficCollectionPolicy {
	t.Helper()
	policy := trafficpolicy.TrafficCollectionPolicy{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut}
	for _, identity := range compiled.ClientIdentities {
		policy.ClientIdentities = append(policy.ClientIdentities, trafficpolicy.ClientTrafficIdentity{
			ClientID:             identity.ClientID,
			XrayUserStatIdentity: identity.CoreEmail,
		})
	}
	for _, binding := range compiled.InboundBindings {
		policy.InboundIdentities = append(policy.InboundIdentities, trafficpolicy.TaggedTrafficIdentity{
			ObjectID: binding.InboundID,
			XrayTag:  binding.Tag,
		})
	}
	for _, identity := range compiled.OutboundIdentities {
		policy.OutboundIdentities = append(policy.OutboundIdentities, trafficpolicy.TaggedTrafficIdentity{
			ObjectID: identity.OutboundID,
			XrayTag:  identity.Tag,
		})
	}
	if err := policy.Validate(); err != nil {
		t.Fatalf("policy assembled from compiler maps is invalid: %v", err)
	}
	return policy
}

type recordingIntegrationStatsProvider struct {
	delegate  *xray.StatsProvider
	calls     []statsCall
	responses [][]xray.RawStat
}

func (p *recordingIntegrationStatsProvider) QueryStats(ctx context.Context, pattern string, reset bool) ([]xray.RawStat, error) {
	p.calls = append(p.calls, statsCall{pattern: pattern, reset: reset})
	stats, err := p.delegate.QueryStats(ctx, pattern, reset)
	if err == nil {
		p.responses = append(p.responses, append([]xray.RawStat(nil), stats...))
	}
	return stats, err
}

func uniqueIntegrationUserStats(t *testing.T, stats []xray.RawStat, identity string) (int64, int64) {
	t.Helper()
	var uplink, downlink int64
	uplinkCount, downlinkCount := 0, 0
	for _, stat := range stats {
		parsed, recognized := ParseXrayStatName(stat.Name)
		if !recognized || parsed.Scope != ScopeUser || parsed.ID != identity {
			continue
		}
		switch parsed.Direction {
		case DirectionUplink:
			uplink = stat.Value
			uplinkCount++
		case DirectionDownlink:
			downlink = stat.Value
			downlinkCount++
		}
	}
	if uplinkCount != 1 || downlinkCount != 1 {
		t.Fatalf("user stats for %q = uplink count %d/downlink count %d in %#v, want one of each", identity, uplinkCount, downlinkCount, stats)
	}
	return uplink, downlink
}

type processBootProvider struct {
	pid int
}

func (p *processBootProvider) GetXrayBootID(context.Context) (string, error) {
	bootID, _, err := p.readProcessIdentity()
	return bootID, err
}

func (p *processBootProvider) readProcessIdentity() (string, uint64, error) {
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", p.pid))
	if err != nil {
		return "", 0, err
	}
	closingParen := strings.LastIndex(string(stat), ")")
	if closingParen < 0 {
		return "", 0, fmt.Errorf("/proc/%d/stat has no command terminator", p.pid)
	}
	fields := strings.Fields(string(stat)[closingParen+1:])
	if len(fields) <= 19 {
		return "", 0, fmt.Errorf("/proc/%d/stat has no starttime field", p.pid)
	}
	starttime, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("parse /proc/%d/stat starttime: %w", p.pid, err)
	}
	return xray.GetXrayBootID(p.pid, starttime), starttime, nil
}

type collectTrafficEcho struct {
	endpoint    string
	connections chan struct{}
}

func startCollectTrafficEcho(t *testing.T) *collectTrafficEcho {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for CollectTrafficOnce echo: %v", err)
	}
	echo := &collectTrafficEcho{endpoint: listener.Addr().String(), connections: make(chan struct{}, 8)}
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			select {
			case echo.connections <- struct{}{}:
			default:
			}
			go func() {
				defer connection.Close()
				buffer := make([]byte, 32*1024)
				for {
					read, err := connection.Read(buffer)
					if read > 0 {
						if _, writeErr := connection.Write(buffer[:read]); writeErr != nil {
							return
						}
					}
					if err != nil {
						return
					}
				}
			}()
		}
	}()
	t.Cleanup(func() { _ = listener.Close() })
	return echo
}

func (e *collectTrafficEcho) waitForConnections(want int, timeout time.Duration) bool {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for received := 0; received < want; received++ {
		select {
		case <-e.connections:
		case <-deadline.C:
			return false
		}
	}
	return true
}

func collectTrafficVLESSRoundTrip(endpoint, id, destination string, payload []byte) ([]byte, error) {
	connection, err := net.DialTimeout("tcp", endpoint, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer connection.Close()
	_ = connection.SetDeadline(time.Now().Add(2 * time.Second))

	decodedID, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil || len(decodedID) != 16 {
		return nil, fmt.Errorf("decode VLESS UUID: %w", err)
	}
	destinationHost, destinationPort, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, fmt.Errorf("split VLESS destination: %w", err)
	}
	port, err := strconv.ParseUint(destinationPort, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("parse VLESS destination port: %w", err)
	}
	destinationIP := net.ParseIP(destinationHost).To4()
	if destinationIP == nil {
		return nil, fmt.Errorf("VLESS destination is not IPv4: %s", destinationHost)
	}
	request := make([]byte, 0, 29+len(payload))
	request = append(request, 0)
	request = append(request, decodedID...)
	request = append(request, 0, 1, byte(port>>8), byte(port), 1)
	request = append(request, destinationIP...)
	request = append(request, payload...)
	if _, err := connection.Write(request); err != nil {
		return nil, err
	}
	responseHeader := make([]byte, 2)
	if _, err := io.ReadFull(connection, responseHeader); err != nil {
		return nil, err
	}
	if responseHeader[0] != 0 {
		return nil, fmt.Errorf("unexpected VLESS response version %d", responseHeader[0])
	}
	if responseHeader[1] != 0 {
		addons := make([]byte, int(responseHeader[1]))
		if _, err := io.ReadFull(connection, addons); err != nil {
			return nil, err
		}
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(connection, response); err != nil {
		return nil, err
	}
	return response, nil
}

func trafficFreeTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve TCP port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release TCP port: %v", err)
	}
	return port
}

func trafficWaitForTCP(t *testing.T, endpoint string, processDone <-chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", endpoint, 200*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return
		}
		select {
		case <-processDone:
			t.Fatalf("pinned Xray exited before %s became ready", endpoint)
		default:
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("pinned Xray endpoint %s did not become ready", endpoint)
}

func mustIntegrationCounter(t *testing.T, repository *counters.CounterRepo, scope counters.TrafficScope) counters.TrafficCounter {
	t.Helper()
	counter, err := repository.Get(scope)
	if err != nil {
		t.Fatalf("CounterRepo.Get(%#v) error = %v", scope, err)
	}
	return counter
}
