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

	contract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/store/traffic"
)

func TestClientTrafficHistoryProductionComposition(t *testing.T) {
	deps, db, c, _ := inboundCopyFixture(t)
	router := httpapi.BuildRouter(c.Services)
	at := time.Now().UTC().Add(-time.Second)
	q := url.Values{"from": {at.Format(time.RFC3339Nano)}, "to": {at.Add(time.Hour).Format(time.RFC3339Nano)}, "limit": {"1"}}
	read := func(status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/traffic/client-history?"+q.Encode(), nil))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		var b map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &b); e != nil {
			t.Fatal(e)
		}
		if b["request_id"] == "" {
			t.Fatal(b)
		}
		if status != 200 {
			if b["data"] != nil || strings.Contains(w.Body.String(), "private") {
				t.Fatal(b)
			}
			return b
		}
		return b["data"].(map[string]any)
	}
	if len(read(200)["items"].([]any)) != 0 {
		t.Fatal("empty is not []")
	}
	r := traffic.NewContributionRepository(db)
	source := time.Date(2020, 1, 2, 3, 4, 5, 123456789, time.UTC)
	for _, node := range []string{"absent-node-a", "absent-node-b"} {
		if _, e := r.IngestClientContributions(context.Background(), contract.TrafficContributionSnapshot{NodeID: node, Source: "original source", Clients: []contract.DirectionalTrafficObservation{{ScopeID: "absent-client", UplinkTotal: 9007199254741001, UpdatedAt: source}}}); e != nil {
			t.Fatal(e)
		}
	}
	first := read(200)
	item := first["items"].([]any)[0].(map[string]any)
	if item["uplink_delta"] != "9007199254741001" || item["downlink_delta"] != "0" || item["client_id"] != "absent-client" || item["source_updated_at"] != source.Format(time.RFC3339Nano) {
		t.Fatal(item)
	}
	q.Set("cursor", first["next_cursor"].(string))
	last := read(200)
	if last["next_cursor"] != nil || len(last["items"].([]any)) != 1 {
		t.Fatal(last)
	}
	q.Set("from", at.Add(-time.Second).Format(time.RFC3339Nano))
	read(400)
	q.Set("from", at.Format(time.RFC3339Nano))
	q.Del("cursor")
	q.Set("limit", "500")
	all := read(200)
	var before, after int
	db.QueryRow(`SELECT total_changes()`).Scan(&before)
	read(200)
	db.QueryRow(`SELECT total_changes()`).Scan(&after)
	if before != after {
		t.Fatal("GET wrote")
	}
	if _, e := db.Exec(`ALTER TABLE client_contribution_history RENAME TO private_history`); e != nil {
		t.Fatal(e)
	}
	read(500)
	if _, e := db.Exec(`ALTER TABLE private_history RENAME TO client_contribution_history`); e != nil {
		t.Fatal(e)
	}
	read(200)
	rebuilt, e := BuildController(deps)
	if e != nil {
		t.Fatal(e)
	}
	router = httpapi.BuildRouter(rebuilt.Services)
	again := read(200)
	if !reflect.DeepEqual(all["items"], again["items"]) || all["history_migration_at"] != again["history_migration_at"] {
		t.Fatal("rebuild changed history")
	}
	missing := rebuilt.Services
	missing.ClientTrafficHistoryReader = nil
	router = httpapi.BuildRouter(missing)
	read(503)
}
