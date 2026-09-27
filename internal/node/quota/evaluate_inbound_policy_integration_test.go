package quota

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestEvaluateInboundPolicyFromCompiledAndPersistedSources(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-a"
	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controllerDB.Close() })
	if _, err := app.RunControllerMigrations(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(controllerDB)
	if _, err := storecredentials.NewRepository(controllerDB, tx).Create(ctx, controllercredentials.SSHCredential{
		ID: "credential-a", Name: "credential-a", Kind: controllercredentials.CredentialKindPassword,
		Username: "root", EncryptedSecret: []byte("opaque-test-ciphertext"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(controllerDB, tx).Create(ctx, controllernodes.Node{
		ID: nodeID, Alias: "node-a", Host: "127.0.0.1", SSHPort: 22, CredentialID: "credential-a",
	}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(controllerDB, tx)
	for _, item := range []struct{ id, uuid string }{
		{"client-on", "11111111-1111-4111-8111-111111111111"},
		{"client-off", "22222222-2222-4222-8222-222222222222"},
	} {
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{
			ID: item.id, Name: item.id, Email: item.id + "@example.test", VLESSUUID: item.uuid, HY2Auth: "auth-" + item.id,
			XrayUserStatIdentity: "core-" + item.id + "@example.test",
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, binding := range []controllerclients.NodeClientBinding{
		{NodeID: nodeID, ClientID: "client-on", InboundIDs: []string{"in-a"}, Enabled: true},
		{NodeID: nodeID, ClientID: "client-off", InboundIDs: []string{"in-a"}, Enabled: false},
	} {
		if _, err := clients.UpsertBinding(ctx, binding); err != nil {
			t.Fatal(err)
		}
	}
	drafts := storedrafts.NewRepository(controllerDB, tx)
	if _, err := drafts.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatal(err)
	}
	document := controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{{
			ID: "in-a", Tag: "tag-a", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 12001,
			DefaultOutboundID: "out-a", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
			Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:  security.SecurityConfig{Kind: security.KindNone},
		}},
		Outbounds: []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{
			ID: "out-a", Tag: "out-tag", Protocol: ir.ProtocolFreedom,
		}}},
		Core:     controllerdrafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:19085"},
		RawPatch: controllerdrafts.RawPatch{Value: json.RawMessage("null")},
	}
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 2, Document: document}); err != nil {
		t.Fatal(err)
	}
	preview := controllerdrafts.NewPreviewService(tx, drafts, clients)
	frozen, err := preview.CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if len(frozen.Compiled.InboundBindings) != 1 || frozen.Compiled.InboundBindings[0].InboundID != "in-a" ||
		!reflect.DeepEqual(frozen.Compiled.InboundBindings[0].ClientIDs, []string{"client-on"}) {
		t.Fatalf("enabled/disabled compiled members = %#v", frozen.Compiled.InboundBindings)
	}
	quotaRepo := storetraffic.NewRepository(controllerDB)
	if _, err := quotaRepo.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: "client-on", QuotaBytes: 100, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, storetraffic.NewContributionRepository(controllerDB))
	buildPolicy := func(compiledMembers bool, limit int64) trafficpolicy.TrafficPolicyDocument {
		t.Helper()
		if _, err := quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: limit, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
			t.Fatal(err)
		}
		quota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
		if err != nil {
			t.Fatal(err)
		}
		current := frozen
		if !compiledMembers {
			current, err = preview.CompileFrozen(ctx, nodeID)
			if err != nil {
				t.Fatal(err)
			}
		}
		policy, err := controllertraffic.BuildTrafficPolicy(ctx, quota, current.Compiled, eligibility, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		if len(policy.InboundMemberships) != 1 || policy.InboundMemberships[0].InboundID != "in-a" ||
			policy.InboundMemberships[0].Protocol != "vless" {
			t.Fatalf("matched inbound membership = %#v", policy.InboundMemberships)
		}
		return policy
	}
	policy := buildPolicy(true, 5)
	if len(policy.ClientEligibilities) != 1 || policy.ClientEligibilities[0].ClientID != "client-on" ||
		policy.ClientEligibilities[0].Eligible || policy.ClientEligibilities[0].Reason != "disabled" ||
		!reflect.DeepEqual(policy.InboundMemberships[0].ClientIDs, []string{"client-on"}) {
		t.Fatalf("B-rejected client remains in compiled membership: %#v", policy)
	}
	nodePath := filepath.Join(t.TempDir(), "node.db")
	nodeDB, err := statecore.OpenStateDB(nodePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	policyReader := statepolicy.NewRepository(nodeDB)
	if err := policyReader.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	nodeScope := counters.TrafficScope{Type: "node", ID: nodeID}
	if _, err := counters.NewCounterRepo(nodeDB).AddDelta(nodeScope, counters.TrafficDelta{Uplink: 100, Downlink: 80}, 4, 120, 90, "boot-a"); err != nil {
		t.Fatal(err)
	}
	if err := nodeDB.Close(); err != nil {
		t.Fatal(err)
	}
	nodeDB, err = statecore.OpenStateDB(nodePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nodeDB.Close() })
	policyReader = statepolicy.NewRepository(nodeDB)
	counterReader := counters.NewCounterRepo(nodeDB)
	assertDecision := func(want Decision) {
		t.Helper()
		beforePolicy, err := policyReader.CurrentTrafficPolicy(ctx)
		if err != nil {
			t.Fatal(err)
		}
		beforeCounter, err := counterReader.Get(nodeScope)
		if err != nil {
			t.Fatal(err)
		}
		if beforeCounter.CycleUsage != 4 || beforeCounter.UplinkTotal != 100 || beforeCounter.LastRawUplink != 120 {
			t.Fatalf("node cycle counter source = %#v", beforeCounter)
		}
		got, err := evaluateInboundFromReaders(ctx, policyReader, counterReader, nodeID)
		if err != nil || got != want {
			t.Fatalf("EvaluateInboundPolicy through readers = %#v, %v; want %#v", got, err, want)
		}
		afterPolicy, err := policyReader.CurrentTrafficPolicy(ctx)
		if err != nil {
			t.Fatal(err)
		}
		afterCounter, err := counterReader.Get(nodeScope)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(beforePolicy, afterPolicy) || beforeCounter != afterCounter {
			t.Fatalf("evaluation changed policy or counter: %#v -> %#v, %#v -> %#v", beforePolicy, afterPolicy, beforeCounter, afterCounter)
		}
	}
	assertDecision(Decision{Allowed: true})
	if got, err := evaluateInboundFromReaders(ctx, policyReader, counterReader, "missing-node"); got != (Decision{}) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing counter = %#v, %v; want zero decision with original cause", got, err)
	}
	policy = buildPolicy(true, 4)
	if err := policyReader.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	assertDecision(Decision{Reason: "parent_disabled"})
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: "client-on", InboundIDs: []string{"in-a"}, Enabled: false,
	}); err != nil {
		t.Fatal(err)
	}
	policy = buildPolicy(false, 5)
	if policy.InboundMemberships[0].ClientIDs == nil || len(policy.InboundMemberships[0].ClientIDs) != 0 || len(policy.ClientEligibilities) != 0 {
		t.Fatalf("disabled bindings should leave an empty inbound membership: %#v", policy)
	}
	if err := policyReader.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	assertDecision(Decision{Reason: "no_members"})
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = -1 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	if got, err := evaluateInboundFromReaders(ctx, policyReader, counterReader, nodeID); got != (Decision{}) || err == nil || !strings.Contains(err.Error(), "node cycle usage must not be negative") {
		t.Fatalf("failed F02 parent = %#v, %v; want zero decision with parent cause", got, err)
	}
	if err := nodeDB.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := evaluateInboundFromReaders(ctx, policyReader, counterReader, nodeID); got != (Decision{}) || err == nil || !strings.Contains(err.Error(), "database is closed") {
		t.Fatalf("failed policy read = %#v, %v; want zero decision with read cause", got, err)
	}
}

// evaluateInboundFromReaders models the future caller's error boundary without
// adding a production reader or treating a failed parent read as a rejection.
func evaluateInboundFromReaders(ctx context.Context, policyReader *statepolicy.Repository, counterReader *counters.CounterRepo, nodeID string) (Decision, error) {
	policy, err := policyReader.CurrentTrafficPolicy(ctx)
	if err != nil {
		return Decision{}, err
	}
	counter, err := counterReader.Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil {
		return Decision{}, err
	}
	parent, err := EvaluateNodePolicy(policy, counter.CycleUsage)
	if err != nil {
		return Decision{}, err
	}
	return EvaluateInboundPolicy(policy.InboundMemberships[0], parent), nil
}
