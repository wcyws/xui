package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
)

func TestClientDeleteProductionPersistenceAndCompiler(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	built, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = built.connectionManager.Close() })
	credential, err := built.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name: "client-delete-fixture", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("local-test-fixture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var nodeIDs []string
	for _, alias := range []string{"client-delete-enabled", "client-delete-disabled"} {
		node, err := built.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: alias, Host: "127.0.0.1", Port: 22, Credential: credential.ID})
		if err != nil {
			t.Fatal(err)
		}
		nodeIDs = append(nodeIDs, node.ID)
	}
	router := httpapi.BuildRouter(built.Services)
	bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"delete-target","name":"Target","email":"target@example.test","vless_uuid":"11111111-1111-4111-8111-111111111111","hy2_auth":"target-fixture-auth","xray_user_stat_identity":"delete-target-stat"}`)
	other := bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"delete-other","name":"Other","email":"other@example.test","vless_uuid":"33333333-3333-4333-8333-333333333333","hy2_auth":"other-fixture-auth","xray_user_stat_identity":"delete-other-stat"}`)
	for i, nodeID := range nodeIDs {
		patchDraftThroughRouter(t, router, nodeID, draftCompileDocument())
		enabled := "true"
		if i == 1 {
			enabled = "false"
		}
		bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/delete-target/assign", `{"node_id":"`+nodeID+`","inbound_ids":["draft-compile-inbound"],"enabled":`+enabled+`}`)
	}
	otherBinding := bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/delete-other/assign", `{"node_id":"`+nodeIDs[0]+`","inbound_ids":["draft-compile-inbound"],"enabled":true}`)
	ledger := storetraffic.NewContributionRepository(db)
	for _, nodeID := range nodeIDs {
		if _, err := ledger.IngestClientContributions(ctx, contracttraffic.TrafficContributionSnapshot{NodeID: nodeID, Source: "persisted_node_counters", Clients: []contracttraffic.DirectionalTrafficObservation{{ScopeID: "delete-target", UplinkTotal: 700, DownlinkTotal: 900, UpdatedAt: time.Date(2026, 10, 4, 0, 0, 0, 123456789, time.UTC)}}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO client_quota_policies (client_id, quota_bytes, enabled, expires_at) VALUES ('delete-target', 100000, 1, NULL)`); err != nil {
		t.Fatal(err)
	}
	status, beforeCompiled, apiErr := postDraftCompileThroughRouter(t, router, nodeIDs[0])
	if status != http.StatusOK || apiErr != nil || len(beforeCompiled.ClientIdentities) != 2 {
		t.Fatal("original compiler must consume both actual persisted identities")
	}
	before := clientDeleteDatabaseSnapshot(t, db, true)
	// Reject the identity DELETE after the binding DELETE has run. The real
	// database failure must preserve both tables, not merely produce an error.
	if _, err := db.Exec(`CREATE TRIGGER reject_client_delete BEFORE DELETE ON clients WHEN OLD.id = 'delete-target' BEGIN SELECT RAISE(ABORT, 'client delete fixture rejection'); END`); err != nil {
		t.Fatal(err)
	}
	assertBindingHTTPError(t, router, http.MethodDelete, "/api/v1/clients/delete-target", "", http.StatusInternalServerError, "INTERNAL_ERROR")
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("failed production DELETE partially changed persisted state")
	}
	if _, err := db.Exec("DROP TRIGGER reject_client_delete"); err != nil {
		t.Fatal(err)
	}
	unchanged := clientDeleteDatabaseSnapshot(t, db, false)
	deleted := bindingRequest[clientDeleteHTTPResponse](t, router, http.MethodDelete, "/api/v1/clients/delete-target?client_id=delete-other", "")
	wantNodes := append([]string(nil), nodeIDs...)
	sort.Strings(wantNodes)
	if deleted.ClientID != "delete-target" || !reflect.DeepEqual(deleted.AffectedNodeIDs, wantNodes) {
		t.Fatal("DELETE must report its exact path target and all actual bindings including disabled")
	}
	assertBindingHTTPError(t, router, http.MethodGet, "/api/v1/clients/delete-target", "", http.StatusNotFound, "NOT_FOUND")
	assertBindingHTTPError(t, router, http.MethodDelete, "/api/v1/clients/delete-target", "", http.StatusNotFound, "NOT_FOUND")
	listed := bindingRequest[[]clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients", "")
	if len(listed) != 1 || !reflect.DeepEqual(listed[0], other) {
		t.Fatal("global list did not reflect target deletion or changed another identity")
	}
	var remaining int
	if err := db.QueryRow("SELECT COUNT(*) FROM node_client_bindings WHERE client_id = 'delete-target'").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatal("all target bindings must be removed")
	}
	view := bindingRequest[domaindrafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+nodeIDs[0]+"/draft", "")
	if len(view.NodeClients) != 1 || view.NodeClients[0].ClientID != "delete-other" || !reflect.DeepEqual(view.NodeClients[0].Binding, otherBinding.domain()) {
		t.Fatal("original Draft view must retain the other binding")
	}
	if !reflect.DeepEqual(unchanged, clientDeleteDatabaseSnapshot(t, db, false)) {
		t.Fatal("DELETE changed Draft, policies, usage/history/watermarks or other controller state")
	}
	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, nodeIDs[0])
	if status != http.StatusOK || apiErr != nil || len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != "delete-other" || strings.Contains(string(compiled.JSON), "11111111-1111-4111-8111-111111111111") {
		t.Fatal("original compiler must stop consuming the deleted identity and retain the other")
	}
	var path string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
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
	assertBindingHTTPError(t, router, http.MethodGet, "/api/v1/clients/delete-target", "", http.StatusNotFound, "NOT_FOUND")
	if !reflect.DeepEqual(unchanged, clientDeleteDatabaseSnapshot(t, reopened, false)) {
		t.Fatal("same-database restart changed retained state")
	}
	t.Log("production DELETE/Get/List/reopen, disabled-node scope, actual SQL rollback, retained history and original compiler consumption passed")
}

type clientDeleteHTTPResponse struct {
	ClientID        string   `json:"client_id"`
	AffectedNodeIDs []string `json:"affected_node_ids"`
}

// Capture existing table contents through the actual DB. Only the two tables
// owned by the delete operation are excluded from the preservation assertion.
func clientDeleteDatabaseSnapshot(t *testing.T, db *sql.DB, includeClients bool) map[string][]string {
	t.Helper()
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		if includeClients || (name != "clients" && name != "node_client_bindings") {
			tables = append(tables, name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	snapshot := make(map[string][]string, len(tables))
	for _, table := range tables {
		rows, err := db.Query(`SELECT * FROM "` + table + `"`)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		contents := make([]string, 0)
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(values)
			if err != nil {
				t.Fatal(err)
			}
			contents = append(contents, string(encoded))
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		sort.Strings(contents)
		snapshot[table] = contents
	}
	return snapshot
}
