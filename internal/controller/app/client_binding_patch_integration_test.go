package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
)

func TestBindingPatchProductionRouterCurrentReadRollbackAndCompile(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	credential, err := c.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{Name: "patch-test", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("test")})
	if err != nil {
		t.Fatal(err)
	}
	node, err := c.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: "patch-node", Host: "127.0.0.1", Port: 22, Credential: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Services.ClientCreator.CreateClient(ctx, domainclients.GlobalClient{ID: "patch-client", Name: "Patch", Email: "display@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "patch-auth", XrayUserStatIdentity: "patch-stat"})
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(c.Services)
	patchDraftThroughRouter(t, router, node.ID, draftCompileDocument())
	initial, err := c.Services.ClientAssigner.AssignClientToNode(ctx, domainclients.NodeClientBinding{NodeID: node.ID, ClientID: "patch-client", InboundIDs: []string{"retired", "draft-compile-inbound", "draft-compile-inbound"}, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	status, _, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	if status == 200 || apiErr == nil {
		t.Fatal("enabled retired reference must fail original compile")
	}
	path := "/api/v1/nodes/" + node.ID + "/clients/patch-client"
	disabled := bindingRequest[bindingHTTPResponse](t, router, http.MethodPatch, path, `{"enabled":false}`)
	if disabled.Enabled || !reflect.DeepEqual(disabled.InboundIDs, initial.InboundIDs) || !disabled.CreatedAt.Equal(initial.CreatedAt) {
		t.Fatalf("disabled=%#v initial=%#v", disabled, initial)
	}
	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || len(compiled.ClientIdentities) != 0 {
		t.Fatalf("disabled compile: %d %#v %#v", status, apiErr, compiled)
	}
	repaired := bindingRequest[bindingHTTPResponse](t, router, http.MethodPatch, path, `{"inbound_ids":["draft-compile-inbound","draft-compile-inbound"]}`)
	if repaired.Enabled || !repaired.CreatedAt.Equal(initial.CreatedAt) {
		t.Fatalf("repair=%#v", repaired)
	}
	enabled := bindingRequest[bindingHTTPResponse](t, router, http.MethodPatch, path, `{"enabled":true}`)
	if !enabled.Enabled || !reflect.DeepEqual(enabled.InboundIDs, repaired.InboundIDs) {
		t.Fatalf("enabled=%#v", enabled)
	}
	status, compiled, apiErr = postDraftCompileThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || len(compiled.ClientIdentities) != 1 {
		t.Fatalf("enabled compile: %d %#v %#v", status, apiErr, compiled)
	}
	if _, err := db.Exec(`CREATE TRIGGER binding_patch_fault AFTER UPDATE ON node_client_bindings BEGIN UPDATE clients SET name='must rollback'; SELECT RAISE(ABORT,'binding_patch_fault'); END`); err != nil {
		t.Fatal(err)
	}
	before := bindingPatchDBSnapshot(t, db)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{"enabled":false}`)))
	if w.Code != 500 || strings.Contains(w.Body.String(), `"data"`) {
		t.Fatalf("fault: %d %s", w.Code, w.Body.String())
	}
	if after := bindingPatchDBSnapshot(t, db); after != before {
		t.Fatal("AFTER UPDATE failure left partial database changes")
	}
	if _, err := db.Exec("DROP TRIGGER binding_patch_fault"); err != nil {
		t.Fatal(err)
	}
	empty := bindingRequest[bindingHTTPResponse](t, router, http.MethodPatch, path, `{"inbound_ids":[]}`)
	if !empty.Enabled || empty.InboundIDs == nil || len(empty.InboundIDs) != 0 {
		t.Fatalf("empty=%#v", empty)
	}
	read, err := storeclients.NewRepository(db, nil).GetBinding(ctx, node.ID, "patch-client")
	if err != nil || !reflect.DeepEqual(read, empty.domain()) {
		t.Fatalf("readback=%#v %v", read, err)
	}
	before = bindingPatchDBSnapshot(t, db)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/"+node.ID+"/clients/missing", strings.NewReader(`{"enabled":true}`)))
	if w.Code != 404 || bindingPatchDBSnapshot(t, db) != before {
		t.Fatalf("missing created state: %d %s", w.Code, w.Body.String())
	}
}

// Includes all tables, schema, columns, values and BLOB bytes for real rollback.
func bindingPatchDBSnapshot(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name")
	if err != nil {
		t.Fatal(err)
	}
	var schema [][]any
	var tables []string
	for rows.Next() {
		var kind, name, table string
		var statement sql.NullString
		if err := rows.Scan(&kind, &name, &table, &statement); err != nil {
			t.Fatal(err)
		}
		schema = append(schema, []any{kind, name, table, statement})
		if kind == "table" {
			tables = append(tables, name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	data := map[string]any{"schema": schema}
	for _, table := range tables {
		r, err := db.Query(`SELECT * FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`)
		if err != nil {
			t.Fatal(err)
		}
		cols, err := r.Columns()
		if err != nil {
			t.Fatal(err)
		}
		var values []string
		for r.Next() {
			v := make([]any, len(cols))
			ptr := make([]any, len(cols))
			for i := range v {
				ptr[i] = &v[i]
			}
			if err := r.Scan(ptr...); err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			values = append(values, string(b))
		}
		if err := r.Err(); err != nil {
			t.Fatal(err)
		}
		r.Close()
		sort.Strings(values)
		data[table] = []any{cols, values}
	}
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
