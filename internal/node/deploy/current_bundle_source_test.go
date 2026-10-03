package deploy

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/xray"
)

func TestCurrentBundleSourceRetainAndReadRecordedRevision(t *testing.T) {
	root := t.TempDir()
	stateDBPath := filepath.Join(root, "state.db")
	db, err := statecore.OpenStateDB(stateDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	running := stateslots.NewRunningConfigRepo(db)
	core := xray.ConfiguredCore{Binary: "/opt/xray/xray", ConfigPath: filepath.Join(root, "active.json")}
	observed := stateslots.RunningConfigState{
		RequestedRevisionID: "revision /一", RunningRevisionID: "revision /一",
		CoreType: "xray", CoreVersion: "26.7.28", BinaryPath: core.Binary, ConfigPath: core.ConfigPath,
		RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	config := json.RawMessage(`{"inbounds":[{"protocol":"hysteria","settings":{"clients":[{"auth":"original-secret","email":"user@example.test","level":3}]}}]}`)
	input := filepath.Join(root, "received.json")
	wire := currentBundleTestWire(t, observed.RunningRevisionID, config)
	if err := os.WriteFile(input, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RetainAppliedBundle(input, stateDBPath, observed, core); err != nil {
		t.Fatal(err)
	}
	path := currentBundlePath(stateDBPath, observed.RunningRevisionID)
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, wire) {
		t.Fatalf("retained wire differs: %v", err)
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("source directory permission = %v, %v", info, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("source file permission = %v, %v", info, err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); !reflect.DeepEqual(got, CurrentBundleConfig{}) || !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatalf("unrecorded source was readable: %#v, %v", got, err)
	}
	if err := running.Upsert(observed); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCurrentBundle(stateDBPath, running, core)
	if err != nil || got.RevisionID != observed.RunningRevisionID || got.CoreType != "xray" || got.CoreVersion != "26.7.28" || got.Core != core || !bytes.Equal(got.CompleteConfig, config) {
		t.Fatalf("current source = %#v, %v", got, err)
	}
	if err := RetainAppliedBundle(input, stateDBPath, observed, core); err != nil {
		t.Fatalf("identical repeat failed: %v", err)
	}
	if err := os.WriteFile(input, append(append([]byte{}, wire...), '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RetainAppliedBundle(input, stateDBPath, observed, core); !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatalf("different wire under same revision: %v", err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, wire) {
		t.Fatal("conflicting repeat changed retained wire")
	}

	failed := observed
	failed.RequestedRevisionID = "later-request"
	failed.RuntimeState, failed.Status = bundle.RuntimeStateRestored, bundle.StatusFailed
	if err := running.Upsert(failed); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); err != nil || got.RevisionID != observed.RunningRevisionID || !bytes.Equal(got.CompleteConfig, config) {
		t.Fatalf("restored state did not select old running revision: %#v, %v", got, err)
	}
	newObserved := observed
	newObserved.RequestedRevisionID, newObserved.RunningRevisionID = "new-revision", "new-revision"
	if err := RetainAppliedBundle(input, stateDBPath, newObserved, core); !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatalf("wrong new revision: %v", err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); err != nil || got.RevisionID != observed.RunningRevisionID {
		t.Fatalf("failed new retain damaged old source: %#v, %v", got, err)
	}
	if err := running.Upsert(newObserved); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); !reflect.DeepEqual(got, CurrentBundleConfig{}) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing new source fell back to old: %#v, %v", got, err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, wire) {
		t.Fatal("new revision failure damaged old source")
	}
}

func TestReadTrafficRuntimeBundlePairsSourceAndCurrentRestrictions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "state.db")
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	core := xray.ConfiguredCore{Binary: "/opt/xray/xray", ConfigPath: filepath.Join(root, "active.json")}
	state := stateslots.RunningConfigState{RequestedRevisionID: "rev", RunningRevisionID: "rev", CoreType: "xray", CoreVersion: "26.7.28",
		BinaryPath: core.Binary, ConfigPath: core.ConfigPath, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded}
	quota := int64(100)
	policy := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: &quota,
		ClientIdentities:    []trafficpolicy.ClientTrafficIdentity{{ClientID: "client", XrayUserStatIdentity: "client@stats.test"}},
		InboundIdentities:   []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "in", XrayTag: "v"}},
		OutboundIdentities:  []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "out", XrayTag: "out"}},
		ClientEligibilities: []trafficpolicy.ClientEligibility{{ClientID: "client", Eligible: true}},
		InboundMemberships:  []trafficpolicy.InboundMembership{{InboundID: "in", Protocol: "vless", ClientIDs: []string{"client"}}}}
	config := json.RawMessage(`{"api":{"tag":"xui-api","services":["StatsService","HandlerService"]},"stats":{},"inbounds":[{"tag":"xui-api","listen":"127.0.0.1","port":19085,"protocol":"dokodemo-door","settings":{"address":"127.0.0.1","network":"tcp"}},{"tag":"v","protocol":"vless","settings":{"decryption":"none","clients":[{"id":"11111111-1111-4111-8111-111111111111","email":"client@stats.test"}]}}],"outbounds":[{"tag":"out","protocol":"freedom"}],"routing":{"rules":[{"type":"field","inboundTag":["xui-api"],"outboundTag":"xui-api"}]},"policy":{"system":{"statsInboundUplink":true,"statsInboundDownlink":true,"statsOutboundUplink":true,"statsOutboundDownlink":true},"levels":{"0":{"statsUserUplink":true,"statsUserDownlink":true}}}}`)
	packed := bundle.NewBundle(bundle.Manifest{SchemaVersion: bundle.SchemaVersionV2, NodeID: "node-1", RevisionID: "rev", CoreType: "xray", CoreVersion: "26.7.28"})
	if err := packed.AddComponent(bundle.ComponentDescriptor{Name: "core", Kind: bundle.KindCoreConfig, JSON: config}); err != nil {
		t.Fatal(err)
	}
	policyJSON, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	if err := packed.AddComponent(bundle.ComponentDescriptor{Name: "policy", Kind: bundle.KindTrafficPolicy, JSON: policyJSON}); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(packed)
	if err != nil {
		t.Fatal(err)
	}
	received := filepath.Join(root, "received.json")
	if err := os.WriteFile(received, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RetainAppliedBundle(received, path, state, core); err != nil {
		t.Fatal(err)
	}
	running := stateslots.NewRunningConfigRepo(db)
	if err := running.Upsert(state); err != nil {
		t.Fatal(err)
	}
	current := policy
	zero := int64(0)
	current.NodeQuotaBytes = &zero
	current.ClientEligibilities = []trafficpolicy.ClientEligibility{{ClientID: "client", Reason: "quota_exhausted"}}
	read := func(nodeID, api string, p trafficpolicy.TrafficPolicyDocument) error {
		_, err := ReadTrafficRuntimeBundle(path, running, core, nodeID, p, api)
		return err
	}
	source, err := ReadTrafficRuntimeBundle(path, running, core, "node-1", current, "127.0.0.1:19085")
	if err != nil || source.NodeID != "node-1" || !bytes.Equal(source.CompleteConfig, config) || !bytes.Equal(source.TrafficPolicyJSON, policyJSON) {
		t.Fatalf("original source with current quota/B: %v", err)
	}
	if err := read("other-node", "127.0.0.1:19085", current); !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatal("wrong Meta Node accepted", err)
	}
	if err := read("node-1", "127.0.0.1:19086", current); err == nil {
		t.Fatal("different API accepted")
	}
	mismatched := current
	mismatched.OutboundIdentities = []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "other-out", XrayTag: "out"}}
	if err := read("node-1", "127.0.0.1:19085", mismatched); err == nil {
		t.Fatal("different canonical map accepted")
	}
	legacy := current
	legacy.NodeQuotaBytes, legacy.ClientEligibilities, legacy.InboundMemberships = nil, nil, nil
	if err := legacy.Validate(); err != nil {
		t.Fatal("collection compatibility changed", err)
	}
	if err := read("node-1", "127.0.0.1:19085", legacy); err == nil {
		t.Fatal("legacy collection qualified for daily runtime")
	}
	if got, err := os.ReadFile(currentBundlePath(path, "rev")); err != nil || !bytes.Equal(got, wire) {
		t.Fatal("pairing modified original source", err)
	}
}

func TestCurrentBundleSourceRejectsInvalidAndMismatchedSource(t *testing.T) {
	root := t.TempDir()
	stateDBPath := filepath.Join(root, "state.db")
	db, err := statecore.OpenStateDB(stateDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	running := stateslots.NewRunningConfigRepo(db)
	core := xray.ConfiguredCore{Binary: "/opt/xray/xray", ConfigPath: filepath.Join(root, "active.json")}
	state := stateslots.RunningConfigState{
		RequestedRevisionID: "rev-1", RunningRevisionID: "rev-1", CoreType: "xray", CoreVersion: "26.7.28",
		BinaryPath: core.Binary, ConfigPath: core.ConfigPath, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	input := filepath.Join(root, "received.json")
	if err := os.WriteFile(input, currentBundleTestWire(t, "rev-1", json.RawMessage(`[]`)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RetainAppliedBundle(input, stateDBPath, state, core); !errors.Is(err, ErrCurrentBundleSourceInvalid) {
		t.Fatalf("non-object CoreConfig: %v", err)
	}
	if _, err := os.Stat(currentBundlePath(stateDBPath, "rev-1")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid input left target: %v", err)
	}
	if err := os.WriteFile(input, currentBundleTestWire(t, "rev-1", json.RawMessage(`{"inbounds":[]}`)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RetainAppliedBundle(input, stateDBPath, state, core); err != nil {
		t.Fatal(err)
	}
	if err := running.Upsert(state); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, xray.ConfiguredCore{Binary: core.Binary, ConfigPath: "wrong"}); !reflect.DeepEqual(got, CurrentBundleConfig{}) || !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatalf("wrong actual Core path: %#v, %v", got, err)
	}
	path := currentBundlePath(stateDBPath, "rev-1")
	if err := os.WriteFile(path, []byte(`{"manifest":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); !reflect.DeepEqual(got, CurrentBundleConfig{}) || !errors.Is(err, ErrCurrentBundleSourceInvalid) {
		t.Fatalf("corrupt source: %#v, %v", got, err)
	}
	if err := os.WriteFile(path, currentBundleTestWire(t, "other", json.RawMessage(`{}`)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); !reflect.DeepEqual(got, CurrentBundleConfig{}) || !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatalf("wrong revision source: %#v, %v", got, err)
	}
	wrongVersion := bytes.Replace(currentBundleTestWire(t, "rev-1", json.RawMessage(`{}`)), []byte("26.7.28"), []byte("26.8.1"), 1)
	if err := os.WriteFile(path, wrongVersion, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrentBundle(stateDBPath, running, core); !reflect.DeepEqual(got, CurrentBundleConfig{}) || !errors.Is(err, ErrCurrentBundleSourceMismatch) {
		t.Fatalf("wrong Core version source: %#v, %v", got, err)
	}
}

func currentBundleTestWire(t *testing.T, revisionID string, config json.RawMessage) []byte {
	t.Helper()
	b := bundle.NewBundle(bundle.Manifest{SchemaVersion: bundle.SchemaVersionV2, NodeID: "node-1", RevisionID: revisionID, CoreType: "xray", CoreVersion: "26.7.28"})
	if err := b.AddComponent(bundle.ComponentDescriptor{Name: "core-config", Kind: bundle.KindCoreConfig, JSON: config}); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return wire
}
