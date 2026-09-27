package deployment_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/deploy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildCollectionBundleFromPersistedRevisionThroughNodeWire(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-collection-bundle"
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // total_changes() below must read the same SQLite connection.
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	if _, err := storecredentials.NewRepository(db, tx).Create(ctx, controllercredentials.SSHCredential{
		ID: "credential-collection-bundle", Name: "collection-credential", Kind: controllercredentials.CredentialKindPassword,
		Username: "root", EncryptedSecret: []byte("opaque-test-ciphertext"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(db, tx).Create(ctx, controllernodes.Node{
		ID: nodeID, Alias: "collection-node", Host: "127.0.0.1", SSHPort: 22, CredentialID: "credential-collection-bundle",
	}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(db, tx)
	const clientID = "client-collection-bundle"
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{
		ID: clientID, Name: "display-name", Email: "display@example.test",
		VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "unused-hy2-auth",
		XrayUserStatIdentity: "original-stat@example.test",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"in-one", "in-two"}, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	if _, err := drafts.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatal(err)
	}
	document := controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{
			{ID: "in-one", Tag: "tag-one", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 12001,
				DefaultOutboundID: "out-one", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
				Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}},
			{ID: "in-two", Tag: "tag-two", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 12002,
				DefaultOutboundID: "out-one", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
				Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}},
		},
		Outbounds: []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{
			ID: "out-one", Tag: "tag-out", Protocol: ir.ProtocolFreedom,
		}}},
		Core:     controllerdrafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:19085"},
		RawPatch: controllerdrafts.RawPatch{Value: json.RawMessage("null")},
	}
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 2, Document: document}); err != nil {
		t.Fatal(err)
	}
	quotaRepo := storetraffic.NewRepository(db)
	missing, err := quotaRepo.GetNodeQuota(ctx, nodeID)
	if missing != (controllertraffic.NodeQuotaPolicy{}) || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing Node A policy = %#v, %v; want original NotFound/sql.ErrNoRows", missing, err)
	}

	frozen, err := controllerdrafts.NewPreviewService(tx, drafts, clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompileFrozen() error = %v", err)
	}
	revision, err := controllerdrafts.NewRevisionService(drafts).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatalf("CreateRevision() error = %v", err)
	}
	compiled := revision.Frozen.Compiled
	if revision.RevisionID == "" || revision.CreatedAt.IsZero() || compiled.NodeID != nodeID ||
		len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != clientID ||
		compiled.ClientIdentities[0].CoreEmail != "original-stat@example.test" ||
		len(compiled.InboundBindings) != 2 || len(compiled.OutboundIdentities) != 1 ||
		!reflect.DeepEqual(compiled.InboundBindings[0].ClientIDs, []string{clientID}) ||
		!reflect.DeepEqual(compiled.InboundBindings[1].ClientIDs, []string{clientID}) {
		t.Fatalf("persisted revision lost final identity maps: %#v", revision)
	}
	if got := []string{compiled.InboundBindings[0].InboundID, compiled.InboundBindings[1].InboundID,
		compiled.InboundBindings[0].Tag, compiled.InboundBindings[1].Tag,
		compiled.OutboundIdentities[0].OutboundID, compiled.OutboundIdentities[0].Tag}; !reflect.DeepEqual(got, []string{"in-one", "in-two", "tag-one", "tag-two", "out-one", "tag-out"}) {
		t.Fatalf("persisted final map order and tags = %q", got)
	}
	revisionBefore, err := json.Marshal(revision)
	if err != nil {
		t.Fatal(err)
	}

	// Change all three sources after the persisted revision was returned. The
	// assembly input remains that returned value, including its final JSON/maps.
	document.Inbounds[0].Tag = "new-draft-tag"
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 3, Document: document}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE clients SET xray_user_stat_identity = ? WHERE id = ?`, "new-stat@example.test", clientID); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"in-one"}, Enabled: false,
	}); err != nil {
		t.Fatal(err)
	}
	if current, err := clients.Get(ctx, clientID); err != nil || current.XrayUserStatIdentity != "new-stat@example.test" {
		t.Fatalf("source client was not changed: %#v, %v", current, err)
	}
	if current, err := drafts.GetOrCreate(ctx, nodeID); err != nil || current.Version != 3 || current.Document.Inbounds[0].Tag != "new-draft-tag" {
		t.Fatalf("source Draft was not changed: %#v, %v", current, err)
	}
	if current, err := clients.ListBindingsByNode(ctx, nodeID); err != nil || len(current) != 1 || current[0].Enabled || len(current[0].InboundIDs) != 1 {
		t.Fatalf("source Binding was not changed: %#v, %v", current, err)
	}

	for _, mode := range []trafficpolicy.NodeUsageMode{
		trafficpolicy.NodeUsageModeMaxInOut, trafficpolicy.NodeUsageModeSumInOut, trafficpolicy.NodeUsageModeOutboundOnly,
	} {
		t.Run(string(mode), func(t *testing.T) {
			if _, err := quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, Mode: mode}); err != nil {
				t.Fatal(err)
			}
			quota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
			if err != nil {
				t.Fatal(err)
			}
			beforeChanges := collectionBundleTotalChanges(t, db)
			built, err := deployment.BuildCollectionBundle(revision, quota)
			if err != nil || built == nil {
				t.Fatalf("BuildCollectionBundle() = %v, %v", built, err)
			}
			manifest := built.Manifest()
			if manifest.SchemaVersion != bundle.SchemaVersionV2 || manifest.RevisionID != revision.RevisionID ||
				manifest.NodeID != compiled.NodeID || manifest.CoreType != compiled.CoreType || manifest.CoreVersion != compiled.TargetVersion ||
				len(manifest.Components) != 2 || manifest.Components[0].Kind != bundle.KindCoreConfig || manifest.Components[1].Kind != bundle.KindTrafficPolicy {
				t.Fatalf("Bundle manifest = %#v, want same revision/Core and two ordered components", manifest)
			}
			collectionBundleEqualJSON(t, built.CoreConfig(), compiled.JSON)
			collectionBundlePolicyMatches(t, built.TrafficPolicy(), mode, revision)

			wire, err := json.Marshal(built)
			if err != nil {
				t.Fatal(err)
			}
			var decoded bundle.Bundle
			if err := json.Unmarshal(wire, &decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(decoded.Manifest(), manifest) {
				t.Fatalf("wire manifest = %#v, want %#v", decoded.Manifest(), manifest)
			}
			collectionBundleEqualJSON(t, decoded.CoreConfig(), compiled.JSON)
			collectionBundlePolicyMatches(t, decoded.TrafficPolicy(), mode, revision)
			root := t.TempDir()
			path := filepath.Join(root, "bundle.json")
			if err := os.WriteFile(path, wire, 0o600); err != nil {
				t.Fatal(err)
			}
			inspected, err := deploy.InspectBundle(path)
			if err != nil || !reflect.DeepEqual(inspected, manifest) {
				t.Fatalf("InspectBundle() = %#v, %v; want %#v", inspected, err, manifest)
			}
			report, err := deploy.ExtractBundle(path, filepath.Join(root, "staging"))
			if err != nil {
				t.Fatal(err)
			}
			coreJSON, err := os.ReadFile(report.CoreConfigPath)
			if err != nil {
				t.Fatal(err)
			}
			policyJSON, err := os.ReadFile(report.TrafficPolicyPath)
			if err != nil {
				t.Fatal(err)
			}
			collectionBundleEqualJSON(t, coreJSON, compiled.JSON)
			collectionBundlePolicyMatches(t, policyJSON, mode, revision)
			if got := collectionBundleTotalChanges(t, db); got != beforeChanges {
				t.Fatalf("Bundle assembly changed persisted state: total_changes %d -> %d", beforeChanges, got)
			}
			if got, err := quotaRepo.GetNodeQuota(ctx, nodeID); err != nil || got != quota {
				t.Fatalf("Node A policy changed: %#v, %v", got, err)
			}
		})
	}
	quota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	beforeFailures := collectionBundleTotalChanges(t, db)
	for _, tt := range []struct {
		name   string
		change func(*controllerdrafts.NodeRevision, *controllertraffic.NodeQuotaPolicy)
		cause  string
	}{
		{"wrong node", func(_ *controllerdrafts.NodeRevision, q *controllertraffic.NodeQuotaPolicy) {
			q.NodeID = "another-node"
		}, "another-node"},
		{"invalid mode", func(_ *controllerdrafts.NodeRevision, q *controllertraffic.NodeQuotaPolicy) { q.Mode = "unknown" }, "node_usage_mode"},
		{"invalid maps", func(r *controllerdrafts.NodeRevision, _ *controllertraffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.InboundBindings[1].Tag = r.Frozen.Compiled.InboundBindings[0].Tag
		}, "inbound_identities[1]"},
		{"invalid Core JSON", func(r *controllerdrafts.NodeRevision, _ *controllertraffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.JSON = json.RawMessage(`{"invalid":`)
		}, "core-config"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input, inputQuota := revision, quota
			input.Frozen.Compiled.InboundBindings = append([]compiler.InboundBinding(nil), compiled.InboundBindings...)
			tt.change(&input, &inputQuota)
			got, err := deployment.BuildCollectionBundle(input, inputQuota)
			if got != nil || err == nil || !strings.Contains(err.Error(), tt.cause) || errors.Unwrap(err) == nil {
				t.Fatalf("BuildCollectionBundle() = %v, %v; want nil and wrapped %q cause", got, err, tt.cause)
			}
			if current := collectionBundleTotalChanges(t, db); current != beforeFailures {
				t.Fatalf("failed assembly changed persisted state: total_changes %d -> %d", beforeFailures, current)
			}
		})
	}
	if after, err := json.Marshal(revision); err != nil || !bytes.Equal(after, revisionBefore) {
		t.Fatalf("returned persisted revision was changed: %v", err)
	}
}

func collectionBundlePolicyMatches(t *testing.T, raw []byte, mode trafficpolicy.NodeUsageMode, revision controllerdrafts.NodeRevision) {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || len(fields) != 4 {
		t.Fatalf("collection policy fields = %s, %v; want exactly four", raw, err)
	}
	var policy trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatalf("strict collection policy decode: %v", err)
	}
	compiled := revision.Frozen.Compiled
	if policy.NodeUsageMode != mode || len(policy.ClientIdentities) != len(compiled.ClientIdentities) ||
		len(policy.InboundIdentities) != len(compiled.InboundBindings) || len(policy.OutboundIdentities) != len(compiled.OutboundIdentities) {
		t.Fatalf("collection policy mode/maps = %#v", policy)
	}
	for i, got := range policy.ClientIdentities {
		want := compiled.ClientIdentities[i]
		if got.ClientID != want.ClientID || got.XrayUserStatIdentity != want.CoreEmail {
			t.Fatalf("client map[%d] = %#v; want %#v", i, got, want)
		}
	}
	for i, got := range policy.InboundIdentities {
		want := compiled.InboundBindings[i]
		if got.ObjectID != want.InboundID || got.XrayTag != want.Tag {
			t.Fatalf("inbound map[%d] = %#v; want %#v", i, got, want)
		}
	}
	for i, got := range policy.OutboundIdentities {
		want := compiled.OutboundIdentities[i]
		if got.ObjectID != want.OutboundID || got.XrayTag != want.Tag {
			t.Fatalf("outbound map[%d] = %#v; want %#v", i, got, want)
		}
	}
}

func collectionBundleEqualJSON(t *testing.T, got, want []byte) {
	t.Helper()
	var gotCompact, wantCompact bytes.Buffer
	if err := json.Compact(&gotCompact, got); err != nil {
		t.Fatal(err)
	}
	if err := json.Compact(&wantCompact, want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotCompact.Bytes(), wantCompact.Bytes()) {
		t.Fatalf("Core JSON = %s, want final compiled %s", got, want)
	}
}

func collectionBundleTotalChanges(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var changes int64
	if err := db.QueryRowContext(context.Background(), "SELECT total_changes()").Scan(&changes); err != nil {
		t.Fatal(err)
	}
	return changes
}

type countedEligibilityReader struct {
	inner controllertraffic.ClientEligibilityReader
	calls map[string]int
	nows  []time.Time
}

func (r *countedEligibilityReader) GetClientEligibility(ctx context.Context, clientID string, now time.Time) (controllertraffic.ClientEligibility, error) {
	r.calls[clientID]++
	r.nows = append(r.nows, now)
	return r.inner.GetClientEligibility(ctx, clientID, now)
}

func TestMatchedPolicyFromPersistedRevisionThroughBundleAndNodeSingleton(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-matched"
	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	controllerDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = controllerDB.Close() })
	if _, err := app.RunControllerMigrations(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(controllerDB)
	if _, err := storecredentials.NewRepository(controllerDB, tx).Create(ctx, controllercredentials.SSHCredential{
		ID: "credential-matched", Name: "matched-credential", Kind: controllercredentials.CredentialKindPassword,
		Username: "root", EncryptedSecret: []byte("opaque-test-ciphertext"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(controllerDB, tx).Create(ctx, controllernodes.Node{
		ID: nodeID, Alias: "matched-node", Host: "127.0.0.1", SSHPort: 22, CredentialID: "credential-matched",
	}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(controllerDB, tx)
	for _, item := range []struct{ id, uuid, email string }{
		{"client-a", "11111111-1111-4111-8111-111111111111", "core-a@example.test"},
		{"client-b", "22222222-2222-4222-8222-222222222222", "core-b@example.test"},
	} {
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{
			ID: item.id, Name: "display-" + item.id, Email: "display-" + item.id + "@example.test",
			VLESSUUID: item.uuid, HY2Auth: "auth-" + item.id, XrayUserStatIdentity: item.email,
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, binding := range []controllerclients.NodeClientBinding{
		{NodeID: nodeID, ClientID: "client-a", InboundIDs: []string{"in-one", "in-two"}, Enabled: true},
		{NodeID: nodeID, ClientID: "client-b", InboundIDs: []string{"in-one"}, Enabled: true},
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
		Inbounds: []controllerdrafts.InboundConfig{
			{ID: "in-one", Tag: "tag-one", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 12001,
				DefaultOutboundID: "out-one", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`),
				Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}},
			{ID: "in-two", Tag: "tag-two", Protocol: ir.ProtocolHysteria2, Listen: "127.0.0.1", Port: 12002,
				DefaultOutboundID: "out-one", ProtocolConfig: json.RawMessage(`{"version":2}`),
				Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 77}},
				Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "preview.example.test"}}},
		},
		Outbounds: []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "out-one", Tag: "tag-out", Protocol: ir.ProtocolFreedom}}},
		Core:      controllerdrafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:19085"},
		RawPatch:  controllerdrafts.RawPatch{Value: json.RawMessage("null")},
	}
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 2, Document: document}); err != nil {
		t.Fatal(err)
	}
	frozen, err := controllerdrafts.NewPreviewService(tx, drafts, clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	revision, err := controllerdrafts.NewRevisionService(drafts).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatal(err)
	}
	compiled := revision.Frozen.Compiled
	if revision.RevisionID == "" || len(compiled.ClientIdentities) != 2 || len(compiled.InboundBindings) != 2 ||
		compiled.ClientIdentities[0].ClientID != "client-a" || compiled.ClientIdentities[0].CoreEmail != "core-a@example.test" ||
		!reflect.DeepEqual(compiled.InboundBindings[0].ClientIDs, []string{"client-a", "client-b"}) ||
		!reflect.DeepEqual(compiled.InboundBindings[1].ClientIDs, []string{"client-a"}) {
		t.Fatalf("persisted frozen maps = %#v", compiled)
	}
	// The returned persisted revision stays the only compilation input.
	document.Inbounds[0].Tag = "later-draft-tag"
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 3, Document: document}); err != nil {
		t.Fatal(err)
	}

	quotaRepo := storetraffic.NewRepository(controllerDB)
	ledgerRepo := storetraffic.NewContributionRepository(controllerDB)
	expiry := time.Date(2030, 1, 2, 3, 4, 5, 123456789, time.UTC)
	now := expiry.Add(-time.Nanosecond)
	for _, item := range []struct {
		node     string
		up, down int64
	}{{nodeID, 20, 10}, {"other-node", 30, 15}} {
		if _, err := ledgerRepo.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{
			NodeID: item.node, Source: "persisted_node_counters",
			Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: "client-b", UplinkTotal: item.up, DownlinkTotal: item.down, UpdatedAt: now}},
		}); err != nil {
			t.Fatal(err)
		}
	}
	ledger, err := ledgerRepo.GetClientLedger(ctx, "client-b")
	if err != nil || ledger.Usage == nil || ledger.Usage.CycleUplink != 50 || ledger.Usage.CycleDownlink != 25 || len(ledger.Watermarks) != 2 {
		t.Fatalf("two-node B contribution = %#v, %v", ledger, err)
	}
	missingA, err := quotaRepo.GetNodeQuota(ctx, nodeID)
	if missingA != (controllertraffic.NodeQuotaPolicy{}) || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing A = %#v, %v", missingA, err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, ledgerRepo)
	missingBQuota := controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeSumInOut}
	if got, err := controllertraffic.BuildTrafficPolicy(ctx, missingBQuota, compiled, eligibility, now); !reflect.DeepEqual(got, trafficpolicy.TrafficPolicyDocument{}) || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing B policy = %#v, %v", got, err)
	}
	if got, err := deployment.BuildMatchedPolicyBundle(ctx, revision, missingBQuota, eligibility, now); got != nil || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing B bundle = %v, %v", got, err)
	}
	for _, policy := range []controllertraffic.GlobalClientPolicy{
		{ClientID: "client-a", QuotaBytes: 100, Enabled: true, ExpiresAt: &expiry},
		{ClientID: "client-b", QuotaBytes: 75, Enabled: true},
	} {
		if _, err := quotaRepo.PutClientPolicy(ctx, policy); err != nil {
			t.Fatal(err)
		}
	}
	reader := &countedEligibilityReader{inner: eligibility, calls: map[string]int{}}

	nodePath := filepath.Join(t.TempDir(), "state.db")
	nodeDB, err := statecore.OpenStateDB(nodePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	nodeRepo := statepolicy.NewRepository(nodeDB)
	defer func() { _ = nodeDB.Close() }()
	if _, err := nodeDB.Exec(`INSERT INTO traffic_counters (scope_type, scope_id, uplink_total, downlink_total, cycle_usage, last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at)
VALUES ('node', 'node-matched', 11, 13, 24, 101, 202, 'boot-a', '2026-09-27T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	var counterBefore int64
	if err := nodeDB.QueryRow(`SELECT cycle_usage FROM traffic_counters WHERE scope_type='node' AND scope_id=?`, nodeID).Scan(&counterBefore); err != nil {
		t.Fatal(err)
	}

	for i, mode := range []trafficpolicy.NodeUsageMode{trafficpolicy.NodeUsageModeMaxInOut, trafficpolicy.NodeUsageModeSumInOut, trafficpolicy.NodeUsageModeOutboundOnly} {
		t.Run(string(mode), func(t *testing.T) {
			bytes := int64(900)
			if i == 0 {
				bytes = 0
			}
			if _, err := quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: bytes, Mode: mode}); err != nil {
				t.Fatal(err)
			}
			quota, err := quotaRepo.GetNodeQuota(ctx, compiled.NodeID)
			if err != nil {
				t.Fatal(err)
			}
			reader.calls = map[string]int{}
			reader.nows = nil
			policy, err := controllertraffic.BuildTrafficPolicy(ctx, quota, compiled, reader, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := policy.ValidateFull(); err != nil {
				t.Fatal(err)
			}
			if *policy.NodeQuotaBytes != bytes || policy.NodeUsageMode != mode || len(policy.ClientEligibilities) != 2 ||
				!policy.ClientEligibilities[0].Eligible || policy.ClientEligibilities[0].ExpiresAt == nil || !policy.ClientEligibilities[0].ExpiresAt.Equal(expiry) ||
				policy.ClientEligibilities[1].Eligible || policy.ClientEligibilities[1].Reason != "quota_exhausted" ||
				policy.InboundIdentities[0].XrayTag != "tag-one" || policy.InboundIdentities[1].XrayTag != "tag-two" ||
				policy.OutboundIdentities[0].XrayTag != "tag-out" || policy.ClientIdentities[0].XrayUserStatIdentity != "core-a@example.test" ||
				policy.InboundMemberships[0].Protocol != "vless" || policy.InboundMemberships[1].Protocol != "hysteria" ||
				!reflect.DeepEqual(policy.InboundMemberships[0].ClientIDs, []string{"client-a", "client-b"}) ||
				!reflect.DeepEqual(policy.InboundMemberships[1].ClientIDs, []string{"client-a"}) {
				t.Fatalf("matched policy = %#v", policy)
			}
			if reader.calls["client-a"] != 1 || reader.calls["client-b"] != 1 || len(reader.nows) != 2 || !reader.nows[0].Equal(now) || !reader.nows[1].Equal(now) {
				t.Fatalf("eligibility calls = %#v, now = %#v", reader.calls, reader.nows)
			}
			reader.calls = map[string]int{}
			before := collectionBundleTotalChanges(t, controllerDB)
			built, err := deployment.BuildMatchedPolicyBundle(ctx, revision, quota, reader, now)
			if err != nil || built == nil {
				t.Fatalf("BuildMatchedPolicyBundle = %v, %v", built, err)
			}
			if reader.calls["client-a"] != 1 || reader.calls["client-b"] != 1 || collectionBundleTotalChanges(t, controllerDB) != before {
				t.Fatalf("Bundle assembly calls/writes = %#v", reader.calls)
			}
			manifest := built.Manifest()
			if manifest.SchemaVersion != bundle.SchemaVersionV2 || manifest.NodeID != nodeID || manifest.RevisionID != revision.RevisionID ||
				manifest.CoreType != compiled.CoreType || manifest.CoreVersion != compiled.TargetVersion {
				t.Fatalf("manifest = %#v", manifest)
			}
			collectionBundleEqualJSON(t, built.CoreConfig(), compiled.JSON)
			wire, err := json.Marshal(built)
			if err != nil {
				t.Fatal(err)
			}
			var decoded bundle.Bundle
			if err := json.Unmarshal(wire, &decoded); err != nil {
				t.Fatal(err)
			}
			var policyFields map[string]json.RawMessage
			if err := json.Unmarshal(decoded.TrafficPolicy(), &policyFields); err != nil || len(policyFields) != 7 {
				t.Fatalf("policy wire = %s, %v", decoded.TrafficPolicy(), err)
			}
			root := t.TempDir()
			path := filepath.Join(root, "bundle.json")
			if err := os.WriteFile(path, wire, 0o600); err != nil {
				t.Fatal(err)
			}
			if inspected, err := deploy.InspectBundle(path); err != nil || !reflect.DeepEqual(inspected, manifest) {
				t.Fatalf("inspect = %#v, %v", inspected, err)
			}
			report, err := deploy.ExtractBundle(path, filepath.Join(root, "staging"))
			if err != nil {
				t.Fatal(err)
			}
			coreJSON, err := os.ReadFile(report.CoreConfigPath)
			if err != nil {
				t.Fatal(err)
			}
			collectionBundleEqualJSON(t, coreJSON, compiled.JSON)
			policyJSON, err := os.ReadFile(report.TrafficPolicyPath)
			if err != nil {
				t.Fatal(err)
			}
			result, err := deploy.ApplyPolicyDocument(ctx, policyJSON, nodeRepo)
			if err != nil || !result.Applied {
				t.Fatalf("policy save = %#v, %v", result, err)
			}
			got, err := nodeRepo.CurrentTrafficPolicy(ctx)
			if err != nil || !reflect.DeepEqual(got, policy) {
				t.Fatalf("full singleton = %#v, %v, want %#v", got, err, policy)
			}
		})
	}
	quota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	// At the exact expiry instant the real B reader rejects client-a, while
	// the frozen Core identities and both inbound memberships stay intact.
	expiredBundle, err := deployment.BuildMatchedPolicyBundle(ctx, revision, quota, eligibility, expiry)
	if err != nil {
		t.Fatal(err)
	}
	collectionBundleEqualJSON(t, expiredBundle.CoreConfig(), compiled.JSON)
	var expiredPolicy trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(expiredBundle.TrafficPolicy(), &expiredPolicy); err != nil {
		t.Fatal(err)
	}
	if expiredBundle.Manifest().RevisionID != revision.RevisionID ||
		len(expiredPolicy.ClientEligibilities) != 2 || expiredPolicy.ClientEligibilities[0].ClientID != "client-a" ||
		expiredPolicy.ClientEligibilities[0].Eligible || expiredPolicy.ClientEligibilities[0].Reason != "expired" ||
		expiredPolicy.ClientEligibilities[0].ExpiresAt == nil || !expiredPolicy.ClientEligibilities[0].ExpiresAt.Equal(expiry) ||
		!reflect.DeepEqual(expiredPolicy.InboundMemberships[0].ClientIDs, []string{"client-a", "client-b"}) ||
		!reflect.DeepEqual(expiredPolicy.InboundMemberships[1].ClientIDs, []string{"client-a"}) {
		t.Fatalf("exact-expiry matched policy = %#v", expiredPolicy)
	}
	if result, err := deploy.ApplyPolicyDocument(ctx, expiredBundle.TrafficPolicy(), nodeRepo); err != nil || !result.Applied {
		t.Fatalf("exact-expiry policy save = %#v, %v", result, err)
	}
	if stored, err := nodeRepo.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(stored, expiredPolicy) {
		t.Fatalf("exact-expiry singleton = %#v, %v; want %#v", stored, err, expiredPolicy)
	}
	for _, tc := range []struct {
		name   string
		change func(*controllerdrafts.NodeRevision, *controllertraffic.NodeQuotaPolicy)
		cause  string
	}{
		{"wrong node", func(_ *controllerdrafts.NodeRevision, q *controllertraffic.NodeQuotaPolicy) { q.NodeID = "other-node" }, "other-node"},
		{"negative A", func(_ *controllerdrafts.NodeRevision, q *controllertraffic.NodeQuotaPolicy) { q.QuotaBytes = -1 }, "negative"},
		{"invalid mode", func(_ *controllerdrafts.NodeRevision, q *controllertraffic.NodeQuotaPolicy) { q.Mode = "invalid" }, "invalid"},
		{"unknown member", func(r *controllerdrafts.NodeRevision, _ *controllertraffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.InboundBindings[0].ClientIDs = []string{"missing"}
		}, "missing"},
		{"duplicate member", func(r *controllerdrafts.NodeRevision, _ *controllertraffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.InboundBindings[0].ClientIDs = []string{"client-a", "client-a"}
		}, "duplicate"},
		{"invalid protocol", func(r *controllerdrafts.NodeRevision, _ *controllertraffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.InboundBindings[0].Protocol = "unknown"
		}, "protocol"},
		{"invalid Core JSON", func(r *controllerdrafts.NodeRevision, _ *controllertraffic.NodeQuotaPolicy) {
			r.Frozen.Compiled.JSON = []byte(`{"broken":`)
		}, "core-config"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, inputQuota := revision, quota
			input.Frozen.Compiled.InboundBindings = append([]compiler.InboundBinding(nil), compiled.InboundBindings...)
			tc.change(&input, &inputQuota)
			if tc.name != "invalid Core JSON" {
				policy, err := controllertraffic.BuildTrafficPolicy(ctx, inputQuota, input.Frozen.Compiled, eligibility, now)
				if !reflect.DeepEqual(policy, trafficpolicy.TrafficPolicyDocument{}) || err == nil || !strings.Contains(err.Error(), tc.cause) {
					t.Fatalf("failed matched policy = %#v, %v", policy, err)
				}
			}
			got, err := deployment.BuildMatchedPolicyBundle(ctx, input, inputQuota, eligibility, now)
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.cause) || errors.Unwrap(err) == nil {
				t.Fatalf("failed matched Bundle = %v, %v", got, err)
			}
		})
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if got, err := controllertraffic.BuildTrafficPolicy(canceled, quota, compiled, eligibility, now); !reflect.DeepEqual(got, trafficpolicy.TrafficPolicyDocument{}) || !errors.Is(err, context.Canceled) {
		t.Fatalf("real reader failure = %#v, %v", got, err)
	}
	if err := nodeDB.Close(); err != nil {
		t.Fatal(err)
	}
	nodeDB, err = statecore.OpenStateDB(nodePath)
	if err != nil {
		t.Fatal(err)
	}
	nodeRepo = statepolicy.NewRepository(nodeDB)
	full, err := nodeRepo.CurrentTrafficPolicy(ctx)
	if err != nil || full.NodeUsageMode != trafficpolicy.NodeUsageModeOutboundOnly || !reflect.DeepEqual(full, expiredPolicy) {
		t.Fatalf("reopened full policy = %#v, %v", full, err)
	}
	fullRaw, err := json.Marshal(full)
	if err != nil {
		t.Fatal(err)
	}
	partial := []byte(strings.Replace(string(fullRaw), `,"node_quota_bytes":900`, "", 1))
	if result, err := deploy.ApplyPolicyDocument(ctx, partial, nodeRepo); result.Applied || err == nil {
		t.Fatalf("partial seven-field apply = %#v, %v", result, err)
	}
	if got, err := nodeRepo.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, full) {
		t.Fatalf("partial apply changed full policy = %#v, %v", got, err)
	}
	if _, err := nodeDB.Exec(`CREATE TRIGGER reject_current_policy_update BEFORE UPDATE ON current_traffic_policy BEGIN SELECT RAISE(ABORT, 'policy store failure'); END`); err != nil {
		t.Fatal(err)
	}
	if result, err := deploy.ApplyPolicyDocument(ctx, fullRaw, nodeRepo); result.Applied || err == nil || !strings.Contains(err.Error(), "policy store failure") {
		t.Fatalf("SQLite write failure = %#v, %v", result, err)
	} else {
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Err == nil {
			t.Fatalf("SQLite cause was not preserved: %v", err)
		}
	}
	if got, err := nodeRepo.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, full) {
		t.Fatalf("write failure changed full policy = %#v, %v", got, err)
	}
	if _, err := nodeDB.Exec(`DROP TRIGGER reject_current_policy_update`); err != nil {
		t.Fatal(err)
	}
	var counterAfter int64
	if err := nodeDB.QueryRow(`SELECT cycle_usage FROM traffic_counters WHERE scope_type='node' AND scope_id=?`, nodeID).Scan(&counterAfter); err != nil || counterAfter != counterBefore {
		t.Fatalf("counter changed: %d -> %d, %v", counterBefore, counterAfter, err)
	}
	// The existing four-field Bundle remains usable through explicit apply and
	// collection reads, while the complete restrictions read rejects it.
	quota, err = quotaRepo.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	oldBundle, err := deployment.BuildCollectionBundle(revision, quota)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := deploy.ApplyPolicyDocument(ctx, oldBundle.TrafficPolicy(), nodeRepo); err != nil || !result.Applied {
		t.Fatalf("old apply = %#v, %v", result, err)
	}
	if _, err := nodeRepo.CurrentTrafficCollectionPolicy(ctx); err != nil {
		t.Fatalf("old collection read: %v", err)
	}
	if mode, err := nodeRepo.CurrentNodeUsageMode(ctx); err != nil || mode != quota.Mode {
		t.Fatalf("old mode read = %q, %v", mode, err)
	}
	if got, err := nodeRepo.CurrentTrafficPolicy(ctx); err == nil || !reflect.DeepEqual(got, trafficpolicy.TrafficPolicyDocument{}) {
		t.Fatalf("old row as full = %#v, %v", got, err)
	}
}
