package app

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func TestNodeDeleteProductionCompositionAbortGuardAndReopen(t *testing.T) {
	deps, db, c, ids := inboundCopyFixture(t)
	if _, ok := c.Services.NodeDeleter.(*nodes.NodeDeleter); !ok {
		t.Fatal("missing real domain composition")
	}
	router := httpapi.BuildRouter(c.Services)
	request := func(id string, status int, code string) map[string]any {
		t.Helper()
		r := httptest.NewRecorder()
		router.ServeHTTP(r, httptest.NewRequest("DELETE", "/api/v1/nodes/"+id, nil))
		if r.Code != status || code != "" && !strings.Contains(r.Body.String(), code) {
			t.Fatal(r.Code, r.Body.String())
		}
		var wire map[string]any
		if err := json.Unmarshal(r.Body.Bytes(), &wire); err != nil {
			t.Fatal(err)
		}
		if status != 200 && wire["data"] != nil {
			t.Fatal("failure leaked data")
		}
		return wire
	}
	if _, err := db.Exec(`INSERT INTO node_quota_policies (node_id,quota_bytes,mode) VALUES (?, 0, 'sum_in_out')`, ids[1]); err != nil {
		t.Fatal(err)
	}
	request(ids[1], 409, "CONFLICT")
	before := cloneNodeDraftPolicyRows(t, db)
	if _, err := db.Exec(`CREATE TRIGGER delete_abort AFTER DELETE ON nodes BEGIN UPDATE nodes SET alias='partial'; SELECT RAISE(ABORT,'non-FK AFTER DELETE'); END`); err != nil {
		t.Fatal(err)
	}
	request(ids[0], 500, "INTERNAL_ERROR")
	if !reflect.DeepEqual(before, cloneNodeDraftPolicyRows(t, db)) {
		t.Fatal("partial DELETE transaction")
	}
	if _, err := db.Exec(`DROP TRIGGER delete_abort`); err != nil {
		t.Fatal(err)
	}
	wire := request(ids[0], 200, "")
	data, ok := wire["data"].(map[string]any)
	if !ok || len(data) != 1 || data["id"] != ids[0] {
		t.Fatal(wire)
	}
	request(ids[0], 404, "NOT_FOUND")
	// A new composition uses the same caller DB and key; no private writer/cache.
	reopened, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(reopened.Services)
	request(ids[0], 404, "NOT_FOUND")
	request(ids[1], 409, "CONFLICT")
}
