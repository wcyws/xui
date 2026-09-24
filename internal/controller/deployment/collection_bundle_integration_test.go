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
