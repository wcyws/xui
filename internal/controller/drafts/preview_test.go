package drafts_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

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
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompilePreviewUsesRealDraftAndPM04ReadersInOneTransaction(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-preview-real-chain"
	fixture := seedPreviewFixture(t, nodeID)
	saved := fixture.saved

	draftReader := &recordingPreviewDraftReader{repository: fixture.drafts}
	clientReader := &recordingPreviewClientReader{repository: fixture.clients}
	runner := &recordingPreviewRunner{
		runner: fixture.transactor,
		afterCommit: func() error {
			if _, err := fixture.db.ExecContext(ctx, `
UPDATE clients
SET vless_uuid = ?, hy2_auth = ?, xray_user_stat_identity = ?
WHERE id = ?`,
				"99999999-9999-4999-8999-999999999999",
				"new-hy2-auth",
				"new-stat@example.test",
				"client-main",
			); err != nil {
				return err
			}
			mutatedDocument := saved.Document
			mutatedDocument.Core.APIAddress = "127.0.0.1:19086"
			encoded, err := json.Marshal(mutatedDocument)
			if err != nil {
				return err
			}
			_, err = fixture.db.ExecContext(ctx, `
UPDATE node_drafts SET document = ? WHERE node_id = ?`, string(encoded), nodeID)
			return err
		},
	}
	service := controllerdrafts.NewPreviewService(runner, draftReader, clientReader)
	compiled, err := service.CompilePreview(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompilePreview() error = %v", err)
	}
	if runner.calls != 1 || !runner.committed {
		t.Fatalf("transaction calls/commit = (%d, %t), want one committed transaction", runner.calls, runner.committed)
	}
	if !runner.afterCommitRan {
		t.Fatal("recording runner did not mutate persistence after commit")
	}
	if len(draftReader.txs) != 1 || len(clientReader.listTxs) != 1 || len(clientReader.getTxs) != 3 {
		t.Fatalf("transaction-bound calls = draft:%d list:%d get:%d, want 1/1/3", len(draftReader.txs), len(clientReader.listTxs), len(clientReader.getTxs))
	}
	for _, seen := range append(append(append([]*sql.Tx{}, draftReader.txs...), clientReader.listTxs...), clientReader.getTxs...) {
		if seen != runner.callbackTx {
			t.Fatalf("provider transaction pointer = %p, want callback transaction %p", seen, runner.callbackTx)
		}
	}

	if compiled.NodeID != nodeID || compiled.CoreType != "xray" || compiled.TargetVersion != "26.7.28" || compiled.APIAddress != "127.0.0.1:19085" {
		t.Fatalf("compiled metadata = %#v", compiled)
	}
	configRoot := previewConfigTree(t, compiled.Config)
	jsonRoot := decodePreviewJSON(t, compiled.JSON).(map[string]any)
	if !reflect.DeepEqual(configRoot, jsonRoot) {
		t.Fatalf("CompiledNode Config and JSON describe different trees: config=%#v json=%#v", configRoot, jsonRoot)
	}
	if configRoot["log"].(map[string]any)["loglevel"] != "warning" {
		t.Fatalf("raw patch = %#v, want final log level warning", configRoot["log"])
	}
	if number, ok := configRoot["preview_large"].(json.Number); !ok || string(number) != "90071992547409931234567890" {
		t.Fatalf("raw patch number = %#v (%T), want exact json.Number", configRoot["preview_large"], configRoot["preview_large"])
	}
	if strings.Contains(string(compiled.JSON), "main-display@example.test") ||
		strings.Contains(string(compiled.JSON), "disabled-stat@example.test") ||
		strings.Contains(string(compiled.JSON), "99999999-9999-4999-8999-999999999999") ||
		strings.Contains(string(compiled.JSON), "new-hy2-auth") ||
		strings.Contains(string(compiled.JSON), "new-stat@example.test") {
		t.Fatalf("final JSON used display or disabled identity: %s", compiled.JSON)
	}

	vless := findPreviewInbound(t, configRoot, "preview-vless")
	hy2 := findPreviewInbound(t, configRoot, "preview-hy2")
	assertPreviewClient(t, vless, "main-stat@example.test", "11111111-1111-4111-8111-111111111111", "")
	assertPreviewClient(t, vless, "vless-stat@example.test", "22222222-2222-4222-8222-222222222222", "")
	assertPreviewClient(t, hy2, "main-stat@example.test", "", "main-hy2-auth")
	if _, ok := compiled.Trace["client"]["client-disabled"]; ok {
		t.Fatalf("disabled client unexpectedly has trace: %#v", compiled.Trace["client"])
	}
	if len(compiled.Trace["client"]["client-main"]) != 2 || len(compiled.Trace["client"]["client-vless-only"]) != 1 {
		t.Fatalf("client trace = %#v, want main twice and vless-only once", compiled.Trace["client"])
	}
	bindingsByID := make(map[string]compiler.InboundBinding, len(compiled.InboundBindings))
	for _, binding := range compiled.InboundBindings {
		bindingsByID[binding.InboundID] = binding
	}
	if !reflect.DeepEqual(bindingsByID["preview-vless"].ClientIDs, []string{"client-main", "client-vless-only"}) ||
		!reflect.DeepEqual(bindingsByID["preview-hy2"].ClientIDs, []string{"client-main"}) {
		t.Fatalf("compiled inbound membership = %#v", bindingsByID)
	}

	if !compiled.Validation.Valid {
		t.Fatalf("compiled validation = %#v, want valid", compiled.Validation)
	}
	if !reflect.DeepEqual(compiled.ClientIdentities, []compiler.ClientIdentity{
		{ClientID: "client-main", CoreEmail: "main-stat@example.test"},
		{ClientID: "client-vless-only", CoreEmail: "vless-stat@example.test"},
	}) {
		t.Fatalf("client identities = %#v", compiled.ClientIdentities)
	}
	if !reflect.DeepEqual(compiled.OutboundIdentities, []compiler.OutboundIdentity{
		{OutboundID: "preview-direct", Tag: "preview-direct", Protocol: "freedom"},
		{OutboundID: "preview-hy2-relay", Tag: "preview-hy2-relay", Protocol: "hysteria"},
	}) {
		t.Fatalf("outbound identities = %#v", compiled.OutboundIdentities)
	}
	assertPreviewTypedFields(t, configRoot)
	assertPreviewTrace(t, configRoot, compiled.Trace)

	readBack, err := fixture.drafts.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("post-preview Draft read error = %v", err)
	}
	if readBack.Version != saved.Version || !readBack.CreatedAt.Equal(saved.CreatedAt) || !readBack.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("preview changed persisted Draft version/times = %#v, want version/times from %#v", readBack, saved)
	}
	if readBack.Document.Core.APIAddress != "127.0.0.1:19086" {
		t.Fatalf("post-commit test mutation did not persist Core change: %#v", readBack.Document.Core)
	}
	if got := findPreviewClient(t, vless, "main-stat@example.test")["id"]; got != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("compiled artifact changed after post-commit persistent mutation: id=%v", got)
	}
}

func TestCompilePreviewReturnsZeroArtifactAfterCommittedReadRollback(t *testing.T) {
	ctx := context.Background()
	fixture := seedPreviewFixture(t, "node-preview-transaction-failure")
	draftReader := &recordingPreviewDraftReader{repository: fixture.drafts}
	clientReader := &recordingPreviewClientReader{repository: fixture.clients}
	cause := errors.New("preview transaction rollback sentinel")
	runner := &rollbackPreviewRunner{
		runner: fixture.transactor,
		cause:  cause,
		nodeID: fixture.saved.NodeID,
	}
	service := controllerdrafts.NewPreviewService(runner, draftReader, clientReader)
	got, err := service.CompilePreview(ctx, fixture.saved.NodeID)
	if !reflect.DeepEqual(got, compiler.CompiledNode{}) {
		t.Fatalf("CompilePreview() artifact = %#v, want zero artifact", got)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("CompilePreview() error = %v, want cause %v", err, cause)
	}
	if !runner.callbackCalled || !runner.readCompleted {
		t.Fatalf("rollback runner state = called:%t read_completed:%t, want both true", runner.callbackCalled, runner.readCompleted)
	}
	if len(draftReader.txs) != 1 || len(clientReader.listTxs) != 1 || len(clientReader.getTxs) != 3 {
		t.Fatalf("rollback transaction-bound calls = draft:%d list:%d get:%d, want 1/1/3", len(draftReader.txs), len(clientReader.listTxs), len(clientReader.getTxs))
	}
	readBack, err := fixture.drafts.GetOrCreate(ctx, fixture.saved.NodeID)
	if err != nil {
		t.Fatalf("post-rollback Draft read error = %v", err)
	}
	if readBack.Version != fixture.saved.Version {
		t.Fatalf("rollback probe changed Draft version = %d, want %d", readBack.Version, fixture.saved.Version)
	}
}

func TestCompilePreviewPresentNullRawPatchReturnsZeroArtifact(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-preview-null-patch"
	fixture := seedPreviewFixture(t, nodeID)
	document := fixture.saved.Document
	document.RawPatch = controllerdrafts.RawPatch{Present: true, Value: json.RawMessage("null")}
	if _, err := fixture.drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: fixture.saved.Version + 1, Document: document}); err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}

	service := controllerdrafts.NewPreviewService(fixture.transactor, fixture.drafts, fixture.clients)
	got, err := service.CompilePreview(ctx, nodeID)
	if !reflect.DeepEqual(got, compiler.CompiledNode{}) {
		t.Fatalf("CompilePreview() artifact = %#v, want zero artifact", got)
	}
	if err == nil || !strings.Contains(err.Error(), "raw_patch_invalid") {
		t.Fatalf("CompilePreview() error = %v, want real compiler raw-patch failure", err)
	}
}

func TestCompilePreviewAbsentRawPatchSucceeds(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-preview-absent-patch"
	fixture := seedPreviewFixture(t, nodeID)
	document := fixture.saved.Document
	document.RawPatch = controllerdrafts.RawPatch{Present: false, Value: json.RawMessage("null")}
	if _, err := fixture.drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: fixture.saved.Version + 1, Document: document}); err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}

	compiled, err := controllerdrafts.NewPreviewService(fixture.transactor, fixture.drafts, fixture.clients).CompilePreview(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompilePreview() error = %v", err)
	}
	if _, ok := compiled.Config["preview_large"]; ok {
		t.Fatalf("absent RawPatch unexpectedly applied preview_large: %#v", compiled.Config["preview_large"])
	}
}

func TestCompilePreviewMissingDraftDoesNotCreate(t *testing.T) {
	ctx := context.Background()
	db := openPreviewDB(t)
	transactor := storecore.NewTransactor(db)
	nodeID := "node-preview-missing-draft"
	draftRepository := storedrafts.NewRepository(db, transactor)
	clientRepository := storeclients.NewRepository(db, transactor)
	compiled, err := controllerdrafts.NewPreviewService(transactor, draftRepository, clientRepository).CompilePreview(ctx, nodeID)
	if !reflect.DeepEqual(compiled, compiler.CompiledNode{}) {
		t.Fatalf("missing Draft artifact = %#v, want zero artifact", compiled)
	}
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing Draft error = %v, want sql.ErrNoRows cause", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("missing Draft count: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing Draft row count = %d, want pure-read zero", count)
	}
}

func TestCompilePreviewPropagatesProfileProviderGap(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-preview-missing-profile"
	fixture := seedPreviewFixture(t, nodeID)
	document := fixture.saved.Document
	document.Inbounds[0].ProfileRefs = []ir.ProfileRef{{ProfileID: "missing-profile"}}
	if _, err := fixture.drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: fixture.saved.Version + 1, Document: document}); err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}

	compiled, err := controllerdrafts.NewPreviewService(fixture.transactor, fixture.drafts, fixture.clients).CompilePreview(ctx, nodeID)
	if !reflect.DeepEqual(compiled, compiler.CompiledNode{}) {
		t.Fatalf("missing profile artifact = %#v, want zero artifact", compiled)
	}
	if err == nil || !strings.Contains(err.Error(), "profile") {
		t.Fatalf("missing profile error = %v, want real resolver profile failure", err)
	}
}

func TestCompilePreviewRejectsEnabledUnknownInboundReference(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-preview-unknown-inbound"
	fixture := seedPreviewFixture(t, nodeID)
	if _, err := fixture.clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID:     nodeID,
		ClientID:   "client-main",
		InboundIDs: []string{"preview-vless", "missing-inbound"},
		Enabled:    true,
	}); err != nil {
		t.Fatalf("binding UpsertBinding() error = %v", err)
	}

	compiled, err := controllerdrafts.NewPreviewService(fixture.transactor, fixture.drafts, fixture.clients).CompilePreview(ctx, nodeID)
	if !reflect.DeepEqual(compiled, compiler.CompiledNode{}) {
		t.Fatalf("unknown inbound artifact = %#v, want zero artifact", compiled)
	}
	if err == nil || !strings.Contains(err.Error(), "missing-inbound") {
		t.Fatalf("unknown inbound error = %v, want actual inbound ID", err)
	}
}

func previewDocument() controllerdrafts.Document {
	return controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{
			{
				ID:                "preview-vless",
				Tag:               "preview-vless",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              12001,
				DefaultOutboundID: "preview-direct",
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
				Transport:         transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
				Security:          security.SecurityConfig{Kind: security.KindNone},
			},
			{
				ID:                "preview-hy2",
				Tag:               "preview-hy2",
				Protocol:          ir.ProtocolHysteria2,
				Listen:            "127.0.0.1",
				Port:              12002,
				DefaultOutboundID: "preview-direct",
				ProtocolConfig:    json.RawMessage(`{"version":2}`),
				Transport: transport.Config{
					Kind:     transport.KindHysteria,
					Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 77},
				},
				Security: security.SecurityConfig{
					Kind: security.KindTLS,
					TLS:  &security.TLSSettings{ServerName: "preview.example.test"},
				},
			},
		},
		Outbounds: []controllerdrafts.OutboundConfig{
			{
				OutboundConfig: ir.OutboundConfig{
					ID:       "preview-direct",
					Tag:      "preview-direct",
					Protocol: ir.ProtocolFreedom,
				},
				Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"},
			},
			{
				OutboundConfig: ir.OutboundConfig{
					ID:       "preview-hy2-relay",
					Tag:      "preview-hy2-relay",
					Protocol: ir.ProtocolHysteria2,
				},
				Sockopt: advanced.SockoptConfig{Mark: 17},
				Hysteria2: outbound.Hysteria2Config{
					Version: 2,
					Address: "relay.example.test",
					Port:    443,
					Transport: transport.Config{
						Kind:     transport.KindHysteria,
						Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 88},
					},
					Security: security.SecurityConfig{
						Kind: security.KindTLS,
						TLS:  &security.TLSSettings{ServerName: "relay.example.test"},
					},
				},
			},
		},
		Core: controllerdrafts.CoreMetadata{
			CoreType:      "xray",
			TargetVersion: "26.7.28",
			APIAddress:    "127.0.0.1:19085",
		},
		RawPatch: controllerdrafts.RawPatch{
			Present: true,
			Value:   json.RawMessage(`{"log":{"loglevel":"warning"},"preview_large":90071992547409931234567890}`),
		},
	}
}

type recordingPreviewRunner struct {
	runner         *storecore.Transactor
	calls          int
	callbackTx     *sql.Tx
	committed      bool
	afterCommit    func() error
	afterCommitRan bool
}

func (r *recordingPreviewRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	err := r.runner.WithTx(ctx, func(tx *sql.Tx) error {
		r.callbackTx = tx
		return fn(tx)
	})
	if err != nil {
		return err
	}
	r.committed = true
	if r.afterCommit != nil {
		r.afterCommitRan = true
		return r.afterCommit()
	}
	return nil
}

type rollbackPreviewRunner struct {
	runner         *storecore.Transactor
	cause          error
	nodeID         string
	callbackCalled bool
	readCompleted  bool
}

func (r *rollbackPreviewRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	return r.runner.WithTx(ctx, func(tx *sql.Tx) error {
		r.callbackCalled = true
		if err := fn(tx); err != nil {
			return err
		}
		r.readCompleted = true
		if _, err := tx.ExecContext(ctx, `
UPDATE node_drafts SET draft_version = draft_version + 1 WHERE node_id = ?`, r.nodeID); err != nil {
			return err
		}
		return r.cause
	})
}

type recordingPreviewDraftReader struct {
	repository *storedrafts.Repository
	txs        []*sql.Tx
}

func (r *recordingPreviewDraftReader) GetTx(ctx context.Context, tx *sql.Tx, nodeID string) (controllerdrafts.Draft, error) {
	r.txs = append(r.txs, tx)
	return r.repository.GetTx(ctx, tx, nodeID)
}

type recordingPreviewClientReader struct {
	repository *storeclients.Repository
	listTxs    []*sql.Tx
	getTxs     []*sql.Tx
}

func (r *recordingPreviewClientReader) ListBindingsByNodeTx(ctx context.Context, tx *sql.Tx, nodeID string) ([]controllerclients.NodeClientBinding, error) {
	r.listTxs = append(r.listTxs, tx)
	return r.repository.ListBindingsByNodeTx(ctx, tx, nodeID)
}

func (r *recordingPreviewClientReader) GetTx(ctx context.Context, tx *sql.Tx, clientID string) (controllerclients.GlobalClient, error) {
	r.getTxs = append(r.getTxs, tx)
	return r.repository.GetTx(ctx, tx, clientID)
}

func openPreviewDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type previewFixture struct {
	db         *sql.DB
	transactor *storecore.Transactor
	drafts     *storedrafts.Repository
	clients    *storeclients.Repository
	saved      controllerdrafts.Draft
}

func seedPreviewFixture(t *testing.T, nodeID string) previewFixture {
	t.Helper()
	ctx := context.Background()
	db := openPreviewDB(t)
	transactor := storecore.NewTransactor(db)
	seedPreviewNode(t, ctx, db, transactor, nodeID)
	clientRepository := storeclients.NewRepository(db, transactor)
	seedPreviewClientsAndBindings(t, ctx, clientRepository, nodeID)
	draftRepository := storedrafts.NewRepository(db, transactor)
	created, err := draftRepository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("Draft GetOrCreate() error = %v", err)
	}
	saved, err := draftRepository.Save(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  23,
		Document: previewDocument(),
	})
	if err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}
	if !saved.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("saved CreatedAt = %v, want F21 CreatedAt %v", saved.CreatedAt, created.CreatedAt)
	}
	return previewFixture{
		db:         db,
		transactor: transactor,
		drafts:     draftRepository,
		clients:    clientRepository,
		saved:      saved,
	}
}

func seedPreviewNode(t *testing.T, ctx context.Context, db *sql.DB, transactor *storecore.Transactor, nodeID string) {
	t.Helper()
	if _, err := storecredentials.NewRepository(db, transactor).Create(ctx, controllercredentials.SSHCredential{
		ID:              "credential-" + nodeID,
		Name:            "preview-test-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-preview-test-ciphertext"),
	}); err != nil {
		t.Fatalf("credential Create() error = %v", err)
	}
	if _, err := storenodes.NewRepository(db, transactor).Create(ctx, controllernodes.Node{
		ID:           nodeID,
		Alias:        "preview-node",
		Host:         "127.0.0.1",
		SSHPort:      22,
		CredentialID: "credential-" + nodeID,
	}); err != nil {
		t.Fatalf("node Create() error = %v", err)
	}
}

func seedPreviewClientsAndBindings(t *testing.T, ctx context.Context, repository *storeclients.Repository, nodeID string) {
	t.Helper()
	clients := []controllerclients.GlobalClient{
		{ID: "client-disabled", Name: "disabled-display", Email: "disabled-display@example.test", VLESSUUID: "33333333-3333-4333-8333-333333333333", HY2Auth: "disabled-hy2-auth", XrayUserStatIdentity: "disabled-stat@example.test"},
		{ID: "client-main", Name: "main-display", Email: "main-display@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "main-hy2-auth", XrayUserStatIdentity: "main-stat@example.test"},
		{ID: "client-vless-only", Name: "vless-display", Email: "vless-display@example.test", VLESSUUID: "22222222-2222-4222-8222-222222222222", HY2Auth: "vless-only-hy2-auth", XrayUserStatIdentity: "vless-stat@example.test"},
	}
	for _, client := range clients {
		if _, err := repository.Create(ctx, client); err != nil {
			t.Fatalf("client %q Create() error = %v", client.ID, err)
		}
	}
	for _, binding := range []controllerclients.NodeClientBinding{
		{NodeID: nodeID, ClientID: "client-disabled", InboundIDs: []string{"preview-vless", "preview-hy2"}},
		{NodeID: nodeID, ClientID: "client-main", InboundIDs: []string{"preview-vless", "preview-hy2"}, Enabled: true},
		{NodeID: nodeID, ClientID: "client-vless-only", InboundIDs: []string{"preview-vless"}, Enabled: true},
	} {
		if _, err := repository.UpsertBinding(ctx, binding); err != nil {
			t.Fatalf("binding %q UpsertBinding() error = %v", binding.ClientID, err)
		}
	}
}

func previewConfigTree(t *testing.T, config map[string]any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("json.Marshal(CompiledNode.Config) error = %v", err)
	}
	value, ok := decodePreviewJSON(t, encoded).(map[string]any)
	if !ok {
		t.Fatalf("CompiledNode.Config JSON tree = %#v, want object", value)
	}
	return value
}

func decodePreviewJSON(t *testing.T, encoded []byte) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}
	return value
}

func assertPreviewTypedFields(t *testing.T, config map[string]any) {
	t.Helper()
	hy2 := findPreviewInbound(t, config, "preview-hy2")
	hy2Stream := hy2["streamSettings"].(map[string]any)
	hysteriaSettings := hy2Stream["hysteriaSettings"].(map[string]any)
	if hysteriaSettings["udpIdleTimeout"] != json.Number("77") {
		t.Fatalf("HY2 inbound UDP idle timeout = %#v, want 77", hysteriaSettings["udpIdleTimeout"])
	}

	direct := findPreviewOutbound(t, config, "preview-direct")
	directSettings := direct["settings"].(map[string]any)
	if directSettings["domainStrategy"] != "UseIPv4" {
		t.Fatalf("Freedom outbound domain strategy = %#v, want UseIPv4", directSettings["domainStrategy"])
	}

	relay := findPreviewOutbound(t, config, "preview-hy2-relay")
	relayStream := relay["streamSettings"].(map[string]any)
	if relayStream["sockopt"].(map[string]any)["mark"] != json.Number("17") {
		t.Fatalf("HY2 outbound sockopt mark = %#v, want 17", relayStream["sockopt"])
	}
	if relayStream["hysteriaSettings"].(map[string]any)["udpIdleTimeout"] != json.Number("88") {
		t.Fatalf("HY2 outbound UDP idle timeout = %#v, want 88", relayStream["hysteriaSettings"])
	}
	if relayStream["tlsSettings"].(map[string]any)["serverName"] != "relay.example.test" {
		t.Fatalf("HY2 outbound TLS server name = %#v, want relay.example.test", relayStream["tlsSettings"])
	}
}

func assertPreviewTrace(t *testing.T, config map[string]any, trace compiler.TraceMap) {
	t.Helper()
	expectations := []struct {
		kind  string
		id    string
		count int
	}{
		{kind: "node", id: "node-preview-real-chain", count: 1},
		{kind: "inbound", id: "preview-vless", count: 1},
		{kind: "inbound", id: "preview-hy2", count: 1},
		{kind: "outbound", id: "preview-direct", count: 1},
		{kind: "outbound", id: "preview-hy2-relay", count: 1},
		{kind: "client", id: "client-main", count: 2},
		{kind: "client", id: "client-vless-only", count: 1},
	}
	for _, want := range expectations {
		paths := trace[want.kind][want.id]
		if len(paths) != want.count {
			t.Fatalf("trace[%q][%q] = %#v, want %d pointer(s)", want.kind, want.id, paths, want.count)
		}
		for _, path := range paths {
			if _, ok := resolvePreviewJSONPointer(config, path); !ok {
				t.Fatalf("trace[%q][%q] pointer %q does not resolve", want.kind, want.id, path)
			}
		}
	}
	for _, path := range trace["client"]["client-main"] {
		client, ok := resolvePreviewJSONPointer(config, path)
		if !ok {
			t.Fatalf("main client trace pointer %q does not resolve", path)
		}
		object := client.(map[string]any)
		if object["email"] != "main-stat@example.test" {
			t.Fatalf("main client trace %q = %#v, want independent stats identity", path, object)
		}
		if object["id"] != "11111111-1111-4111-8111-111111111111" && object["auth"] != "main-hy2-auth" {
			t.Fatalf("main client trace %q = %#v, want actual VLESS/HY2 credential", path, object)
		}
	}
}

func resolvePreviewJSONPointer(root any, pointer string) (any, bool) {
	if pointer == "" {
		return root, true
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, false
	}
	current := root
	for _, token := range strings.Split(pointer[1:], "/") {
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch value := current.(type) {
		case map[string]any:
			var ok bool
			current, ok = value[token]
			if !ok {
				return nil, false
			}
		case []any:
			index, err := strconv.Atoi(token)
			if err != nil || index < 0 || index >= len(value) {
				return nil, false
			}
			current = value[index]
		default:
			return nil, false
		}
	}
	return current, true
}

func findPreviewOutbound(t *testing.T, config map[string]any, tag string) map[string]any {
	t.Helper()
	values, ok := config["outbounds"].([]any)
	if !ok {
		t.Fatalf("outbounds = %#v, want array", config["outbounds"])
	}
	for _, value := range values {
		outbound, ok := value.(map[string]any)
		if ok && outbound["tag"] == tag {
			return outbound
		}
	}
	t.Fatalf("outbound tag %q not found in %#v", tag, values)
	return nil
}

func findPreviewInbound(t *testing.T, config map[string]any, tag string) map[string]any {
	t.Helper()
	values, ok := config["inbounds"].([]any)
	if !ok {
		t.Fatalf("inbounds = %#v, want array", config["inbounds"])
	}
	for _, value := range values {
		inbound, ok := value.(map[string]any)
		if ok && inbound["tag"] == tag {
			return inbound
		}
	}
	t.Fatalf("inbound tag %q not found in %#v", tag, values)
	return nil
}

func assertPreviewClient(t *testing.T, inbound map[string]any, email, uuid, auth string) {
	t.Helper()
	settings := inbound["settings"].(map[string]any)
	clients := settings["clients"].([]any)
	for _, value := range clients {
		client := value.(map[string]any)
		if client["email"] != email {
			continue
		}
		if uuid != "" && client["id"] != uuid {
			t.Fatalf("client %q uuid = %#v, want %q", email, client["id"], uuid)
		}
		if auth != "" && client["auth"] != auth {
			t.Fatalf("client %q auth = %#v, want %q", email, client["auth"], auth)
		}
		return
	}
	t.Fatalf("client email %q not found in %#v", email, clients)
}

func findPreviewClient(t *testing.T, inbound map[string]any, email string) map[string]any {
	t.Helper()
	settings := inbound["settings"].(map[string]any)
	clients := settings["clients"].([]any)
	for _, value := range clients {
		client := value.(map[string]any)
		if client["email"] == email {
			return client
		}
	}
	t.Fatalf("client email %q not found in %#v", email, clients)
	return nil
}
