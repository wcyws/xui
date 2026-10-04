package app

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
)

// The applied baseline is prepared through the existing revision repository;
// PM's executable/browser/real Core proof separately verifies explicit Push.
func TestClientUnassignProductionPersistenceAndCompiler(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	built, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = built.connectionManager.Close() })
	credential, err := built.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name: "binding-unassign-fixture", Type: domaincredentials.CredentialKindPassword, Username: "fixture", Secret: []byte("local-test-fixture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var nodeIDs []string
	for _, alias := range []string{"unassign-target-node", "unassign-retained-node"} {
		node, err := built.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: alias, Host: "127.0.0.1", Port: 9, Credential: credential.ID})
		if err != nil {
			t.Fatal(err)
		}
		nodeIDs = append(nodeIDs, node.ID)
	}
	router := httpapi.BuildRouter(built.Services)
	target := bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"unassign-client","name":"Target","email":"target@example.test","vless_uuid":"11111111-1111-4111-8111-111111111111","hy2_auth":"unassign-fixture-auth","xray_user_stat_identity":"unassign-stat"}`)
	other := bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"unassign-other","name":"Other","email":"other@example.test","vless_uuid":"33333333-3333-4333-8333-333333333333","hy2_auth":"other-fixture-auth","xray_user_stat_identity":"other-stat"}`)
	for _, nodeID := range nodeIDs {
		patchDraftThroughRouter(t, router, nodeID, draftCompileDocument())
		bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/unassign-client/assign", `{"node_id":"`+nodeID+`","inbound_ids":["draft-compile-inbound"],"enabled":true}`)
	}
	bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/unassign-other/assign", `{"node_id":"`+nodeIDs[0]+`","inbound_ids":["draft-compile-inbound"],"enabled":true}`)
	tx := storecore.NewTransactor(db)
	clientRepo := storeclients.NewRepository(db, tx)
	draftRepo := storedrafts.NewRepository(db, tx)
	frozen, err := domaindrafts.NewPreviewService(tx, draftRepo, clientRepo).CompileFrozen(ctx, nodeIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	revision, err := domaindrafts.NewRevisionService(draftRepo).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatal(err)
	}
	if err := draftRepo.SetAppliedRevision(ctx, nodeIDs[0], revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	ledger := storetraffic.NewContributionRepository(db)
	for _, nodeID := range nodeIDs {
		if _, err := ledger.IngestClientContributions(ctx, contracttraffic.TrafficContributionSnapshot{NodeID: nodeID, Source: "persisted_node_counters", Clients: []contracttraffic.DirectionalTrafficObservation{{ScopeID: target.ID, UplinkTotal: 700, DownlinkTotal: 900, UpdatedAt: time.Date(2026, 10, 4, 0, 0, 0, 123456789, time.UTC)}}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO client_quota_policies (client_id, quota_bytes, enabled, expires_at) VALUES ('unassign-client', 100000, 1, NULL)`); err != nil {
		t.Fatal(err)
	}
	before := clientDeleteDatabaseSnapshot(t, db, true)
	path := "/api/v1/clients/unassign-client/bindings/" + nodeIDs[0]
	assertBindingHTTPError(t, router, http.MethodDelete, "/api/v1/clients/unassign-client/bindings/missing-node", "", http.StatusNotFound, "NOT_FOUND")
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("wrong composite target changed state")
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_binding_unassign BEFORE DELETE ON node_client_bindings WHEN OLD.client_id = 'unassign-client' BEGIN SELECT RAISE(ABORT, 'binding unassign fixture rejection'); END`); err != nil {
		t.Fatal(err)
	}
	assertBindingHTTPError(t, router, http.MethodDelete, path, "", http.StatusInternalServerError, "INTERNAL_ERROR")
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("failed production unassign changed state")
	}
	if _, err := db.Exec("DROP TRIGGER reject_binding_unassign"); err != nil {
		t.Fatal(err)
	}
	deleted := bindingRequest[clientDeleteHTTPResponse](t, router, http.MethodDelete, path+"?client_id=unassign-other", "")
	if deleted.ClientID != target.ID || !reflect.DeepEqual(deleted.AffectedNodeIDs, []string{nodeIDs[0]}) {
		t.Fatal("unassign report must identify only the committed composite key")
	}
	for _, original := range []clientHTTPResponse{target, other} {
		if got := bindingRequest[clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients/"+original.ID, ""); !reflect.DeepEqual(got, original) {
			t.Fatal("unassign changed a global identity")
		}
	}
	assertBindingHTTPError(t, router, http.MethodDelete, path, "", http.StatusNotFound, "NOT_FOUND")
	expected := make(map[string][]string, len(before))
	for table, contents := range before {
		expected[table] = contents
	}
	expected["node_client_bindings"] = nil
	for _, row := range before["node_client_bindings"] {
		if !strings.Contains(row, `"`+nodeIDs[0]+`"`) || !strings.Contains(row, `"unassign-client"`) {
			expected["node_client_bindings"] = append(expected["node_client_bindings"], row)
		}
	}
	if len(expected["node_client_bindings"]) != len(before["node_client_bindings"])-1 || !reflect.DeepEqual(expected, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("unassign must change exactly one binding and preserve all other tables and rows")
	}
	for i, nodeID := range nodeIDs {
		status, compiled, apiErr := postDraftCompileThroughRouter(t, router, nodeID)
		want := "unassign-other"
		if i == 1 {
			want = target.ID
		}
		if status != http.StatusOK || apiErr != nil || len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != want {
			t.Fatal("original compiler must exclude only the target-node relationship")
		}
	}
	var dbPath string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&dbPath); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	deps.DB = reopened
	restarted, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = restarted.connectionManager.Close() })
	router = httpapi.BuildRouter(restarted.Services)
	view := bindingRequest[domaindrafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+nodeIDs[0]+"/draft", "")
	if len(view.NodeClients) != 1 || view.NodeClients[0].ClientID != other.ID || !reflect.DeepEqual(expected, clientDeleteDatabaseSnapshot(t, reopened, true)) {
		t.Fatal("same-database restart did not preserve the exact unassign result")
	}
	t.Log("production exact unassign, real SQL failure, all-table preservation, original two-node compiler and same-DB reopen passed")
}
