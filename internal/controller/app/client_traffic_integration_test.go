package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	contract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
)

func TestBuildControllerClientTrafficRead(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	deps.NodePollingScheduler = nil
	deps.DashboardSummaryReader = nil
	build := func() *Controller {
		built, err := BuildController(deps)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = built.connectionManager.Close() })
		return built
	}
	built := build()
	router := httpapi.BuildRouter(built.Services)
	ids := []string{"client / ledger", "empty", "zero-watermark", "zero-usage"}
	for _, id := range ids {
		_, err := built.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: id, Name: id, Email: id, VLESSUUID: "uuid-" + id, HY2Auth: "auth-" + id, XrayUserStatIdentity: "stat-" + id})
		if err != nil {
			t.Fatal(err)
		}
	}
	repository := storetraffic.NewContributionRepository(db)
	sourceTime := time.Date(2026, 10, 3, 0, 0, 0, 123456789, time.UTC)
	for i, node := range []string{"node-z", "node-a"} {
		up := int64(9007199254740993)
		if i == 1 {
			up = 1024
		}
		_, err := repository.IngestClientContributions(ctx, contract.TrafficContributionSnapshot{NodeID: node, Source: "persisted_node_counters", Clients: []contract.DirectionalTrafficObservation{{ScopeID: ids[0], UplinkTotal: up, DownlinkTotal: 2048, UpdatedAt: sourceTime}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := repository.IngestClientContributions(ctx, contract.TrafficContributionSnapshot{NodeID: "zero-node", Source: "persisted_node_counters", Clients: []contract.DirectionalTrafficObservation{{ScopeID: ids[2], UpdatedAt: sourceTime}}})
	if err != nil {
		t.Fatal(err)
	}
	// An actual zero row is distinct from no row; this is a read fixture, not a reset API.
	_, err = db.Exec(`INSERT INTO client_traffic_usage(client_id,lifetime_uplink,lifetime_downlink,cycle_uplink,cycle_downlink,received_at) VALUES (?,0,0,0,0,?)`, ids[3], sourceTime.Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	// Preserve an independently recorded cycle rather than deriving it from lifetime watermarks.
	if _, err := db.Exec(`UPDATE client_traffic_usage SET cycle_uplink=7,cycle_downlink=9 WHERE client_id=?`, ids[0]); err != nil {
		t.Fatal(err)
	}
	want, err := repository.GetClientLedger(ctx, ids[0])
	if err != nil {
		t.Fatal(err)
	}
	read := func(router http.Handler, id string, status int) map[string]json.RawMessage {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/clients/"+url.PathEscape(id)+"/traffic", nil))
		if rec.Code != status {
			t.Fatalf("traffic status=%d want=%d", rec.Code, status)
		}
		var env struct {
			OK        bool                       `json:"ok"`
			RequestID string                     `json:"request_id"`
			Data      map[string]json.RawMessage `json:"data"`
			Error     struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.RequestID == "" || env.RequestID != rec.Header().Get("X-Request-ID") {
			t.Fatal("request ID missing or mismatched")
		}
		if status != 200 {
			code := "NOT_FOUND"
			if status == 500 {
				code = "INTERNAL_ERROR"
			}
			if env.OK || env.Error.Code != code || env.Data != nil {
				t.Fatalf("failed envelope has code=%s ok=%v", env.Error.Code, env.OK)
			}
		} else if !env.OK {
			t.Fatal("not a successful envelope")
		}
		return env.Data
	}
	if _, err := db.Exec(`PRAGMA query_only=ON`); err != nil {
		t.Fatal(err)
	}
	first := read(router, ids[0], 200)
	if len(first) != 3 || string(first["client_id"]) != `"client / ledger"` {
		t.Fatal("wrong response fields or exact identity")
	}
	var usage struct {
		LifetimeUplink   int64  `json:"lifetime_uplink"`
		LifetimeDownlink int64  `json:"lifetime_downlink"`
		CycleUplink      int64  `json:"cycle_uplink"`
		CycleDownlink    int64  `json:"cycle_downlink"`
		ReceivedAt       string `json:"received_at"`
	}
	if err := json.Unmarshal(first["usage"], &usage); err != nil {
		t.Fatal(err)
	}
	if usage.LifetimeUplink != want.Usage.LifetimeUplink || usage.LifetimeDownlink != want.Usage.LifetimeDownlink || usage.CycleUplink != 7 || usage.CycleDownlink != 9 || usage.ReceivedAt != want.Usage.ReceivedAt.Format(time.RFC3339Nano) {
		t.Fatal("usage did not preserve persisted values")
	}
	var marks []struct {
		NodeID   string `json:"node_id"`
		Uplink   int64  `json:"uplink_high_watermark"`
		Downlink int64  `json:"downlink_high_watermark"`
		Source   string `json:"source"`
		Updated  string `json:"source_updated_at"`
		Received string `json:"received_at"`
	}
	if err := json.Unmarshal(first["watermarks"], &marks); err != nil {
		t.Fatal(err)
	}
	if len(marks) != 2 {
		t.Fatalf("watermarks=%d", len(marks))
	}
	for i, w := range want.Watermarks {
		m := marks[i]
		if m.NodeID != w.NodeID || m.Uplink != w.UplinkHighWatermark || m.Downlink != w.DownlinkHighWatermark || m.Source != w.Source || m.Updated != w.SourceUpdatedAt.Format(time.RFC3339Nano) || m.Received != w.ReceivedAt.Format(time.RFC3339Nano) {
			t.Fatal("watermark fields lost")
		}
	}
	empty := read(router, ids[1], 200)
	if string(empty["usage"]) != "null" || string(empty["watermarks"]) != "[]" {
		t.Fatal("empty ledger fabricated")
	}
	zeroMark := read(router, ids[2], 200)
	if string(zeroMark["usage"]) != "null" || !strings.Contains(string(zeroMark["watermarks"]), `"uplink_high_watermark":0`) {
		t.Fatal("zero watermark omitted")
	}
	zeroUsage := read(router, ids[3], 200)
	if string(zeroUsage["watermarks"]) != "[]" || !strings.Contains(string(zeroUsage["usage"]), `"cycle_uplink":0`) || !strings.Contains(string(zeroUsage["usage"]), sourceTime.Format(time.RFC3339Nano)) {
		t.Fatal("zero usage omitted")
	}
	read(router, "missing", 404)
	after, err := repository.GetClientLedger(ctx, ids[0])
	if err != nil || !reflect.DeepEqual(want, after) {
		t.Fatal("read mutated ledger")
	}
	for _, table := range []string{"node_client_bindings", "client_quota_policies"} {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("unexpected %s state", table)
		}
	}
	var seq int
	var schema, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&seq, &schema, &path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	read(router, ids[0], 500)
	reopened, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	deps.DB = reopened
	again := build()
	reopenedRouter := httpapi.BuildRouter(again.Services)
	if got := read(reopenedRouter, ids[0], 200); !reflect.DeepEqual(first, got) {
		t.Fatal("reopen changed ledger")
	}
	if _, err := reopened.Exec(`UPDATE client_contribution_watermarks SET source_updated_at='bad-time' WHERE client_id=?`, ids[0]); err != nil {
		t.Fatal(err)
	}
	_, err = again.Services.ClientTrafficReader.GetClientTrafficAcrossNodes(ctx, ids[0])
	var parseError *time.ParseError
	if !errors.As(err, &parseError) {
		t.Fatal("service discarded parse cause")
	}
	read(reopenedRouter, ids[0], 500)
}
