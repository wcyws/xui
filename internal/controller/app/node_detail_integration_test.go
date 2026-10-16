package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/httpapi"
	core "github.com/wcyws/xui/internal/controller/store/core"
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	telemetry "github.com/wcyws/xui/internal/controller/telemetry"
)

func TestNodeDetailSameDBReadFailureAndRecovery(t *testing.T) {
	deps, db, c, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(c.Services)
	get := func(id string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+id, nil))
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		return w
	}
	get("missing", 404)
	originalRouter := router
	missingDetail := c.Services
	missingDetail.NodeDetailReader = nil
	router = httpapi.BuildRouter(missingDetail)
	get(ids[0], 503)
	router = originalRouter
	w := get(ids[0], 200)
	var wire map[string]any
	json.Unmarshal(w.Body.Bytes(), &wire)
	if wire["data"].(map[string]any)["observation"] != nil {
		t.Fatal(wire)
	}
	raw := []byte(`{"type":"response","request_id":"stored-original","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":1,"error":null},"xray":{"value":{},"duration_ns":2,"error":null},"running_config":{"value":null,"duration_ns":3,"error":null},"traffic":{"value":{"node_id":"` + ids[0] + `","source":"persisted_node_counters","node":null,"clients":[],"inbounds":[],"outbounds":[]},"duration_ns":4,"error":null},"certificates":{"value":[],"duration_ns":5,"error":null}}}`)
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	if err := repo.UpsertObservation(context.Background(), telemetry.SavedNodeObservation{NodeID: ids[0], ReceivedAt: time.Now().UTC(), Raw: raw}); err != nil {
		t.Fatal(err)
	}
	// Storage preparation only; actual SSH/Agent persistence is covered by the
	// runnable production material, never inferred from this test.
	get(ids[0], 200)
	get(ids[1], 200)
	if _, err := db.Exec(`ALTER TABLE node_observations RENAME TO inaccessible_observations`); err != nil {
		t.Fatal(err)
	}
	get(ids[0], 500)
	db.Exec(`ALTER TABLE inaccessible_observations RENAME TO node_observations`)
	get(ids[0], 200)
	newController, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(newController.Services)
	get(ids[0], 200)
	var onlineWire map[string]any
	if err := json.Unmarshal(raw, &onlineWire); err != nil {
		t.Fatal(err)
	}
	onlineWire["data"].(map[string]any)["xray_online"] = map[string]any{"value": map[string]any{"node_id": ids[0], "source": "xray.stats.GetAllOnlineUsers", "revision_id": "online-r", "core_type": "xray", "core_version": "26.7.28", "observed_at": "2026-10-16T00:00:00Z", "client_ids": []string{"historical-client"}}, "duration_ns": 1, "error": nil}
	onlineRaw, _ := json.Marshal(onlineWire)
	if err := repo.UpsertObservation(context.Background(), telemetry.SavedNodeObservation{NodeID: ids[0], ReceivedAt: time.Now().UTC().Add(time.Second), Raw: onlineRaw}); err != nil {
		t.Fatal(err)
	}
	if body := get(ids[0], 200).Body.Bytes(); !bytes.Contains(body, []byte(`"client_ids":["historical-client"]`)) || !bytes.Contains(body, []byte(`"xray_online"`)) {
		t.Fatal(string(body))
	}
	db.Exec(`UPDATE node_observations SET raw=X'00FF' WHERE node_id=?`, ids[0])
	get(ids[0], 500)
}
