package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestCompileFrozenKeepsSourceAndCompiledValuesFromOneRead(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-frozen-real-chain"
	fixture := seedPreviewFixture(t, nodeID)
	saved := fixture.saved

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

	frozen, err := controllerdrafts.NewPreviewService(runner, fixture.drafts, fixture.clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompileFrozen() error = %v", err)
	}
	if runner.calls != 1 || !runner.committed || !runner.afterCommitRan {
		t.Fatalf("transaction state = calls:%d committed:%t after_commit:%t, want 1/true/true", runner.calls, runner.committed, runner.afterCommitRan)
	}
	if !reflect.DeepEqual(frozen.Draft, saved) {
		t.Fatalf("frozen Draft = %#v, want %#v", frozen.Draft, saved)
	}
	if got := frozen.Draft.Document.Core.APIAddress; got != "127.0.0.1:19085" {
		t.Fatalf("frozen Draft API address = %q, want original value", got)
	}

	wantBindings := []struct {
		clientID string
		enabled  bool
		inbounds []string
	}{
		{clientID: "client-disabled", inbounds: []string{"preview-vless", "preview-hy2"}},
		{clientID: "client-main", enabled: true, inbounds: []string{"preview-vless", "preview-hy2"}},
		{clientID: "client-vless-only", enabled: true, inbounds: []string{"preview-vless"}},
	}
	if len(frozen.Bindings) != len(wantBindings) || len(frozen.Clients) != len(wantBindings) {
		t.Fatalf("frozen source lengths = bindings:%d clients:%d, want %d each", len(frozen.Bindings), len(frozen.Clients), len(wantBindings))
	}
	for index, want := range wantBindings {
		binding := frozen.Bindings[index]
		if binding.NodeID != nodeID || binding.ClientID != want.clientID || binding.Enabled != want.enabled || !reflect.DeepEqual(binding.InboundIDs, want.inbounds) {
			t.Fatalf("frozen binding[%d] = %#v, want client=%q enabled=%t inbounds=%#v", index, binding, want.clientID, want.enabled, want.inbounds)
		}
		client := frozen.Clients[index]
		if client.ID != want.clientID {
			t.Fatalf("frozen client[%d] ID = %q, want %q", index, client.ID, want.clientID)
		}
	}
	if got := frozen.Clients[1].VLESSUUID; got != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("frozen client credential = %q, want original value", got)
	}
	if got := frozen.Clients[1].XrayUserStatIdentity; got != "main-stat@example.test" {
		t.Fatalf("frozen client statistics identity = %q, want original value", got)
	}
	if got := frozen.Clients[1].HY2Auth; got != "main-hy2-auth" {
		t.Fatalf("frozen HY2 credential = %q, want original value", got)
	}

	configRoot := previewConfigTree(t, frozen.Compiled.Config)
	jsonRoot := decodePreviewJSON(t, frozen.Compiled.JSON).(map[string]any)
	if !reflect.DeepEqual(configRoot, jsonRoot) {
		t.Fatalf("CompiledNode Config and JSON describe different trees: config=%#v json=%#v", configRoot, jsonRoot)
	}
	if frozen.Compiled.APIAddress != "127.0.0.1:19085" {
		t.Fatalf("compiled API address = %q, want original value", frozen.Compiled.APIAddress)
	}
	if strings.Contains(string(frozen.Compiled.JSON), "99999999-9999-4999-8999-999999999999") ||
		strings.Contains(string(frozen.Compiled.JSON), "new-hy2-auth") ||
		strings.Contains(string(frozen.Compiled.JSON), "new-stat@example.test") {
		t.Fatalf("compiled JSON used post-read client values: %s", frozen.Compiled.JSON)
	}
	vless := findPreviewInbound(t, configRoot, "preview-vless")
	hy2 := findPreviewInbound(t, configRoot, "preview-hy2")
	if got := findPreviewClient(t, vless, "main-stat@example.test")["id"]; got != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("compiled VLESS identity = %v, want original value", got)
	}
	assertPreviewClient(t, hy2, "main-stat@example.test", "", "main-hy2-auth")
	if !reflect.DeepEqual(frozen.Compiled.ClientIdentities, []compiler.ClientIdentity{
		{ClientID: "client-main", CoreEmail: "main-stat@example.test"},
		{ClientID: "client-vless-only", CoreEmail: "vless-stat@example.test"},
	}) {
		t.Fatalf("compiled client identities = %#v, want same-read members", frozen.Compiled.ClientIdentities)
	}
	bindingsByID := make(map[string]compiler.InboundBinding, len(frozen.Compiled.InboundBindings))
	for _, binding := range frozen.Compiled.InboundBindings {
		bindingsByID[binding.InboundID] = binding
	}
	wantCompiledBindings := map[string]compiler.InboundBinding{
		"preview-vless": {InboundID: "preview-vless", Tag: "preview-vless", Protocol: "vless", ClientIDs: []string{"client-main", "client-vless-only"}},
		"preview-hy2":   {InboundID: "preview-hy2", Tag: "preview-hy2", Protocol: "hysteria", ClientIDs: []string{"client-main"}},
	}
	if !reflect.DeepEqual(bindingsByID, wantCompiledBindings) {
		t.Fatalf("compiled inbound bindings = %#v, want same-read members", bindingsByID)
	}

	readBack, err := fixture.drafts.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("post-compile Draft read error = %v", err)
	}
	if readBack.Document.Core.APIAddress != "127.0.0.1:19086" {
		t.Fatalf("post-commit Draft mutation did not persist: %#v", readBack.Document.Core)
	}
	readBackClient, err := fixture.clients.Get(ctx, "client-main")
	if err != nil {
		t.Fatalf("post-compile Client read error = %v", err)
	}
	if readBackClient.VLESSUUID != "99999999-9999-4999-8999-999999999999" || readBackClient.HY2Auth != "new-hy2-auth" || readBackClient.XrayUserStatIdentity != "new-stat@example.test" {
		t.Fatalf("post-commit Client mutation did not persist: %#v", readBackClient)
	}
}

func TestCompileFrozenReturnsZeroAfterRealCompileFailure(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-frozen-compile-failure"
	fixture := seedPreviewFixture(t, nodeID)
	document := fixture.saved.Document
	document.RawPatch = controllerdrafts.RawPatch{Present: true, Value: json.RawMessage("null")}
	if _, err := fixture.drafts.Save(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  fixture.saved.Version + 1,
		Document: document,
	}); err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}
	fixture.db.SetMaxOpenConns(1)
	changesBefore := previewTotalChanges(t, fixture.db)

	frozen, err := controllerdrafts.NewPreviewService(fixture.transactor, fixture.drafts, fixture.clients).CompileFrozen(ctx, nodeID)
	if !reflect.DeepEqual(frozen, controllerdrafts.FrozenCompilation{}) {
		t.Fatalf("CompileFrozen() result = %#v, want zero result", frozen)
	}
	if err == nil || !strings.Contains(err.Error(), "raw_patch_invalid") {
		t.Fatalf("CompileFrozen() error = %v, want real compiler raw-patch failure", err)
	}
	readBack, err := fixture.drafts.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("post-failure Draft read error = %v", err)
	}
	if !reflect.DeepEqual(readBack.Document, document) || readBack.Version != fixture.saved.Version+1 {
		t.Fatalf("compile failure changed persisted Draft = %#v, want version %d and original failed input", readBack, fixture.saved.Version+1)
	}
	if changesAfter := previewTotalChanges(t, fixture.db); changesAfter != changesBefore {
		t.Fatalf("compile failure changed SQLite total_changes from %d to %d", changesBefore, changesAfter)
	}
}

func TestCompileFrozenMissingDraftDoesNotCreate(t *testing.T) {
	ctx := context.Background()
	db := openPreviewDB(t)
	transactor := storecore.NewTransactor(db)
	nodeID := "node-frozen-missing-draft"
	draftRepository := storedrafts.NewRepository(db, transactor)
	clientRepository := storeclients.NewRepository(db, transactor)

	frozen, err := controllerdrafts.NewPreviewService(transactor, draftRepository, clientRepository).CompileFrozen(ctx, nodeID)
	if !reflect.DeepEqual(frozen, controllerdrafts.FrozenCompilation{}) {
		t.Fatalf("missing Draft result = %#v, want zero result", frozen)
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

func previewTotalChanges(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var changes int64
	if err := db.QueryRowContext(context.Background(), "SELECT total_changes() ").Scan(&changes); err != nil {
		t.Fatalf("SQLite total_changes(): %v", err)
	}
	return changes
}
