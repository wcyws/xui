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

	domain "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi"
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

func TestNodeTrafficHistoryProductionRouterReadAndRecovery(t *testing.T) {
	deps, db, c, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(c.Services)
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	q := url.Values{"from": {at.Format(time.RFC3339Nano)}, "to": {at.Add(time.Second).Format(time.RFC3339Nano)}, "limit": {"1"}}
	read := func(id string, q url.Values, status int) domain.NodeTrafficHistory {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+url.PathEscape(id)+"/traffic-history?"+q.Encode(), nil))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		var wire struct {
			Data domain.NodeTrafficHistory `json:"data"`
		}
		json.Unmarshal(w.Body.Bytes(), &wire)
		if status != 200 && strings.Contains(w.Body.String(), "private") {
			t.Fatal("raw error leak")
		}
		return wire.Data
	}
	read(ids[0], q, 200)
	read("missing", q, 404)
	repo := snapshots.NewRepository(db, nil)
	raw := func(value, errorText string) []byte {
		return []byte(`{"type":"response","request_id":"same-original","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":1,"error":null},"xray":{"value":{},"duration_ns":2,"error":null},"running_config":{"value":null,"duration_ns":3,"error":null},"traffic":{"value":` + value + `,"duration_ns":4,"error":` + errorText + `},"certificates":{"value":[],"duration_ns":5,"error":null}}}`)
	}
	value := `{"node_id":"` + ids[0] + `","source":"persisted_node_counters","node":{"inbound_total":9007199254741329,"outbound_total":223,"cycle_usage":41,"updated_at":"2021-06-07T08:09:10.123456789Z"}}`
	appendRaw := func(raw []byte, offset time.Duration) {
		t.Helper()
		if err := repo.InsertTrafficSample(context.Background(), telemetry.SavedNodeObservation{NodeID: ids[0], ReceivedAt: at.Add(offset), Raw: raw}); err != nil {
			t.Fatal(err)
		}
	}
	appendRaw(raw(value, "null"), 0)
	appendRaw(raw(value, "null"), 100*time.Millisecond)
	first := read(ids[0], q, 200)
	if len(first.Items) != 1 || first.Items[0].Node.InboundTotal != "9007199254741329" || first.NextCursor == nil {
		t.Fatal(first)
	}
	appendRaw(raw(value, "null"), 50*time.Millisecond)
	q.Set("cursor", *first.NextCursor)
	last := read(ids[0], q, 200)
	if len(last.Items) != 1 || last.Items[0].SampleID != "2" || last.NextCursor != nil {
		t.Fatal(last)
	}
	read(ids[1], q, 400)
	bad := url.Values{}
	for k, v := range q {
		bad[k] = append([]string{}, v...)
	}
	bad.Set("to", at.Add(time.Hour).Format(time.RFC3339Nano))
	read(ids[0], bad, 400)
	q.Del("cursor")
	q.Set("limit", "500")
	all := read(ids[0], q, 200)
	if len(all.Items) != 3 {
		t.Fatal(all)
	}
	var totalBefore, totalAfter int
	db.QueryRow(`SELECT total_changes()`).Scan(&totalBefore)
	read(ids[0], q, 200)
	db.QueryRow(`SELECT total_changes()`).Scan(&totalAfter)
	if totalBefore != totalAfter {
		t.Fatal("GET wrote")
	}
	db.Exec(`ALTER TABLE node_traffic_history RENAME TO history_inaccessible`)
	read(ids[0], q, 500)
	db.Exec(`ALTER TABLE history_inaccessible RENAME TO node_traffic_history`)
	read(ids[0], q, 200)
	rebuilt, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(rebuilt.Services)
	again := read(ids[0], q, 200)
	if !reflect.DeepEqual(all.Items, again.Items) {
		t.Fatal("rebuild changed samples")
	}
	// Projection states are kept distinct; complete association corruption fails the whole page.
	for i, tc := range []struct{ v, e, state string }{
		{`{"node_id":"` + ids[0] + `","source":"persisted_node_counters","node":null}`, "null", "node_missing"},
		{`{"node_id":"","source":"persisted_node_counters","node":null}`, "null", "source_mismatch"},
		{value, `"private raw failure"`, "traffic_error"},
		{strings.ReplaceAll(value, "9007199254741329", "0"), "null", "available"},
	} {
		appendRaw(raw(tc.v, tc.e), time.Duration(i+2)*100*time.Millisecond)
		out := read(ids[0], q, 200)
		if out.Items[len(out.Items)-1].State != tc.state {
			t.Fatal(out)
		}
	}
	appendRaw(raw(strings.ReplaceAll(value, ids[0], ids[1]), "null"), 900*time.Millisecond)
	read(ids[0], q, 500)
	for _, bad := range []url.Values{{"from": {at.Format(time.RFC3339)}, "to": {at.Format(time.RFC3339)}}, {"from": {at.Format(time.RFC3339), at.Format(time.RFC3339)}, "to": {at.Add(time.Second).Format(time.RFC3339)}}} {
		read(ids[0], bad, 400)
	}
	missing := rebuilt.Services
	missing.NodeTrafficHistoryReader = nil
	router = httpapi.BuildRouter(missing)
	read(ids[0], q, 503)
}
