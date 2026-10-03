package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	task "github.com/wcyws/xui/internal/contracts/task"
	contribution "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	domaintasks "github.com/wcyws/xui/internal/controller/tasks"
	traffic "github.com/wcyws/xui/internal/controller/traffic"
)

func resetHTTP(t *testing.T, h http.Handler, id string, status int) task.Task {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/clients/"+url.PathEscape(id)+"/traffic/reset", nil))
	if w.Code != status {
		t.Fatalf("reset HTTP %d want %d: %s", w.Code, status, w.Body.String())
	}
	var body struct {
		RequestID string    `json:"request_id"`
		Data      task.Task `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.RequestID == "" {
		t.Fatal("request ID missing")
	}
	return body.Data
}
func resetWait(t *testing.T, r *storetasks.Repository, id string) (task.Task, traffic.ClientResetResult) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, err := r.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == task.StatusSuccess || got.Status == task.StatusFailed {
			var result traffic.ClientResetResult
			if err := json.Unmarshal(got.Payload, &result); err != nil {
				t.Fatal(err)
			}
			return got, result
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatal("reset Task not terminal")
	return task.Task{}, traffic.ClientResetResult{}
}
func TestClientResetProductionComposition(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.connectionManager.Close() })
	c.dispatcher.Start(ctx)
	defer c.dispatcher.Shutdown()
	router := httpapi.BuildRouter(c.Services)
	ledger := storetraffic.NewContributionRepository(db)
	tasks := storetasks.NewRepository(db, storecore.NewTransactor(db))
	id := "client / reset"
	for _, v := range []string{id, "empty", "zero", "no-policy"} {
		if _, err := c.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: v, Name: v, Email: v, VLESSUUID: "uuid-" + v, HY2Auth: "auth-" + v, XrayUserStatIdentity: "stat-" + v}); err != nil {
			t.Fatal(err)
		}
		if v != "no-policy" {
			if _, err := storetraffic.NewRepository(db).PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: v, QuotaBytes: 1000, Enabled: true}); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed := contribution.TrafficContributionSnapshot{NodeID: "historical-node", Source: "persisted_node_counters", Clients: []contribution.DirectionalTrafficObservation{{ScopeID: id, UplinkTotal: 50, DownlinkTotal: 80, UpdatedAt: time.Now()}, {ScopeID: "no-policy", UplinkTotal: 7, DownlinkTotal: 9, UpdatedAt: time.Now()}}}
	if _, err := ledger.IngestClientContributions(ctx, seed); err != nil {
		t.Fatal(err)
	}
	before, _ := ledger.GetClientLedger(ctx, id)
	accepted := resetHTTP(t, router, id, 202)
	if accepted.Kind != traffic.ClientResetTaskKind || accepted.NodeID != nil || accepted.Status != task.StatusQueued || accepted.Phase != "" || accepted.Progress != 0 {
		t.Fatalf("queued wire %+v", accepted)
	}
	var initial map[string]any
	_ = json.Unmarshal(accepted.Payload, &initial)
	if len(initial) != 5 || initial["outcome"] != "queued" || initial["reset_committed"] != nil || initial["usage_present"] != nil || initial["sync"] != nil {
		t.Fatalf("initial payload %s", accepted.Payload)
	}
	terminal, result := resetWait(t, tasks, accepted.ID)
	if terminal.Status != task.StatusSuccess || terminal.Progress != 0 || result.Outcome != "completed" || result.ResetCommitted == nil || !*result.ResetCommitted || result.UsagePresent == nil || !*result.UsagePresent || result.Sync == nil || len(result.Sync.Nodes) != 0 {
		t.Fatalf("terminal %s", terminal.Payload)
	}
	after, _ := ledger.GetClientLedger(ctx, id)
	before.Usage.CycleUplink, before.Usage.CycleDownlink = 0, 0
	if !reflect.DeepEqual(before, after) {
		t.Fatal("reset mutated non-cycle ledger")
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/tasks/"+accepted.ID, nil))
	var wire struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &wire)
	if w.Code != 200 || len(wire.Data) != 9 || wire.Data["status"] != "succeeded" {
		t.Fatal("original Task GET wire lost")
	}
	resetHTTP(t, router, "missing", 404)
	for _, v := range []string{"empty", "zero", "no-policy"} {
		if v == "zero" {
			if _, err := db.Exec(`INSERT INTO client_traffic_usage VALUES (?,0,0,0,0,?)`, v, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
		}
		a := resetHTTP(t, router, v, 202)
		terminal, result := resetWait(t, tasks, a.ID)
		if result.ResetCommitted == nil || !*result.ResetCommitted {
			t.Fatal("independent mutation not committed")
		}
		if v == "no-policy" {
			if terminal.Status != task.StatusFailed || result.Outcome != "sync_failed" || result.Sync.FailurePhase != "eligibility" {
				t.Fatalf("missing policy %+v", result)
			}
		} else if terminal.Status != task.StatusSuccess || *result.UsagePresent != (v == "zero") {
			t.Fatal("null/zero lost")
		}
	}
	if _, err := db.Exec(`CREATE TRIGGER reset_failure BEFORE UPDATE OF cycle_uplink ON client_traffic_usage BEGIN SELECT RAISE(ABORT,'private cause'); END`); err != nil {
		t.Fatal(err)
	}
	a := resetHTTP(t, router, id, 202)
	terminal, result = resetWait(t, tasks, a.ID)
	if terminal.Status != task.StatusFailed || result.Outcome != "reset_failed" || result.ResetCommitted != nil || result.Sync != nil || result.ErrorCode != "traffic.client_cycle_reset_failed" {
		t.Fatalf("SQLite failure %+v", result)
	}
	afterFailure, _ := ledger.GetClientLedger(ctx, id)
	if !reflect.DeepEqual(after, afterFailure) {
		t.Fatal("failure spread")
	}
}

// StartController runs recovery before HTTP acceptance and drains the original
// Dispatcher on exit. No old payload becomes admission, including generic retry.
func TestClientResetRecoveryNeverReplays(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	r := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for _, known := range []bool{false, true} {
		result := traffic.ClientResetResult{ClientID: "old", Outcome: "queued"}
		if known {
			yes := true
			result.ResetCommitted = &yes
			result.UsagePresent = &yes
			result.Sync = &traffic.ClientEligibilitySyncResult{ClientID: "old", Nodes: []traffic.PerNodeEnforcementResult{}}
		}
		raw, _ := json.Marshal(result)
		id := "old-queued"
		if known {
			id = "old-running"
		}
		if _, err := r.Create(ctx, task.Task{ID: id, Kind: traffic.ClientResetTaskKind, Payload: raw, Status: task.StatusQueued}); err != nil {
			t.Fatal(err)
		}
		if known {
			if _, err := r.UpdateStatus(ctx, id, task.StatusRunning, "synchronizing", 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec(`INSERT INTO client_traffic_usage VALUES ('old',80,100,20,30,?)`, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	depsServer := &resetRecoveryServer{check: func(h http.Handler) {
		for _, id := range []string{"old-queued", "old-running"} {
			terminal, result := resetWait(t, r, id)
			if terminal.Status != task.StatusFailed || result.Outcome != "unknown" || result.ErrorCode != "traffic.reset_process_interrupted" {
				t.Fatal("old task not classified")
			}
			if (result.ResetCommitted != nil) != (id == "old-running") {
				t.Fatal("commit certainty not preserved")
			}
		}
		// A task created without this service's private admission cannot reset.
		raw := json.RawMessage(`{"client_id":"old","outcome":"queued","reset_committed":null,"usage_present":null,"sync":null}`)
		_, err := c.dispatcher.Enqueue(func() (task.Task, error) {
			return r.Create(ctx, task.Task{ID: "generic-retry", Kind: traffic.ClientResetTaskKind, Payload: raw, Status: task.StatusQueued})
		})
		if err != nil {
			t.Fatal(err)
		}
		_, result := resetWait(t, r, "generic-retry")
		if result.ErrorCode != "traffic.reset_input_unavailable" || result.ResetCommitted != nil {
			t.Fatal("payload became admission")
		}
	}}
	c.HTTPServer = depsServer
	if err := StartController(ctx, c); err != nil {
		t.Fatal(err)
	}
	ledger, _ := storetraffic.NewContributionRepository(db).GetClientLedger(ctx, "old")
	if ledger.Usage.CycleUplink != 20 || ledger.Usage.CycleDownlink != 30 {
		t.Fatal("recovery erased new usage")
	}
}

type resetRecoveryServer struct{ check func(http.Handler) }

func (s *resetRecoveryServer) Start(_ context.Context, h http.Handler) error { s.check(h); return nil }

func TestClientResetShutdownCancelsQueuedMutation(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.connectionManager.Close()
	if _, err := c.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: "cancelled", Name: "cancelled", Email: "cancelled", VLESSUUID: "uuid", HY2Auth: "auth", XrayUserStatIdentity: "stat"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO client_traffic_usage VALUES ('cancelled',50,80,20,30,?)`, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	// The shared runner's preceding accepted task holds the queue until shutdown.
	// Its cancellation is real; it returns no simulated business result.
	registry := domaintasks.NewHandlerRegistry()
	started := make(chan struct{})
	if err := registry.RegisterHandler("test.shutdown.gate", func(ctx context.Context, _ task.Task) error { close(started); <-ctx.Done(); return ctx.Err() }); err != nil {
		t.Fatal(err)
	}
	r := storetasks.NewRepository(db, storecore.NewTransactor(db))
	dispatcher := domaintasks.NewDispatcher(domaintasks.NewTaskRunner(r, registry))
	service := traffic.NewClientResetService(storeclients.NewRepository(db, storecore.NewTransactor(db)), storetraffic.NewContributionRepository(db), traffic.NewEligibilitySynchronizer(traffic.NewClientEligibilityService(storetraffic.NewRepository(db), storetraffic.NewContributionRepository(db)), traffic.NewClientNodeReader(storeclients.NewRepository(db, storecore.NewTransactor(db)), storetraffic.NewContributionRepository(db)), c.connectionManager), domaintasks.NewTaskCreator(r), r, dispatcher)
	if err := registry.RegisterHandler(traffic.ClientResetTaskKind, service.HandleTask); err != nil {
		t.Fatal(err)
	}
	dispatcher.Start(ctx)
	if _, err := dispatcher.Enqueue(func() (task.Task, error) {
		return r.Create(ctx, task.Task{ID: "shutdown-gate", Kind: "test.shutdown.gate", Payload: json.RawMessage(`{}`), Status: task.StatusQueued})
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	accepted, err := service.ResetClientTraffic(ctx, "cancelled")
	if err != nil {
		t.Fatal(err)
	}
	dispatcher.Shutdown()
	terminal, result := resetWait(t, r, accepted.ID)
	if terminal.Status != task.StatusFailed || result.Outcome != "cancelled" || result.ResetCommitted == nil || *result.ResetCommitted || result.Sync != nil {
		t.Fatal("queued cancellation mutated or lost known outcome")
	}
	ledger, _ := storetraffic.NewContributionRepository(db).GetClientLedger(ctx, "cancelled")
	if ledger.Usage.CycleUplink != 20 || ledger.Usage.CycleDownlink != 30 {
		t.Fatal("cancelled reset erased cycle")
	}
}

func TestClientResetUnpersistedCommitRemainsUnknown(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.connectionManager.Close()
	if _, err := c.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: "persist-failure", Name: "persist-failure", Email: "persist-failure", VLESSUUID: "uuid", HY2Auth: "auth", XrayUserStatIdentity: "stat"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO client_traffic_usage VALUES ('persist-failure',50,80,20,30,?)`, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reset_result_failure BEFORE UPDATE OF payload ON tasks WHEN json_extract(NEW.payload,'$.reset_committed') = 1 BEGIN SELECT RAISE(ABORT,'private result failure'); END`); err != nil {
		t.Fatal(err)
	}
	c.dispatcher.Start(ctx)
	defer c.dispatcher.Shutdown()
	accepted := resetHTTP(t, httpapi.BuildRouter(c.Services), "persist-failure", 202)
	r := storetasks.NewRepository(db, storecore.NewTransactor(db))
	terminal, result := resetWait(t, r, accepted.ID)
	if terminal.Status != task.StatusFailed || result.Outcome != "resetting" || result.ResetCommitted != nil || result.UsagePresent != nil || result.Sync != nil {
		t.Fatal("guessed unpersisted commit")
	}
	ledger, _ := storetraffic.NewContributionRepository(db).GetClientLedger(ctx, "persist-failure")
	if ledger.Usage.CycleUplink != 0 || ledger.Usage.CycleDownlink != 0 || ledger.Usage.LifetimeUplink != 50 {
		t.Fatal("actual commit lost")
	}
}
