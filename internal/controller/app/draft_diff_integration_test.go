package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

// The applied baseline is prepared through production F06/F08 and the applied
// repository. This test proves the read path, not Node Apply or SSH.
func TestDraftDiffThroughProductionControllerIsReadOnly(t *testing.T) {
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
		Name: "diff-production-fixture", Type: controllercredentials.CredentialKindPassword, Username: "fixture", Secret: []byte("local-test-fixture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, controllernodes.CreateNodeInput{
		Alias: "diff-production-node", Host: "127.0.0.1", Port: 9, Credential: credential.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	nodeID := node.ID
	const clientID = "diff-production-client"
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{
		ID: clientID, Name: "Diff client", Email: "diff@example.test",
		VLESSUUID:            "11111111-1111-4111-8111-111111111111",
		HY2Auth:              "synthetic-hy2-fixture",
		XrayUserStatIdentity: "diff-production-stat",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(controller.Services)
	patchDraftThroughRouter(t, router, nodeID, draftCompileDocument())
	frozen, err := controllerdrafts.NewPreviewService(tx, revisions, clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := controllerdrafts.NewRevisionService(revisions).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatal(err)
	}
	if err := revisions.SetAppliedRevision(ctx, nodeID, baseline.RevisionID); err != nil {
		t.Fatal(err)
	}
	read := func(id string, wantStatus int) map[string]any {
		t.Helper()
		before := clientDeleteDatabaseSnapshot(t, db, true)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+id+"/draft/diff", nil))
		if recorder.Code != wantStatus {
			t.Fatalf("diff status = %d, want %d", recorder.Code, wantStatus)
		}
		if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
			t.Fatal("Diff changed persisted Controller state")
		}
		decoder := json.NewDecoder(strings.NewReader(recorder.Body.String()))
		decoder.UseNumber()
		var envelope map[string]any
		if err := decoder.Decode(&envelope); err != nil {
			t.Fatal(err)
		}
		if wantStatus != http.StatusOK {
			if envelope["ok"] != false {
				t.Fatal("failed Diff returned a success envelope")
			}
			return nil
		}
		if envelope["ok"] != true {
			t.Fatal("successful Diff returned an error envelope")
		}
		return envelope["data"].(map[string]any)
	}
	unchanged := read(nodeID, http.StatusOK)
	if unchanged["status"] != "compared" || unchanged["changed"] != false || len(unchanged["business_changes"].([]any)) != 0 || len(unchanged["json_changes"].([]any)) != 0 {
		t.Fatal("same saved inputs must compare with no changes")
	}
	updatedUUID := "22222222-2222-4222-8222-222222222222"
	if _, err := controller.Services.ClientUpdater.UpdateClient(ctx, clientID, controllerclients.ClientPatch{VLESSUUID: &updatedUUID}); err != nil {
		t.Fatal(err)
	}
	changed := read(nodeID, http.StatusOK)
	if changed["changed"] != true || len(changed["business_changes"].([]any)) == 0 || len(changed["json_changes"].([]any)) == 0 {
		t.Fatal("identity-only update must produce both business and final JSON changes")
	}
	current := changed["current"].(map[string]any)
	applied := changed["applied"].(map[string]any)
	if current["draft_version"] != json.Number("2") || applied["draft_version"] != json.Number("2") || applied["revision_id"] != baseline.RevisionID {
		t.Fatal("Diff lost same-version identity change or immutable applied provenance")
	}
	historical, err := revisions.GetRevision(ctx, baseline.RevisionID)
	if err != nil {
		t.Fatal(err)
	}
	if historical.Frozen.Clients[0].VLESSUUID != frozen.Clients[0].VLESSUUID || string(historical.Frozen.Compiled.JSON) != string(frozen.Compiled.JSON) {
		t.Fatal("Diff replaced historical credentials or compiled JSON with current inputs")
	}
	read("diff-missing-draft", http.StatusNotFound)
	invalid := draftCompileDocument()
	invalid.RawPatch = controllerdrafts.RawPatch{Present: true, Value: json.RawMessage("null")}
	patchDraftThroughRouter(t, router, nodeID, invalid)
	read(nodeID, http.StatusInternalServerError)
}
