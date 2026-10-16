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
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

func TestNodeResourceHistoryProductionRead(t *testing.T) {
	deps, db, c, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(c.Services)
	at := time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)
	q := url.Values{"resource": {"system"}, "from": {at.Format(time.RFC3339Nano)}, "to": {at.Add(time.Second).Format(time.RFC3339Nano)}, "limit": {"1"}}
	read := func(id, endpoint string, query url.Values, status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+id+"/"+endpoint+"?"+query.Encode(), nil))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if status != 200 && (out["data"] != nil || strings.Contains(w.Body.String(), "private")) {
			t.Fatal(w.Body.String())
		}
		if status == 200 {
			return out["data"].(map[string]any)
		}
		return out
	}
	get := func(status int) map[string]any { return read(ids[0], "resource-history", q, status) }
	if len(get(200)["items"].([]any)) != 0 {
		t.Fatal("expected uncollected")
	}
	read("missing", "resource-history", q, 404)
	repo := snapshots.NewRepository(db, nil)
	raw := []byte(`{"type":"response","request_id":"original","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{"cpu":{"usage_percent":0,"sample_interval_ms":100},"memory":{"total_bytes":18446744073709551615,"available_bytes":0,"used_bytes":9007199254741329},"network":[],"unavailable":{"load":"private path"}},"duration_ns":9007199254741329,"error":null},"xray":{"value":{"runtime":{"pid":0,"rss_bytes":9007199254741553,"started_at":"2021-01-01T00:00:00Z","exit_status":0},"automatic_restart_count":0,"listeners":[]},"duration_ns":2,"error":null},"running_config":{"value":null,"duration_ns":3,"error":null},"traffic":{"value":{},"duration_ns":4,"error":"private traffic error"},"certificates":{"value":[],"duration_ns":5,"error":null}}}`)
	appendRaw := func(b []byte, offset time.Duration) {
		t.Helper()
		if err := repo.InsertTrafficSample(context.Background(), telemetry.SavedNodeObservation{NodeID: ids[0], ReceivedAt: at.Add(offset), Raw: b}); err != nil {
			t.Fatal(err)
		}
	}
	appendRaw(raw, 0)
	appendRaw(raw, 100*time.Millisecond)
	first := get(200)
	item := first["items"].([]any)[0].(map[string]any)
	section := item["section"].(map[string]any)
	value := section["value"].(map[string]any)
	if section["duration_ns"] != "9007199254741329" || value["memory"].(map[string]any)["total_bytes"] != "18446744073709551615" || len(value["network"].([]any)) != 0 || value["unavailable"].(map[string]any)["load"] != "unavailable" {
		t.Fatal(first)
	}
	cursor := first["next_cursor"].(string)
	q.Set("cursor", cursor)
	appendRaw(raw, 50*time.Millisecond)
	last := get(200)
	if last["next_cursor"] != nil || last["items"].([]any)[0].(map[string]any)["sample_id"] != "2" {
		t.Fatal(last)
	}
	q.Set("resource", "xray")
	get(400)
	q.Set("resource", "system")
	read(ids[0], "traffic-history", q, 400)
	q.Del("cursor")
	q.Set("resource", "xray")
	x := get(200)["items"].([]any)[0].(map[string]any)["section"].(map[string]any)["value"].(map[string]any)
	if x["runtime"].(map[string]any)["rss_bytes"] != "9007199254741553" || x["automatic_restart_count"] != "0" || len(x["listeners"].([]any)) != 0 {
		t.Fatal(x)
	}
	traffic := read(ids[0], "traffic-history", q, 200)
	q.Set("cursor", traffic["next_cursor"].(string))
	get(400)
	q.Del("cursor")
	q.Set("limit", "500")
	all := get(200)
	var before, after int
	db.QueryRow(`SELECT total_changes()`).Scan(&before)
	get(200)
	db.QueryRow(`SELECT total_changes()`).Scan(&after)
	if before != after {
		t.Fatal("GET wrote")
	}
	if _, err := db.Exec(`ALTER TABLE node_traffic_history RENAME TO private_history`); err != nil {
		t.Fatal(err)
	}
	get(500)
	if _, err := db.Exec(`ALTER TABLE private_history RENAME TO node_traffic_history`); err != nil {
		t.Fatal(err)
	}
	get(200)
	rebuilt, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(rebuilt.Services)
	if !reflect.DeepEqual(all["items"], get(200)["items"]) {
		t.Fatal("rebuild changed values")
	}
	// A genuinely incomplete persisted snapshot is an overall safe failure, not an empty page.
	if _, err := db.Exec(`UPDATE node_traffic_history SET raw=? WHERE sample_id=1`, []byte(`{"type":"response","ok":true,"request_id":"private-incomplete","data":{"schema_version":"snapshot.xui/v1"}}`)); err != nil {
		t.Fatal(err)
	}
	get(500)
	if _, err := db.Exec(`UPDATE node_traffic_history SET raw=? WHERE sample_id=1`, raw); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(all["items"], get(200)["items"]) {
		t.Fatal("raw recovery changed original points")
	}
	// A failed resource section keeps independent resource facts, never a traffic gate.
	failed := strings.Replace(string(raw), `"duration_ns":9007199254741329,"error":null`, `"duration_ns":9007199254741329,"error":"private system error"`, 1)
	appendRaw([]byte(failed), 200*time.Millisecond)
	get(200)
	q.Set("resource", "system")
	sys := get(200)["items"].([]any)
	if sys[len(sys)-1].(map[string]any)["section"].(map[string]any)["error"] != "section_failed" {
		t.Fatal(sys)
	}
	// Complete target corruption still rejects the whole page, even when reading resources.
	bad := strings.Replace(string(raw), `"traffic":{"value":{}`, `"traffic":{"value":{"node_id":"wrong"}`, 1)
	bad = strings.Replace(bad, `"error":"private traffic error"`, `"error":null`, 1)
	appendRaw([]byte(bad), 300*time.Millisecond)
	get(500)
	for _, v := range []string{"", "other"} {
		q.Set("resource", v)
		get(400)
	}
	q.Set("resource", "system")
	q["resource"] = []string{"system", "xray"}
	get(400)
	q.Set("resource", "system")
	q.Set("cursor", "malformed")
	read("missing", "resource-history", q, 400)
	q.Del("cursor")
	missing := rebuilt.Services
	missing.NodeResourceHistoryReader = nil
	router = httpapi.BuildRouter(missing)
	get(503)
}

// Synthetic raw receptions exercise the real composition, SQLite, parser and HTTP.
// The separate normal-run material proves the actual official Core producer.
func TestXrayOnlineHistoryProductionRead(t *testing.T) {
	deps, db, c, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(c.Services)
	at := time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)
	q := url.Values{"resource": {"xray_online"}, "from": {at.Format(time.RFC3339Nano)}, "to": {at.Add(time.Second).Format(time.RFC3339Nano)}, "limit": {"1"}}
	get := func(status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+ids[0]+"/resource-history?"+q.Encode(), nil))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if status != 200 {
			if out["data"] != nil || strings.Contains(w.Body.String(), "private") {
				t.Fatal(out)
			}
			return out
		}
		return out["data"].(map[string]any)
	}
	if len(get(200)["items"].([]any)) != 0 {
		t.Fatal("uncollected must be empty")
	}
	section := func(v any) map[string]any {
		return map[string]any{"value": v, "duration_ns": int64(-9007199254741329), "error": nil}
	}
	fields := map[string]any{"schema_version": "snapshot.xui/v1", "system": section(map[string]any{}), "xray": section(map[string]any{}), "running_config": section(nil), "traffic": map[string]any{"value": map[string]any{}, "duration_ns": 0, "error": "private traffic failure"}, "certificates": section([]any{})}
	online := map[string]any{"node_id": ids[0], "source": "xray.stats.GetAllOnlineUsers", "revision_id": "original-r", "core_type": "xray", "core_version": "26.7.28", "observed_at": at.Add(-time.Second).Format(time.RFC3339Nano), "client_ids": []string{"original-client"}}
	repo := snapshots.NewRepository(db, nil)
	appendRaw := func(offset time.Duration) {
		t.Helper()
		raw, e := json.Marshal(map[string]any{"type": "response", "request_id": "original", "ok": true, "data": fields})
		if e != nil {
			t.Fatal(e)
		}
		if e = repo.InsertTrafficSample(context.Background(), telemetry.SavedNodeObservation{NodeID: ids[0], ReceivedAt: at.Add(offset), Raw: raw}); e != nil {
			t.Fatal(e)
		}
	}
	fields["xray_online"] = section(online)
	appendRaw(0)
	online["client_ids"] = []string{}
	fields["xray_online"] = section(online)
	appendRaw(100 * time.Millisecond)
	first := get(200)
	item := first["items"].([]any)[0].(map[string]any)
	sec := item["section"].(map[string]any)
	v := sec["value"].(map[string]any)
	if sec["duration_ns"] != "-9007199254741329" || v["observed_at"] != online["observed_at"] || !reflect.DeepEqual(v["client_ids"], []any{"original-client"}) || len(v) != 7 {
		t.Fatal(first)
	}
	cursor := first["next_cursor"].(string)
	// A backdated later reception must remain outside the original ceiling.
	appendRaw(50 * time.Millisecond)
	q.Set("cursor", cursor)
	last := get(200)
	empty := last["items"].([]any)[0].(map[string]any)
	if empty["sample_id"] != "2" || len(empty["section"].(map[string]any)["value"].(map[string]any)["client_ids"].([]any)) != 0 || last["next_cursor"] != nil {
		t.Fatal(last)
	}
	for _, resource := range []string{"system", "xray"} {
		q.Set("resource", resource)
		get(400)
	}
	q.Set("resource", "xray_online")
	q.Del("cursor")
	q.Set("to", at.Add(100*time.Millisecond).Format(time.RFC3339Nano))
	q.Set("limit", "500")
	if len(get(200)["items"].([]any)) != 2 {
		t.Fatal("half-open receive boundary")
	}
	q.Set("to", at.Add(time.Second).Format(time.RFC3339Nano))
	delete(fields, "xray_online")
	appendRaw(200 * time.Millisecond)
	fields["xray_online"] = map[string]any{"value": online, "duration_ns": 123, "error": "private RPC key /etc/secret"}
	appendRaw(300 * time.Millisecond)
	fields["xray_online"] = section(map[string]any{"node_id": ids[0]})
	appendRaw(400 * time.Millisecond)
	all := get(200)
	items := all["items"].([]any)
	if len(items) != 6 || items[3].(map[string]any)["section"] != nil {
		t.Fatal(all)
	}
	for j, reason := range []string{"xray_online.read_failed", "xray_online.invalid"} {
		s := items[j+4].(map[string]any)["section"].(map[string]any)
		if s["value"] != nil || s["error"] != reason {
			t.Fatal(s)
		}
	}
	if _, e := db.Exec(`ALTER TABLE node_traffic_history RENAME TO private_history`); e != nil {
		t.Fatal(e)
	}
	get(500)
	if _, e := db.Exec(`ALTER TABLE private_history RENAME TO node_traffic_history`); e != nil {
		t.Fatal(e)
	}
	rebuilt, e := BuildController(deps)
	if e != nil {
		t.Fatal(e)
	}
	router = httpapi.BuildRouter(rebuilt.Services)
	if !reflect.DeepEqual(all["items"], get(200)["items"]) {
		t.Fatal("reopen changed history")
	}
	// A complete successful online section with a different target rejects the page.
	online["node_id"] = "wrong"
	fields["xray_online"] = section(online)
	appendRaw(500 * time.Millisecond)
	get(500)
	if _, e = db.Exec(`UPDATE node_traffic_history SET raw=? WHERE sample_id=7`, []byte(`{"type":"response","request_id":"private","ok":true,"data":{"schema_version":"snapshot.xui/v1"}}`)); e != nil {
		t.Fatal(e)
	}
	get(500)
}
