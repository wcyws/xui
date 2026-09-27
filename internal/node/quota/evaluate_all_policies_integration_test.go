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

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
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

func TestEvaluateAllPoliciesProductionSources(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-a"
	buildAt := time.Date(2030, 1, 1, 0, 0, 0, 123, time.UTC)
	expiresAt := buildAt.Add(time.Hour)
	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second,
	})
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
	for _, client := range []struct{ id, uuid, coreEmail string }{
		{"client-allowed", "11111111-1111-4111-8111-111111111111", "final-allowed@example.test"},
		{"client-rejected", "22222222-2222-4222-8222-222222222222", "final-rejected@example.test"},
	} {
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{
			ID: client.id, Name: client.id, Email: client.id + "@example.test", VLESSUUID: client.uuid,
			HY2Auth: "auth-" + client.id, XrayUserStatIdentity: client.coreEmail,
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, binding := range []controllerclients.NodeClientBinding{
		{NodeID: nodeID, ClientID: "client-allowed", InboundIDs: []string{"in-a"}, Enabled: true},
		{NodeID: nodeID, ClientID: "client-rejected", InboundIDs: []string{"in-a", "in-b"}, Enabled: true},
	} {
		if _, err := clients.UpsertBinding(ctx, binding); err != nil {
			t.Fatal(err)
		}
	}
	drafts := storedrafts.NewRepository(controllerDB, tx)
	if _, err := drafts.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatal(err)
	}
	inbound := func(id, tag string, port int) controllerdrafts.InboundConfig {
		return controllerdrafts.InboundConfig{
			ID: id, Tag: tag, Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: port,
			DefaultOutboundID: "out-a", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
			Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:  security.SecurityConfig{Kind: security.KindNone},
		}
	}
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 2, Document: controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{
			inbound("in-a", "final-tag-a", 12001), inbound("in-b", "final-tag-b", 12002),
		},
		Outbounds: []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{
			ID: "out-a", Tag: "final-out-tag", Protocol: ir.ProtocolFreedom,
		}}},
		Core:     controllerdrafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:19085"},
		RawPatch: controllerdrafts.RawPatch{Value: json.RawMessage("null")},
	}}); err != nil {
		t.Fatal(err)
	}
	preview := controllerdrafts.NewPreviewService(tx, drafts, clients)
	quotaRepo := storetraffic.NewRepository(controllerDB)
	if _, err := quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{
		NodeID: nodeID, QuotaBytes: 5, Mode: trafficpolicy.NodeUsageModeSumInOut,
	}); err != nil {
		t.Fatal(err)
	}
	for _, policy := range []controllertraffic.GlobalClientPolicy{
		{ClientID: "client-allowed", QuotaBytes: 100, Enabled: true, ExpiresAt: &expiresAt},
		{ClientID: "client-rejected", QuotaBytes: 5, Enabled: true},
	} {
		if _, err := quotaRepo.PutClientPolicy(ctx, policy); err != nil {
			t.Fatal(err)
		}
	}
	ledger := storetraffic.NewContributionRepository(controllerDB)
	if _, err := ledger.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{
		NodeID: nodeID, Source: "persisted_node_counters",
		Clients: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "client-rejected", UplinkTotal: 3, DownlinkTotal: 2, UpdatedAt: buildAt,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, ledger)
	buildPolicy := func() trafficpolicy.TrafficPolicyDocument {
		t.Helper()
		frozen, err := preview.CompileFrozen(ctx, nodeID)
		if err != nil {
			t.Fatal(err)
		}
		nodeQuota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
		if err != nil {
			t.Fatal(err)
		}
		policy, err := controllertraffic.BuildTrafficPolicy(ctx, nodeQuota, frozen.Compiled, eligibility, buildAt)
		if err != nil {
			t.Fatal(err)
		}
		return policy
	}
	policy := buildPolicy()
	if !reflect.DeepEqual(policy.InboundMemberships, []trafficpolicy.InboundMembership{
		{InboundID: "in-a", Protocol: "vless", ClientIDs: []string{"client-allowed", "client-rejected"}},
		{InboundID: "in-b", Protocol: "vless", ClientIDs: []string{"client-rejected"}},
	}) || !reflect.DeepEqual(policy.ClientEligibilities, []trafficpolicy.ClientEligibility{
		{ClientID: "client-allowed", Eligible: true, ExpiresAt: &expiresAt},
		{ClientID: "client-rejected", Reason: "quota_exhausted"},
	}) {
		t.Fatalf("production membership/ledger eligibility = %#v / %#v", policy.InboundMemberships, policy.ClientEligibilities)
	}

	nodePath := filepath.Join(t.TempDir(), "node.db")
	nodeDB, err := statecore.OpenStateDB(nodePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	if err := statecore.NewMetaRepository(nodeDB).SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	if err := statepolicy.NewRepository(nodeDB).ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	nodeScope := counters.TrafficScope{Type: "node", ID: nodeID}
	writer := counters.NewCounterRepo(nodeDB)
	if _, err := writer.AddDelta(nodeScope, counters.TrafficDelta{Uplink: 100, Downlink: 80}, 4, 120, 90, "boot-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.AddDelta(counters.TrafficScope{Type: "client", ID: nodeID}, counters.TrafficDelta{Uplink: 200}, 99, 200, 0, "boot-a"); err != nil {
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
	nodeDB.SetMaxOpenConns(1) // total_changes() below observes the same SQLite connection as the readers.
	metaNodeID, err := statecore.NewMetaRepository(nodeDB).GetMeta(statecore.NodeIDMetaKey)
	if err != nil || metaNodeID != nodeID {
		t.Fatalf("reopened node identity = %q, %v", metaNodeID, err)
	}
	policyReader := statepolicy.NewRepository(nodeDB)
	counterReader := counters.NewCounterRepo(nodeDB)
	beforeCounter, err := counterReader.Get(nodeScope)
	if err != nil || beforeCounter.CycleUsage != 4 || beforeCounter.UplinkTotal != 100 || beforeCounter.LastRawUplink != 120 {
		t.Fatalf("node cycle must differ from lifetime/raw: %#v, %v", beforeCounter, err)
	}
	assertPlan := func(now time.Time, want EnforcementPlan) {
		t.Helper()
		beforePolicy, err := policyReader.CurrentTrafficPolicy(ctx)
		if err != nil {
			t.Fatal(err)
		}
		beforeCounter, err := counterReader.Get(nodeScope)
		if err != nil {
			t.Fatal(err)
		}
		var beforeChanges int64
		if err := nodeDB.QueryRow(`SELECT total_changes()`).Scan(&beforeChanges); err != nil {
			t.Fatal(err)
		}
		got, err := EvaluateAllPolicies(ctx, metaNodeID, policyReader, counterReader, now)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("EvaluateAllPolicies() = %#v, %v; want %#v", got, err, want)
		}
		var afterChanges int64
		if err := nodeDB.QueryRow(`SELECT total_changes()`).Scan(&afterChanges); err != nil {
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
		if beforeChanges != afterChanges || !reflect.DeepEqual(beforePolicy, afterPolicy) || beforeCounter != afterCounter {
			t.Fatalf("evaluation changed persisted state: changes %d -> %d", beforeChanges, afterChanges)
		}
	}
	allow := Decision{Allowed: true}
	allowedPlan := EnforcementPlan{NodeID: nodeID, Node: allow, Inbounds: []InboundPlan{
		{InboundID: "in-a", XrayTag: "final-tag-a", Protocol: "vless", Decision: allow, Members: []MemberPlan{
			{ClientID: "client-allowed", XrayUserStatIdentity: "final-allowed@example.test", Decision: allow},
			{ClientID: "client-rejected", XrayUserStatIdentity: "final-rejected@example.test", Decision: Decision{Reason: "quota_exhausted"}},
		}},
		{InboundID: "in-b", XrayTag: "final-tag-b", Protocol: "vless", Decision: allow, Members: []MemberPlan{
			{ClientID: "client-rejected", XrayUserStatIdentity: "final-rejected@example.test", Decision: Decision{Reason: "quota_exhausted"}},
		}},
	}}
	assertPlan(buildAt, allowedPlan)
	expiredPlan := EnforcementPlan{NodeID: nodeID, Node: allow, Inbounds: []InboundPlan{
		{InboundID: "in-a", XrayTag: "final-tag-a", Protocol: "vless", Decision: allow, Members: []MemberPlan{
			{ClientID: "client-allowed", XrayUserStatIdentity: "final-allowed@example.test", Decision: Decision{Reason: "expired"}},
			{ClientID: "client-rejected", XrayUserStatIdentity: "final-rejected@example.test", Decision: Decision{Reason: "quota_exhausted"}},
		}},
		allowedPlan.Inbounds[1],
	}}
	assertPlan(expiresAt, expiredPlan)
	assertPlan(expiresAt.Add(time.Hour), expiredPlan)
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = 5 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	parentDenied := Decision{Reason: "parent_disabled"}
	assertPlan(expiresAt, EnforcementPlan{NodeID: nodeID, Node: Decision{Reason: "node_quota"}, Inbounds: []InboundPlan{
		{InboundID: "in-a", XrayTag: "final-tag-a", Protocol: "vless", Decision: parentDenied, Members: []MemberPlan{
			{ClientID: "client-allowed", XrayUserStatIdentity: "final-allowed@example.test", Decision: parentDenied},
			{ClientID: "client-rejected", XrayUserStatIdentity: "final-rejected@example.test", Decision: parentDenied},
		}},
		{InboundID: "in-b", XrayTag: "final-tag-b", Protocol: "vless", Decision: parentDenied, Members: []MemberPlan{
			{ClientID: "client-rejected", XrayUserStatIdentity: "final-rejected@example.test", Decision: parentDenied},
		}},
	}})
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = 4 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: "client-rejected", InboundIDs: []string{"in-a"}, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := policyReader.ReplaceCurrentTrafficPolicy(ctx, buildPolicy()); err != nil {
		t.Fatal(err)
	}
	assertPlan(buildAt, EnforcementPlan{NodeID: nodeID, Node: allow, Inbounds: []InboundPlan{
		allowedPlan.Inbounds[0],
		{InboundID: "in-b", XrayTag: "final-tag-b", Protocol: "vless", Decision: Decision{Reason: "no_members"}, Members: []MemberPlan{}},
	}})

	// All failures below use the production readers and return no partial plan.
	assertZeroError := func(id string, want func(error) bool) {
		t.Helper()
		got, err := EvaluateAllPolicies(ctx, id, policyReader, counterReader, buildAt)
		if !reflect.DeepEqual(got, EnforcementPlan{}) || err == nil || !want(err) {
			t.Fatalf("EvaluateAllPolicies(%q) = %#v, %v; want zero plan with original cause", id, got, err)
		}
	}
	assertZeroError("missing-node", func(err error) bool { return errors.Is(err, sql.ErrNoRows) })
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = -1 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	assertZeroError(nodeID, func(err error) bool { return strings.Contains(err.Error(), "node cycle usage must not be negative") })
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET cycle_usage = 4 WHERE scope_type = 'node' AND scope_id = ?`, nodeID); err != nil {
		t.Fatal(err)
	}
	oldPolicy := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut}
	if err := policyReader.ReplaceCurrentTrafficPolicy(ctx, oldPolicy); err != nil {
		t.Fatal(err)
	}
	if _, err := policyReader.CurrentTrafficCollectionPolicy(ctx); err != nil {
		t.Fatalf("old four-field collection read: %v", err)
	}
	assertZeroError(nodeID, func(err error) bool {
		var domainErr *derrors.DomainError
		return errors.As(err, &domainErr) && domainErr.Code == statepolicy.CodeCurrentTrafficPolicyInvalid &&
			domainErr.Err != nil && strings.Contains(domainErr.Err.Error(), "required together")
	})
	if _, err := nodeDB.Exec(`DELETE FROM current_traffic_policy WHERE singleton_id = 1`); err != nil {
		t.Fatal(err)
	}
	assertZeroError(nodeID, func(err error) bool { return errors.Is(err, sql.ErrNoRows) })
	if err := nodeDB.Close(); err != nil {
		t.Fatal(err)
	}
	assertZeroError(nodeID, func(err error) bool {
		var domainErr *derrors.DomainError
		return errors.As(err, &domainErr) && domainErr.Code == statepolicy.CodeCurrentTrafficPolicyReadFailed &&
			domainErr.Err != nil && strings.Contains(domainErr.Err.Error(), "database is closed")
	})
}
