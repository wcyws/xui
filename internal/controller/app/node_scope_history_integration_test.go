package app

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

func TestNodeScopeHistoryProductionRead(t *testing.T) {
	deps, db, c, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(c.Services)
	at := time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)
	q := url.Values{"scope": {"client"}, "from": {at.Format(time.RFC3339Nano)}, "to": {at.Add(time.Second).Format(time.RFC3339Nano)}, "limit": {"1"}}
	read := func(id, endpoint string, status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+id+"/"+endpoint+"?"+q.Encode(), nil))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["request_id"] == "" {
			t.Fatal(body)
		}
		if status != 200 {
			if body["data"] != nil || strings.Contains(w.Body.String(), "private") {
				t.Fatal(body)
			}
			return body
		}
		return body["data"].(map[string]any)
	}
	get := func(status int) map[string]any { return read(ids[0], "scope-history", status) }
	if len(get(200)["items"].([]any)) != 0 {
		t.Fatal("uncollected must be empty")
	}
	read("missing", "scope-history", 404)
	raw := []byte(`{"type":"response","request_id":"original","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":1,"error":null},"xray":{"value":{},"duration_ns":1,"error":null},"running_config":{"value":null,"duration_ns":1,"error":null},"certificates":{"value":[],"duration_ns":1,"error":null},"traffic":{"value":{"node_id":"NODE","source":"persisted_node_counters","node":null,"clients":[{"scope_id":"historical-id","uplink_total":9007199254741329,"downlink_total":0,"cycle_usage":3,"updated_at":"2021-01-01T08:00:00+08:00"}],"inbounds":[],"outbounds":null},"duration_ns":1,"error":null}}}`)
	raw = []byte(strings.ReplaceAll(string(raw), "NODE", ids[0]))
	repo := snapshots.NewRepository(db, nil)
	appendRaw := func(b []byte, d time.Duration) {
		t.Helper()
		if err := repo.InsertTrafficSample(context.Background(), telemetry.SavedNodeObservation{NodeID: ids[0], ReceivedAt: at.Add(d), Raw: b}); err != nil {
			t.Fatal(err)
		}
	}
	appendRaw(raw, 0)
	appendRaw(raw, 100*time.Millisecond)
	first := get(200)
	i := first["items"].([]any)[0].(map[string]any)
	row := i["rows"].([]any)[0].(map[string]any)
	if row["uplink_total"] != "9007199254741329" || row["downlink_total"] != "0" || row["updated_at"] != "2021-01-01T00:00:00Z" || row["scope_id"] != "historical-id" {
		t.Fatal(row)
	}
	cursor := first["next_cursor"].(string)
	q.Set("cursor", cursor)
	appendRaw(raw, 50*time.Millisecond)
	last := get(200)
	if last["next_cursor"] != nil || last["items"].([]any)[0].(map[string]any)["sample_id"] != "2" {
		t.Fatal(last)
	}
	// Cursor cannot cross scope, Node, range, or the v1/v2 endpoints.
	q.Set("scope", "inbound")
	get(400)
	q.Set("scope", "client")
	read(ids[1], "scope-history", 400)
	read(ids[0], "traffic-history", 400)
	q.Set("resource", "system")
	read(ids[0], "resource-history", 400)
	q.Del("cursor")
	q.Set("limit", "500")
	all := get(200)
	if len(all["items"].([]any)) != 3 {
		t.Fatal(all)
	}
	q.Set("to", at.Add(50*time.Millisecond).Format(time.RFC3339Nano))
	if len(get(200)["items"].([]any)) != 1 {
		t.Fatal("right boundary included")
	}
	q.Set("to", at.Add(time.Second).Format(time.RFC3339Nano))
	for _, scope := range []string{"inbound", "outbound"} {
		q.Set("scope", scope)
		item := get(200)["items"].([]any)[0].(map[string]any)
		if scope == "inbound" {
			if item["state"] != "available" || len(item["rows"].([]any)) != 0 {
				t.Fatal(item)
			}
		} else if item["state"] != "scope_unavailable" || item["rows"] != nil {
			t.Fatal(item)
		}
	}
	q.Set("scope", "client")
	var before, after int
	db.QueryRow(`SELECT total_changes()`).Scan(&before)
	get(200)
	db.QueryRow(`SELECT total_changes()`).Scan(&after)
	if before != after {
		t.Fatal("GET wrote")
	}
	db.Exec(`ALTER TABLE node_traffic_history RENAME TO private_history`)
	get(500)
	db.Exec(`ALTER TABLE private_history RENAME TO node_traffic_history`)
	get(200)
	rebuilt, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(rebuilt.Services)
	if !reflect.DeepEqual(all["items"], get(200)["items"]) {
		t.Fatal("rebuild changed rows")
	}
	for _, bad := range [][]byte{[]byte("private broken raw"), []byte(strings.Replace(string(raw), ids[0], "wrong-target", 1))} {
		db.Exec(`UPDATE node_traffic_history SET raw=? WHERE sample_id=1`, bad)
		get(500)
	}
	db.Exec(`UPDATE node_traffic_history SET raw=? WHERE sample_id=1`, raw)
	get(200)
	for _, bad := range []string{"", "clients", "node"} {
		q.Set("scope", bad)
		get(400)
	}
	q.Set("scope", "client")
	q["scope"] = []string{"client", "inbound"}
	get(400)
	q.Set("scope", "client")
	q.Set("cursor", "bad")
	read("missing", "scope-history", 400)
	q.Del("cursor")
	missing := rebuilt.Services
	missing.NodeScopeHistoryReader = nil
	router = httpapi.BuildRouter(missing)
	get(503)
}
