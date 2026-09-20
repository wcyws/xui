package compiler_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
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
	deploy "github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildDeploymentBundleUsesRealFrozenRevisionAndNodeWire(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-deployment-bundle-real"
	db := openDeploymentBundleDB(t)
	defer db.Close()
	transactor := storecore.NewTransactor(db)
	seedDeploymentBundleNode(t, ctx, db, transactor, nodeID)

	clientRepository := storeclients.NewRepository(db, transactor)
	if _, err := clientRepository.Create(ctx, controllerclients.GlobalClient{
		ID:                   "client-deployment-bundle",
		Name:                 "deployment-bundle-client",
		Email:                "deployment-bundle@example.test",
		VLESSUUID:            "11111111-1111-4111-8111-111111111111",
		HY2Auth:              "deployment-bundle-hy2-auth",
		XrayUserStatIdentity: "deployment-bundle-stat@example.test",
	}); err != nil {
		t.Fatalf("GlobalClient Create() error = %v", err)
	}
	if _, err := clientRepository.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID:     nodeID,
		ClientID:   "client-deployment-bundle",
		InboundIDs: []string{"bundle-vless"},
		Enabled:    true,
	}); err != nil {
		t.Fatalf("NodeClientBinding UpsertBinding() error = %v", err)
	}

	draftRepository := storedrafts.NewRepository(db, transactor)
	if _, err := draftRepository.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatalf("Draft GetOrCreate() error = %v", err)
	}
	if _, err := draftRepository.Save(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  2,
		Document: deploymentBundleDocument(),
	}); err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}

	frozen, err := controllerdrafts.NewPreviewService(transactor, draftRepository, clientRepository).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompileFrozen() error = %v", err)
	}
	revision, err := controllerdrafts.NewRevisionService(draftRepository).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatalf("CreateRevision() error = %v", err)
	}
	if revision.RevisionID == "" || revision.Frozen.Compiled.NodeID != nodeID {
		t.Fatalf("CreateRevision() result = %#v, want the returned frozen revision", revision)
	}

	policy := json.RawMessage(`{"test_marker":"custom-opaque","limits":{"source":"caller-owned"}}`)
	compiledJSONBefore := append([]byte(nil), revision.Frozen.Compiled.JSON...)
	policyBefore := append([]byte(nil), policy...)
	built, err := compiler.BuildDeploymentBundle(revision.RevisionID, revision.Frozen.Compiled, policy)
	if err != nil {
		t.Fatalf("BuildDeploymentBundle() error = %v", err)
	}
	if !bytes.Equal(revision.Frozen.Compiled.JSON, compiledJSONBefore) {
		t.Fatalf("builder changed compiled JSON bytes: got %s, want %s", revision.Frozen.Compiled.JSON, compiledJSONBefore)
	}
	if !bytes.Equal(policy, policyBefore) {
		t.Fatalf("builder changed policy bytes: got %s, want %s", policy, policyBefore)
	}
	manifest := built.Manifest()
	if manifest.SchemaVersion != bundle.SchemaVersionV2 {
		t.Fatalf("Bundle schema version = %q, want %q", manifest.SchemaVersion, bundle.SchemaVersionV2)
	}
	if manifest.RevisionID != revision.RevisionID {
		t.Fatalf("Bundle revision ID = %q, want %q", manifest.RevisionID, revision.RevisionID)
	}
	if manifest.NodeID != revision.Frozen.Compiled.NodeID {
		t.Fatalf("Bundle node ID = %q, want %q", manifest.NodeID, revision.Frozen.Compiled.NodeID)
	}
	if manifest.CoreType != revision.Frozen.Compiled.CoreType {
		t.Fatalf("Bundle core type = %q, want %q", manifest.CoreType, revision.Frozen.Compiled.CoreType)
	}
	if manifest.CoreVersion != revision.Frozen.Compiled.TargetVersion {
		t.Fatalf("Bundle core version = %q, want %q", manifest.CoreVersion, revision.Frozen.Compiled.TargetVersion)
	}
	wire, err := json.Marshal(built)
	if err != nil {
		t.Fatalf("json.Marshal(Bundle) error = %v", err)
	}
	var roundTrip bundle.Bundle
	if err := json.Unmarshal(wire, &roundTrip); err != nil {
		t.Fatalf("json.Unmarshal(Bundle) error = %v", err)
	}
	if !reflect.DeepEqual(roundTrip.Manifest(), manifest) {
		t.Fatalf("wire manifest = %#v, want %#v", roundTrip.Manifest(), manifest)
	}
	assertJSONEquivalent(t, roundTrip.CoreConfig(), compiledJSONBefore)
	compactPolicy := compactJSON(t, policyBefore)
	if !bytes.Equal(roundTrip.TrafficPolicy(), compactPolicy) {
		t.Fatalf("wire policy = %s, want compact original %s", roundTrip.TrafficPolicy(), compactPolicy)
	}

	root := t.TempDir()
	bundlePath := filepath.Join(root, "deployment-bundle.json")
	if err := os.WriteFile(bundlePath, wire, 0o600); err != nil {
		t.Fatalf("WriteFile(Bundle) error = %v", err)
	}
	inspected, err := deploy.InspectBundle(bundlePath)
	if err != nil {
		t.Fatalf("InspectBundle() error = %v", err)
	}
	if !reflect.DeepEqual(inspected, manifest) {
		t.Fatalf("InspectBundle() = %#v, want %#v", inspected, manifest)
	}

	staging := filepath.Join(root, "staging")
	report, err := deploy.ExtractBundle(bundlePath, staging)
	if err != nil {
		t.Fatalf("ExtractBundle() error = %v", err)
	}
	coreJSON, err := os.ReadFile(report.CoreConfigPath)
	if err != nil {
		t.Fatalf("ReadFile(core config) error = %v", err)
	}
	policyJSON, err := os.ReadFile(report.TrafficPolicyPath)
	if err != nil {
		t.Fatalf("ReadFile(traffic policy) error = %v", err)
	}
	assertJSONEquivalent(t, coreJSON, compiledJSONBefore)
	if !bytes.Equal(policyJSON, compactPolicy) {
		t.Fatalf("extracted policy JSON = %s, want compact original %s", policyJSON, compactPolicy)
	}
}

func assertJSONEquivalent(t *testing.T, got, want []byte) {
	t.Helper()
	decode := func(raw []byte) any {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			t.Fatalf("decode JSON %s: %v", raw, err)
		}
		return value
	}
	if gotValue, wantValue := decode(got), decode(want); !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("JSON values differ: got %s (%#v), want %s (%#v)", got, gotValue, want, wantValue)
	}
}

func compactJSON(t *testing.T, raw []byte) []byte {
	t.Helper()
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		t.Fatalf("compact JSON %s: %v", raw, err)
	}
	return compact.Bytes()
}

func openDeploymentBundleDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db
}

func seedDeploymentBundleNode(t *testing.T, ctx context.Context, db *sql.DB, transactor *storecore.Transactor, nodeID string) {
	t.Helper()
	credentialID := "credential-" + nodeID
	if _, err := storecredentials.NewRepository(db, transactor).Create(ctx, controllercredentials.SSHCredential{
		ID:              credentialID,
		Name:            "deployment-bundle-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-deployment-bundle-ciphertext"),
	}); err != nil {
		t.Fatalf("SSHCredential Create() error = %v", err)
	}
	if _, err := storenodes.NewRepository(db, transactor).Create(ctx, controllernodes.Node{
		ID:           nodeID,
		Alias:        "deployment-bundle-node",
		Host:         "127.0.0.1",
		SSHPort:      22,
		CredentialID: credentialID,
	}); err != nil {
		t.Fatalf("Node Create() error = %v", err)
	}
}

func deploymentBundleDocument() controllerdrafts.Document {
	return controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{{
			ID:                "bundle-vless",
			Tag:               "bundle-vless",
			Protocol:          ir.ProtocolVLESS,
			Listen:            "127.0.0.1",
			Port:              12001,
			DefaultOutboundID: "bundle-direct",
			ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			Transport:         transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security:          security.SecurityConfig{Kind: security.KindNone},
		}},
		Outbounds: []controllerdrafts.OutboundConfig{{
			OutboundConfig: ir.OutboundConfig{
				ID:       "bundle-direct",
				Tag:      "bundle-direct",
				Protocol: ir.ProtocolFreedom,
			},
			Freedom: outbound.FreedomConfig{},
		}},
		Core: controllerdrafts.CoreMetadata{
			CoreType:      "xray",
			TargetVersion: "26.7.28",
			APIAddress:    "127.0.0.1:19085",
		},
	}
}
