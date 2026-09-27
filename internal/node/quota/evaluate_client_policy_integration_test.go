package quota

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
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

func TestEvaluateClientPolicyFromCompiledAndPersistedSources(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-a"
	buildAt := time.Date(2030, 1, 1, 0, 0, 0, 122, time.UTC)
	expiresAt := buildAt.Add(time.Nanosecond)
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
		ID: nodeID, Alias: nodeID, Host: "127.0.0.1", SSHPort: 22, CredentialID: "credential-a",
	}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(controllerDB, tx)
	for _, item := range []struct{ id, uuid string }{
		{"client-allowed", "11111111-1111-4111-8111-111111111111"},
		{"client-rejected", "22222222-2222-4222-8222-222222222222"},
	} {
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{
			ID: item.id, Name: item.id, Email: item.id + "@example.test", VLESSUUID: item.uuid, HY2Auth: "auth-" + item.id,
			XrayUserStatIdentity: "core-" + item.id + "@example.test",
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
			NodeID: nodeID, ClientID: item.id, InboundIDs: []string{"in-a"}, Enabled: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	drafts := storedrafts.NewRepository(controllerDB, tx)
	if _, err := drafts.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatal(err)
	}
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 2, Document: controllerdrafts.Document{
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
	}}); err != nil {
		t.Fatal(err)
	}
	frozen, err := controllerdrafts.NewPreviewService(tx, drafts, clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if len(frozen.Compiled.InboundBindings) != 1 ||
		!reflect.DeepEqual(frozen.Compiled.InboundBindings[0].ClientIDs, []string{"client-allowed", "client-rejected"}) {
		t.Fatalf("compiled membership = %#v", frozen.Compiled.InboundBindings)
	}
	quotaRepo := storetraffic.NewRepository(controllerDB)
	if _, err := quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{
		NodeID: nodeID, QuotaBytes: 5, Mode: trafficpolicy.NodeUsageModeSumInOut,
	}); err != nil {
		t.Fatal(err)
	}
	for _, policy := range []controllertraffic.GlobalClientPolicy{
		{ClientID: "client-allowed", QuotaBytes: 100, Enabled: true, ExpiresAt: &expiresAt},
		{ClientID: "client-rejected", QuotaBytes: 100, Enabled: false},
	} {
		if _, err := quotaRepo.PutClientPolicy(ctx, policy); err != nil {
			t.Fatal(err)
		}
	}
	nodeQuota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, storetraffic.NewContributionRepository(controllerDB))
	policy, err := controllertraffic.BuildTrafficPolicy(ctx, nodeQuota, frozen.Compiled, eligibility, buildAt)
	if err != nil {
		t.Fatal(err)
	}
	if len(policy.InboundMemberships) != 1 || !reflect.DeepEqual(policy.InboundMemberships[0].ClientIDs, []string{"client-allowed", "client-rejected"}) ||
		!reflect.DeepEqual(policy.ClientEligibilities, []trafficpolicy.ClientEligibility{
			{ClientID: "client-allowed", Eligible: true, ExpiresAt: &expiresAt},
			{ClientID: "client-rejected", Reason: "disabled"},
		}) {
		t.Fatalf("matched policy did not preserve compiled members and latest B decisions: %#v", policy)
	}

	nodePath := filepath.Join(t.TempDir(), "node.db")
	nodeDB, err := statecore.OpenStateDB(nodePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	if err := statepolicy.NewRepository(nodeDB).ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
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
	policyReader := statepolicy.NewRepository(nodeDB)
	counterReader := counters.NewCounterRepo(nodeDB)
	beforePolicy, err := policyReader.CurrentTrafficPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	beforeCounter, err := counterReader.Get(nodeScope)
	if err != nil {
		t.Fatal(err)
	}
	if beforeCounter.CycleUsage != 4 || beforeCounter.UplinkTotal != 100 || beforeCounter.LastRawUplink != 120 {
		t.Fatalf("wrong node counter source: %#v", beforeCounter)
	}
	for _, tc := range []struct {
		name, clientID string
		now            time.Time
		want           Decision
	}{
		{"allowed before expiry", "client-allowed", buildAt, Decision{Allowed: true}},
		{"latest B rejection remains", "client-rejected", expiresAt.Add(time.Hour), Decision{Reason: "disabled"}},
		{"local expiry at equality", "client-allowed", expiresAt, Decision{Reason: "expired"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := evaluateClientFromReaders(ctx, policyReader, counterReader, nodeID, tc.clientID, tc.now)
			if err != nil || got != tc.want {
				t.Fatalf("EvaluateClientPolicy through readers = %#v, %v; want %#v", got, err, tc.want)
			}
		})
	}
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = 5 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	if got, err := evaluateClientFromReaders(ctx, policyReader, counterReader, nodeID, "client-rejected", expiresAt); err != nil || got != (Decision{Reason: "parent_disabled"}) {
		t.Fatalf("node parent must precede B and expiry: %#v, %v", got, err)
	}
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = 4 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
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
		t.Fatalf("evaluation changed persisted policy or counter: %#v -> %#v; %#v -> %#v", beforePolicy, afterPolicy, beforeCounter, afterCounter)
	}
	if got, err := EvaluateClientPolicy(beforePolicy.InboundMemberships[0], trafficpolicy.ClientEligibility{ClientID: "other", Eligible: true}, Decision{Allowed: true}, buildAt); got != (Decision{}) || err == nil {
		t.Fatalf("mismatched client = %#v, %v; want zero decision and error", got, err)
	}
	if got, err := evaluateClientFromReaders(ctx, policyReader, counterReader, "missing-node", "client-allowed", buildAt); got != (Decision{}) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("counter read failure = %#v, %v; want zero decision with original cause", got, err)
	}
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = -1 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	policyForFailure, err := policyReader.CurrentTrafficPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, parentCause := EvaluateNodePolicy(policyForFailure, -1)
	if got, err := evaluateClientFromReaders(ctx, policyReader, counterReader, nodeID, "client-allowed", buildAt); got != (Decision{}) || err == nil || err.Error() != parentCause.Error() {
		t.Fatalf("F02 failure = %#v, %v; want zero decision with original cause", got, err)
	}
	if err := nodeDB.Close(); err != nil {
		t.Fatal(err)
	}
	_, policyCause := policyReader.CurrentTrafficPolicy(ctx)
	if got, err := evaluateClientFromReaders(ctx, policyReader, counterReader, nodeID, "client-allowed", buildAt); got != (Decision{}) || err == nil || err.Error() != policyCause.Error() {
		t.Fatalf("policy read failure = %#v, %v; want zero decision with original cause", got, err)
	}
}

// evaluateClientFromReaders models the future F01 read and error boundary. It
// selects the received B decision by stable ClientID from the same full policy.
func evaluateClientFromReaders(ctx context.Context, policyReader *statepolicy.Repository, counterReader *counters.CounterRepo, nodeID, clientID string, now time.Time) (Decision, error) {
	policy, err := policyReader.CurrentTrafficPolicy(ctx)
	if err != nil {
		return Decision{}, err
	}
	counter, err := counterReader.Get(counters.TrafficScope{Type: "node", ID: nodeID})
	if err != nil {
		return Decision{}, err
	}
	nodeDecision, err := EvaluateNodePolicy(policy, counter.CycleUsage)
	if err != nil {
		return Decision{}, err
	}
	binding := policy.InboundMemberships[0]
	parent := EvaluateInboundPolicy(binding, nodeDecision)
	for _, received := range policy.ClientEligibilities {
		if received.ClientID == clientID {
			return EvaluateClientPolicy(binding, received, parent, now)
		}
	}
	return Decision{}, errors.New("client eligibility missing from complete policy")
}
