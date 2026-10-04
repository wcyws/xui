package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// Real production migrations, Controller, SQLite and HTTP. Apply/SSH success
// is intentionally left to PM's independent production acceptance.
func TestDraftRevisionRestoreProductionPersistence(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.connectionManager.Close() })
	ctx := context.Background()
	tx := storecore.NewTransactor(db)
	revisions := storedrafts.NewRepository(db, tx)
	clients := storeclients.NewRepository(db, tx)
	credential, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name: "restore-fixture", Type: controllercredentials.CredentialKindPassword, Username: "fixture", Secret: []byte("local-test-fixture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, controllernodes.CreateNodeInput{Alias: "restore-node", Host: "127.0.0.1", Port: 9, Credential: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	nodeID := node.ID
	const clientID = "restore-client"
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: clientID, Name: "Restore client", Email: "restore@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "local-hy2-fixture", XrayUserStatIdentity: "restore-stat"}); err != nil {
		t.Fatal(err)
	}
	binding := controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}
	if _, err := clients.UpsertBinding(ctx, binding); err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(controller.Services)
	firstDraft := patchDraftThroughRouter(t, router, nodeID, draftCompileDocument())
	preview := controllerdrafts.NewPreviewService(tx, revisions, clients)
	createHistory := func() controllerdrafts.NodeRevision {
		t.Helper()
		frozen, err := preview.CompileFrozen(ctx, nodeID)
		if err != nil {
			t.Fatal(err)
		}
		revision, err := controllerdrafts.NewRevisionService(revisions).CreateRevision(ctx, frozen)
		if err != nil {
			t.Fatal(err)
		}
		return revision
	}
	first := createHistory()
	// Applied is pre-arranged repository input, not evidence of Node Apply.
	if err := revisions.SetAppliedRevision(ctx, nodeID, first.RevisionID); err != nil {
		t.Fatal(err)
	}
	secondDocument := draftCompileDocument()
	secondDocument.Inbounds[0].Port = 12002
	secondDocument.RawPatch.Value = json.RawMessage(`{"log":{"loglevel":"error"}}`)
	patchDraftThroughRouter(t, router, nodeID, secondDocument)
	second := createHistory()
	uuid := "22222222-2222-4222-8222-222222222222"
	if _, err := controller.Services.ClientUpdater.UpdateClient(ctx, clientID, controllerclients.ClientPatch{VLESSUUID: &uuid}); err != nil {
		t.Fatal(err)
	}
	// A changed complete Binding must remain current after restoration.
	binding.InboundIDs = []string{"draft-compile-inbound", "current-only-inbound"}
	if _, err := clients.UpsertBinding(ctx, binding); err != nil {
		t.Fatal(err)
	}
	currentDocument := draftCompileDocument()
	extra := currentDocument.Inbounds[0]
	extra.ID, extra.Tag, extra.Port = "current-only-inbound", "current-only-inbound", 12003
	currentDocument.Inbounds = append(currentDocument.Inbounds, extra)
	current := patchDraftThroughRouter(t, router, nodeID, currentDocument)
	// Explicit non-empty A/B, contribution and ledger inputs are retained.
	seedRestoreTraffic(t, db, nodeID, clientID)
	before := clientDeleteDatabaseSnapshot(t, db, true)
	list := httptest.NewRecorder()
	router.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID+"/revisions", nil))
	var listed struct {
		OK   bool                         `json:"ok"`
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if list.Code != 200 || !listed.OK || len(listed.Data) != 2 {
		t.Fatal("real history list missing")
	}
	for _, summary := range listed.Data {
		if len(summary) != 4 || summary["revision_id"] == nil || summary["node_id"] == nil || summary["draft_version"] == nil || summary["created_at"] == nil {
			t.Fatal("list must expose exactly safe four fields")
		}
	}
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("listing changed persistence")
	}
	restore := func(id, target string, want int) controllerdrafts.Draft {
		t.Helper()
		body, _ := json.Marshal(httpdrafts.ResetDraftRequest{RevisionID: id})
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/nodes/"+target+"/draft/restore", strings.NewReader(string(body))))
		if recorder.Code != want {
			t.Fatalf("restore status = %d, want %d", recorder.Code, want)
		}
		var envelope struct {
			OK   bool                   `json:"ok"`
			Data controllerdrafts.Draft `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.OK != (want == 200) {
			t.Fatal("restore envelope disagrees with save result")
		}
		return envelope.Data
	}
	_, missingErr := controller.Services.DraftResetter.ResetDraftToRevision(ctx, nodeID, "missing")
	if !errors.Is(missingErr, sql.ErrNoRows) || !errors.Is(missingErr, derrors.ErrNotFound) {
		t.Fatal("missing must preserve cause")
	}
	restore("missing", nodeID, 404)
	restore(first.RevisionID, "wrong-node", 409)
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("missing/wrong Node wrote state")
	}
	// Actual SQLite save failure through the production service and HTTP.
	if _, err := db.Exec(`CREATE TRIGGER restore_save_failure BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'local restore save failure'); END`); err != nil {
		t.Fatal(err)
	}
	got, err := controller.Services.DraftResetter.ResetDraftToRevision(ctx, nodeID, first.RevisionID)
	var domain *derrors.DomainError
	if !errors.As(err, &domain) || domain.Code != storedrafts.CodeDraftRepoSaveFailed || errors.Unwrap(domain) == nil || !reflect.DeepEqual(got, controllerdrafts.Draft{}) {
		t.Fatal("actual SQL failure must preserve original code/cause and zero Draft")
	}
	restore(first.RevisionID, nodeID, 500)
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("failed save changed persistence")
	}
	if _, err := db.Exec(`DROP TRIGGER restore_save_failure`); err != nil {
		t.Fatal(err)
	}
	saved := restore(first.RevisionID, nodeID, 200)
	if saved.Version != current.Version+1 || !reflect.DeepEqual(saved.Document, firstDraft.Document) || saved.LastAppliedRevision != first.RevisionID || !saved.CreatedAt.Equal(current.CreatedAt) || saved.UpdatedAt.Before(current.UpdatedAt) {
		t.Fatal("restore did not save new version with current metadata and historical Document")
	}
	after := clientDeleteDatabaseSnapshot(t, db, true)
	delete(before, "node_drafts")
	delete(after, "node_drafts")
	if !reflect.DeepEqual(before, after) {
		t.Fatal("restore changed history/identity/Binding/traffic/Task or other state")
	}
	// Original compiler rejects current Binding missing from the old Document.
	if _, err := preview.CompileFrozen(ctx, nodeID); err == nil {
		t.Fatal("missing current inbound must remain a real compile failure")
	}
	// Explicitly update only the test's input Binding, then compile current auth.
	binding.InboundIDs = []string{"draft-compile-inbound"}
	if _, err := clients.UpsertBinding(ctx, binding); err != nil {
		t.Fatal(err)
	}
	frozen, err := preview.CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if frozen.Clients[0].VLESSUUID != uuid || !strings.Contains(string(frozen.Compiled.JSON), uuid) || strings.Contains(string(frozen.Compiled.JSON), first.Frozen.Clients[0].VLESSUUID) {
		t.Fatal("new compile must use current authentication")
	}
	// Original Prepare consumes restored saved inputs and creates a fresh revision.
	plan, err := controller.deployment.PrepareDeployment(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := revisions.GetRevision(ctx, plan.Manifest.RevisionID)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.RevisionID == first.RevisionID || prepared.RevisionID == second.RevisionID || !reflect.DeepEqual(prepared.Frozen.Draft, saved) || prepared.Frozen.Clients[0].VLESSUUID != uuid {
		t.Fatal("original Prepare did not freeze new saved Document/current identity")
	}
	// Preserve the full real final JSON and change only its managed credential.
	var config map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(frozen.Compiled.JSON)))
	decoder.UseNumber()
	if err := decoder.Decode(&config); err != nil {
		t.Fatal(err)
	}
	for _, value := range config["inbounds"].([]any) {
		inbound := value.(map[string]any)
		if inbound["tag"] == "draft-compile-inbound" {
			users := inbound["settings"].(map[string]any)["clients"].([]any)
			users[0].(map[string]any)["id"] = "33333333-3333-4333-8333-333333333333"
		}
	}
	patch, err := json.Marshal(map[string]any{"inbounds": config["inbounds"]})
	if err != nil {
		t.Fatal(err)
	}
	conflict := draftCompileDocument()
	conflict.RawPatch.Value = patch
	patchDraftThroughRouter(t, router, nodeID, conflict)
	if _, err := preview.CompileFrozen(ctx, nodeID); !errors.Is(err, compiler.ErrApplyRawPatch) {
		t.Fatal("managed authentication conflict must keep original raw patch error")
	}
	profileDocument := draftCompileDocument()
	profileDocument.Inbounds[0].ProfileRefs = []ir.ProfileRef{{ProfileID: "missing-profile"}}
	patchDraftThroughRouter(t, router, nodeID, profileDocument)
	if _, err := preview.CompileFrozen(ctx, nodeID); err == nil {
		t.Fatal("missing Profile must remain a real compile failure")
	}
	saved = restore(first.RevisionID, nodeID, 200)
	// A historical target with no Draft uses the existing F02 initialization/save.
	missingDraftHistory := first
	missingDraftHistory.RevisionID = "restore-without-current-draft"
	missingDraftHistory.Frozen.Draft.NodeID = "history-only-node"
	missingDraftHistory.Frozen.Compiled.NodeID = "history-only-node"
	if _, err := revisions.CreateRevision(ctx, missingDraftHistory); err != nil {
		t.Fatal(err)
	}
	initialized := restore(missingDraftHistory.RevisionID, "history-only-node", 200)
	if initialized.Version != 2 || initialized.LastAppliedRevision != "" || !reflect.DeepEqual(initialized.Document, firstDraft.Document) {
		t.Fatal("missing Draft must initialize through F02 and save version 2")
	}
	var seq int
	var schema, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&seq, &schema, &path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	readback, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(readback, saved) {
		t.Fatal("restored Draft did not survive same DB reopen", err)
	}
	t.Log("PASS: real HTTP list/restore, SQL failure/missing/wrong Node no write, four groups/new saved version/reopen; current identity/Binding/traffic/history/Task preserved; original Compile/Prepare consumed current auth and new revision. No Node Apply/SSH success claim.")
}

func seedRestoreTraffic(t *testing.T, db *sql.DB, nodeID, clientID string) {
	t.Helper()
	_, err := storetraffic.NewContributionRepository(db).IngestClientContributions(context.Background(), contracttraffic.TrafficContributionSnapshot{NodeID: nodeID, Source: "persisted_node_counters", Clients: []contracttraffic.DirectionalTrafficObservation{{ScopeID: clientID, UplinkTotal: 700, DownlinkTotal: 900, UpdatedAt: time.Date(2026, 10, 4, 0, 0, 0, 123456789, time.UTC)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO client_quota_policies (client_id,quota_bytes,enabled,expires_at) VALUES (?,100000,1,NULL)`, clientID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO node_quota_policies (node_id,quota_bytes,mode) VALUES (?,100000,'sum_in_out')`, nodeID); err != nil {
		t.Fatal(err)
	}
}
