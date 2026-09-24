package traffic_test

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
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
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
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildCollectionPolicyFromOnePersistedFrozenCompilation(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-collection"
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	if _, err := storecredentials.NewRepository(db, tx).Create(ctx, controllercredentials.SSHCredential{
		ID: "credential-collection", Name: "collection-credential", Kind: controllercredentials.CredentialKindPassword,
		Username: "root", EncryptedSecret: []byte("opaque-test-ciphertext"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(db, tx).Create(ctx, controllernodes.Node{
		ID: nodeID, Alias: "collection-node", Host: "127.0.0.1", SSHPort: 22, CredentialID: "credential-collection",
	}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(db, tx)
	client := controllerclients.GlobalClient{
		ID: "client-stable", Name: "display-name", Email: "display@example.test",
		VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "unused-hy2-auth", XrayUserStatIdentity: "core-stat@example.test",
	}
	if _, err := clients.Create(ctx, client); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: client.ID, InboundIDs: []string{"in-one", "in-two"}, Enabled: true,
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
	quotaRepository := storetraffic.NewRepository(db)
	missing, err := quotaRepository.GetNodeQuota(ctx, nodeID)
	if missing != (controllertraffic.NodeQuotaPolicy{}) || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing A policy = %#v, %v; want NotFound/sql.ErrNoRows", missing, err)
	}

	frozen, err := controllerdrafts.NewPreviewService(tx, drafts, clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompileFrozen() error = %v", err)
	}
	compiled := frozen.Compiled
	if compiled.NodeID != nodeID || len(compiled.ClientIdentities) != 1 ||
		compiled.ClientIdentities[0].ClientID != client.ID || compiled.ClientIdentities[0].CoreEmail != client.XrayUserStatIdentity ||
		len(compiled.InboundBindings) != 2 || len(compiled.OutboundIdentities) != 1 {
		t.Fatalf("unexpected same-call final maps: clients=%#v inbounds=%#v outbounds=%#v", compiled.ClientIdentities, compiled.InboundBindings, compiled.OutboundIdentities)
	}
	if client.XrayUserStatIdentity == client.Email || client.XrayUserStatIdentity == client.Name {
		t.Fatal("fixture Core identity must differ from display identity")
	}
	for i, binding := range compiled.InboundBindings {
		if !reflect.DeepEqual(binding.ClientIDs, []string{client.ID}) || binding.InboundID != []string{"in-one", "in-two"}[i] || binding.Tag != []string{"tag-one", "tag-two"}[i] {
			t.Fatalf("compiled inbound[%d] did not retain shared client and original tag: %#v", i, binding)
		}
	}
	if got := compiled.OutboundIdentities[0]; got.OutboundID != "out-one" || got.Tag != "tag-out" {
		t.Fatalf("compiled outbound = %#v, want distinct ID/tag", got)
	}
	beforeClients := append([]compiler.ClientIdentity(nil), compiled.ClientIdentities...)
	beforeInbounds := append([]compiler.InboundBinding(nil), compiled.InboundBindings...)
	beforeOutbounds := append([]compiler.OutboundIdentity(nil), compiled.OutboundIdentities...)

	for _, mode := range []trafficpolicy.NodeUsageMode{
		trafficpolicy.NodeUsageModeMaxInOut, trafficpolicy.NodeUsageModeSumInOut, trafficpolicy.NodeUsageModeOutboundOnly,
	} {
		t.Run(string(mode), func(t *testing.T) {
			if _, err := quotaRepository.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 0, Mode: mode}); err != nil {
				t.Fatal(err)
			}
			quota, err := quotaRepository.GetNodeQuota(ctx, nodeID)
			if err != nil {
				t.Fatal(err)
			}
			beforeChanges := collectionTotalChanges(t, db)
			policy, err := controllertraffic.BuildCollectionPolicy(quota, compiled)
			if err != nil {
				t.Fatal(err)
			}
			if policy.NodeUsageMode != mode || len(policy.ClientIdentities) != len(compiled.ClientIdentities) ||
				len(policy.InboundIdentities) != len(compiled.InboundBindings) || len(policy.OutboundIdentities) != len(compiled.OutboundIdentities) {
				t.Fatalf("policy field counts/mode = %#v", policy)
			}
			for i, identity := range compiled.ClientIdentities {
				if got := policy.ClientIdentities[i]; got.ClientID != identity.ClientID || got.XrayUserStatIdentity != identity.CoreEmail {
					t.Fatalf("client identity[%d] = %#v, want %#v", i, got, identity)
				}
			}
			for i, binding := range compiled.InboundBindings {
				if got := policy.InboundIdentities[i]; got.ObjectID != binding.InboundID || got.XrayTag != binding.Tag {
					t.Fatalf("inbound identity[%d] = %#v, want %#v", i, got, binding)
				}
			}
			for i, identity := range compiled.OutboundIdentities {
				if got := policy.OutboundIdentities[i]; got.ObjectID != identity.OutboundID || got.XrayTag != identity.Tag {
					t.Fatalf("outbound identity[%d] = %#v, want %#v", i, got, identity)
				}
			}
			encoded, err := json.Marshal(policy)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil || len(fields) != 4 {
				t.Fatalf("wire fields = %s, %v; want exactly four", encoded, err)
			}
			var decoded trafficpolicy.TrafficPolicyDocument
			if err := json.Unmarshal(encoded, &decoded); err != nil || !reflect.DeepEqual(decoded, policy) {
				t.Fatalf("strict round trip = %#v, %v; want %#v", decoded, err, policy)
			}
			if got := collectionTotalChanges(t, db); got != beforeChanges {
				t.Fatalf("projection changed persisted business state: total_changes %d -> %d", beforeChanges, got)
			}
			if got, err := quotaRepository.GetNodeQuota(ctx, nodeID); err != nil || got != quota {
				t.Fatalf("persisted A policy changed: %#v, %v", got, err)
			}
		})
	}
	quota, err := quotaRepository.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	beforeChanges := collectionTotalChanges(t, db)
	badMap := compiled
	badMap.InboundBindings = append([]compiler.InboundBinding(nil), compiled.InboundBindings...)
	badMap.InboundBindings[1].Tag = badMap.InboundBindings[0].Tag
	for _, tt := range []struct {
		name     string
		compiled compiler.CompiledNode
		cause    string
	}{
		{"wrong node", compiler.CompiledNode{NodeID: "another-node"}, "another-node"},
		{"conflicting final tags", badMap, "inbound_identities[1]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := controllertraffic.BuildCollectionPolicy(quota, tt.compiled)
			if !reflect.DeepEqual(got, trafficpolicy.TrafficPolicyDocument{}) || err == nil || !strings.Contains(err.Error(), tt.cause) {
				t.Fatalf("invalid final map = %#v, %v; want zero document and %q cause", got, err, tt.cause)
			}
		})
	}
	if !reflect.DeepEqual(compiled.ClientIdentities, beforeClients) || !reflect.DeepEqual(compiled.InboundBindings, beforeInbounds) || !reflect.DeepEqual(compiled.OutboundIdentities, beforeOutbounds) {
		t.Fatal("projection changed compiled final maps")
	}
	if got := collectionTotalChanges(t, db); got != beforeChanges {
		t.Fatalf("failed projection changed persisted business state: total_changes %d -> %d", beforeChanges, got)
	}
}

func collectionTotalChanges(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var changes int64
	if err := db.QueryRowContext(context.Background(), "SELECT total_changes()").Scan(&changes); err != nil {
		t.Fatal(err)
	}
	return changes
}
