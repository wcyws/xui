package traffic_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	contract "github.com/wcyws/xui/internal/contracts/traffic"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	"github.com/wcyws/xui/internal/controller/store/core"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestClientCycleReadStoredFactsAndParseCause(t *testing.T) {
	db := openControllerDB(t, filepath.Join(t.TempDir(), "controller.db"))
	defer db.Close()
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	seedClientPolicyIsolationRows(t, db)
	r := st.NewRepository(db)
	now := time.Now().UTC()
	plan := policy.FixedResetPolicy{Kind: "fixed", FirstResetAt: now.Add(-time.Hour), IntervalSeconds: 61}
	planID := plan.ID()
	c := d.ClientCycle{ClientID: "client-a", PlanID: planID, ResetAt: plan.FirstResetAt, CommittedAt: now, Sync: &d.ClientEligibilitySyncResult{ClientID: "client-a", PolicyID: policy.EligibilityContentID(policy.ClientEligibility{ClientID: "client-a", Eligible: true}), Nodes: []d.PerNodeEnforcementResult{}}, SyncRecordedAt: &now}
	raw, _ := json.Marshal(c)
	current := policy.FixedResetPolicy{Kind: "fixed", FirstResetAt: now.Add(time.Hour), IntervalSeconds: 71}
	currentRaw, _ := json.Marshal(current)
	execClientPolicyFixture(t, db, `INSERT INTO client_quota_policies(client_id,quota_bytes,enabled,reset_policy,recent_reset_policy) VALUES (?,?,?,?,?)`, "client-a", 100, 1, string(currentRaw), string(currentRaw))
	execClientPolicyFixture(t, db, `INSERT INTO client_cycle_state(client_id,progress_plan_id,next_reset_at,last_cycle) VALUES (?,?,?,?)`, "client-a", current.ID(), current.FirstResetAt.Format(time.RFC3339Nano), string(raw))
	// A previous-plan result is valid when current progress has no success yet.
	if v, err := r.GetClientCycle(context.Background(), "client-a"); err != nil || v.LastCycle == nil || v.LastResetAt != nil {
		t.Fatalf("historical result %+v %v", v, err)
	}
	cases := map[string]func(map[string]any){"missing plan": func(v map[string]any) { delete(v, "plan_id") }, "zero boundary": func(v map[string]any) { v["reset_at"] = "0001-01-01T00:00:00Z" }, "missing boolean": func(v map[string]any) { delete(v, "usage_present") }, "wrong sync Client": func(v map[string]any) { v["sync"].(map[string]any)["client_id"] = "client-b" }, "wrong Node": func(v map[string]any) {
		s := v["sync"].(map[string]any)
		s["nodes"] = []any{map[string]any{"node_id": "node-a", "received": map[string]any{"node_id": "node-b", "client_id": "client-a", "policy_id": s["policy_id"], "saved": true, "applicability": "not_applicable", "execution": "not_applicable", "enforcement": nil, "recovery": nil, "failure_phase": ""}}}
	}}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			var v map[string]any
			json.Unmarshal(raw, &v)
			mutate(v)
			bad, _ := json.Marshal(v)
			execClientPolicyFixture(t, db, `UPDATE client_cycle_state SET last_cycle=? WHERE client_id='client-a'`, string(bad))
			if _, err := r.GetClientCycle(context.Background(), "client-a"); err == nil {
				t.Fatal("invalid committed facts returned success")
			}
		})
	}
	execClientPolicyFixture(t, db, `UPDATE client_cycle_state SET last_cycle=? WHERE client_id='client-a'`, `!`)
	_, err := r.GetClientCycle(context.Background(), "client-a")
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("lost original parse cause: %T %v", err, err)
	}
}

type cycleSync struct {
	fail   bool
	calls  int
	before func()
}

func (s *cycleSync) SyncClientEligibility(_ context.Context, id string) (d.ClientEligibilitySyncResult, error) {
	s.calls++
	if s.before != nil {
		s.before()
	}
	r := d.ClientEligibilitySyncResult{ClientID: id, PolicyID: policy.EligibilityContentID(policy.ClientEligibility{ClientID: id, Eligible: true}), Nodes: []d.PerNodeEnforcementResult{}}
	if s.fail {
		return r, errors.New("original-sync-cause")
	}
	return r, nil
}
func TestClientCyclesRealTransactionAndPolicyMerge(t *testing.T) {
	testClientCyclesRealTransactionAndPolicyMerge(t, "fixed")
}

func TestCalendarBRealSQLite(t *testing.T) {
	for _, kind := range []string{"daily", "weekly", "monthly"} {
		t.Run(kind, func(t *testing.T) { testClientCyclesRealTransactionAndPolicyMerge(t, kind) })
	}
}

func testClientCyclesRealTransactionAndPolicyMerge(t *testing.T, kind string) {
	ctx := context.Background()
	db := openClientCycleTestDB(t)
	tx := core.NewTransactor(db)
	cr := sc.NewRepository(db, tx)
	pr := st.NewRepository(db)
	ledger := st.NewContributionRepository(db)
	sync := &cycleSync{}
	setter := d.NewTransactionalPolicyService(pr, nil, cr, nil, sync, tx)
	service := d.NewClientCycleService(tx, cr, pr, sync)
	for _, id := range []string{"cycle-main", "cycle-empty", "cycle-failure", "cycle-orphan"} {
		seedClientCycleTestClient(t, db, id)
	}
	quota := int64(100)
	enabled := true
	anchor := time.Now().UTC().Add(180 * time.Millisecond)
	plan := &policy.FixedResetPolicy{Kind: kind, FirstResetAt: anchor}
	if kind == "fixed" {
		plan.IntervalSeconds = 61
	}
	for _, id := range []string{"cycle-main", "cycle-empty", "cycle-failure", "cycle-orphan"} {
		if _, err := setter.SetClientPolicy(ctx, id, d.ClientPolicyPatch{QuotaBytes: &quota, Enabled: &enabled, ResetPolicyPresent: true, ResetPolicy: plan}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`DELETE FROM clients WHERE id='cycle-orphan'`); err != nil {
		t.Fatal(err)
	}
	sourceTime := time.Date(2020, 2, 3, 4, 5, 6, 123456789, time.UTC)
	snapshot := contract.TrafficContributionSnapshot{NodeID: "historical-node", Source: "persisted_node_counters", Clients: []contract.DirectionalTrafficObservation{{ScopeID: "cycle-main", UplinkTotal: 19, DownlinkTotal: 29, UpdatedAt: sourceTime}, {ScopeID: "cycle-failure", UplinkTotal: 11, DownlinkTotal: 13, UpdatedAt: sourceTime}}}
	if _, err := ledger.IngestClientContributions(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	before, err := ledger.GetClientLedger(ctx, "cycle-main")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER cycle_real_abort BEFORE UPDATE ON client_cycle_state WHEN NEW.client_id='cycle-failure' AND NEW.last_reset_at IS NOT OLD.last_reset_at BEGIN SELECT CASE WHEN (SELECT cycle_uplink FROM client_traffic_usage WHERE client_id=NEW.client_id)=0 THEN RAISE(ABORT,'after-cycle-update') ELSE RAISE(ABORT,'cycle-not-updated') END; END`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Until(anchor) + 5*time.Millisecond)
	sync.before = func() {
		v, e := pr.GetClientCycle(ctx, "cycle-empty")
		if e != nil || v.LastCycle == nil {
			t.Fatalf("F12 ran before all central commits: %+v %v", v, e)
		}
	}
	err = service.CheckClientCycles(ctx)
	if err == nil || !containsError(err, "after-cycle-update") {
		t.Fatal("lost SQLite cause", err)
	}
	sync.before = nil
	main, err := pr.GetClientCycle(ctx, "cycle-main")
	if err != nil || main.LastCycle == nil || !main.LastCycle.UsagePresent || main.LastCycle.SyncRecordedAt == nil {
		t.Fatal(main, err)
	}
	after, err := ledger.GetClientLedger(ctx, "cycle-main")
	if err != nil || after.Usage.CycleUplink != 0 || after.Usage.LifetimeUplink != before.Usage.LifetimeUplink || after.Usage.ReceivedAt != before.Usage.ReceivedAt || !reflect.DeepEqual(after.Watermarks, before.Watermarks) {
		t.Fatal("reset changed provenance/history", after, err)
	}
	empty, err := pr.GetClientCycle(ctx, "cycle-empty")
	emptyLedger, e := ledger.GetClientLedger(ctx, "cycle-empty")
	if err != nil || e != nil || empty.LastCycle.UsagePresent || emptyLedger.Usage != nil {
		t.Fatal("null usage fabricated", empty, emptyLedger, err, e)
	}
	failed, err := pr.GetClientCycle(ctx, "cycle-failure")
	failedLedger, e := ledger.GetClientLedger(ctx, "cycle-failure")
	if err != nil || e != nil || failed.LastResetAt != nil || failed.LastCycle != nil || failed.LastFailure == nil || failed.LastFailure.ResetCommitted == nil || *failed.LastFailure.ResetCommitted || failedLedger.Usage.CycleUplink != 11 {
		t.Fatal("rollback not complete", failed, failedLedger, err, e)
	}
	var orphanLast any
	if err := db.QueryRow(`SELECT last_reset_at FROM client_cycle_state WHERE client_id='cycle-orphan'`).Scan(&orphanLast); err != nil || orphanLast != nil {
		t.Fatal("orphan reset", orphanLast, err)
	}
	if _, err := db.Exec(`DROP TRIGGER cycle_real_abort`); err != nil {
		t.Fatal(err)
	}
	snapshot.Clients = snapshot.Clients[:1]
	snapshot.Clients[0].UplinkTotal += 13
	snapshot.Clients[0].DownlinkTotal += 17
	if _, err := ledger.IngestClientContributions(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	if err := service.CheckClientCycles(ctx); err != nil {
		t.Fatal(err)
	}
	newer, err := ledger.GetClientLedger(ctx, "cycle-main")
	if err != nil || newer.Usage.CycleUplink != 13 || newer.Usage.CycleDownlink != 17 {
		t.Fatal("same boundary cleared late delta", newer, err)
	}
	// Close/resume and quota-only saves use current transaction state, preserving progress.
	if _, err := setter.SetClientPolicy(ctx, "cycle-main", d.ClientPolicyPatch{ResetPolicyPresent: true}); err != nil {
		t.Fatal(err)
	}
	closed, err := pr.GetClientCycle(ctx, "cycle-main")
	if err != nil || closed.PlanID != nil || closed.NextResetAt != nil || closed.LastResetAt == nil {
		t.Fatal(closed, err)
	}
	quota = 200
	if _, err := setter.SetClientPolicy(ctx, "cycle-main", d.ClientPolicyPatch{QuotaBytes: &quota}); err != nil {
		t.Fatal(err)
	}
	if _, err := setter.SetClientPolicy(ctx, "cycle-main", d.ClientPolicyPatch{ResetPolicyPresent: true, ResetPolicy: plan}); err != nil {
		t.Fatal(err)
	}
	resumed, err := pr.GetClientCycle(ctx, "cycle-main")
	if err != nil || !resumed.LastResetAt.Equal(*main.LastResetAt) || !resumed.NextResetAt.Equal(*main.NextResetAt) {
		t.Fatal("save moved progress", resumed, err)
	}
	if _, err := ledger.ResetClientCycle(ctx, "cycle-main"); err != nil {
		t.Fatal(err)
	}
	manual, err := pr.GetClientCycle(ctx, "cycle-main")
	if err != nil || !manual.NextResetAt.Equal(*resumed.NextResetAt) {
		t.Fatal("manual moved plan", manual, err)
	}
	// Mix a new fixed plan with retained calendar history through the real setter.
	if kind != "fixed" {
		mixed := &policy.FixedResetPolicy{Kind: "fixed", FirstResetAt: time.Now().UTC().Add(time.Hour), IntervalSeconds: 149}
		if _, err := setter.SetClientPolicy(ctx, "cycle-main", d.ClientPolicyPatch{ResetPolicyPresent: true, ResetPolicy: mixed}); err != nil {
			t.Fatal(err)
		}
		view, err := pr.GetClientCycle(ctx, "cycle-main")
		if err != nil || view.ResetPolicy.Kind != "fixed" || view.LastCycle.PlanID != plan.ID() || view.LastResetAt != nil {
			t.Fatal(view, err)
		}
	}
	t.Logf("kind=%s plan=%s boundary=%s next=%s real_sql_rollback=after-cycle-update late_delta=13/17 usage_empty=null", kind, plan.ID(), main.LastResetAt.Format(time.RFC3339Nano), main.NextResetAt.Format(time.RFC3339Nano))
	// Receipt failure after real commit remains unknown, without a replay.
	if _, err := db.Exec(`CREATE TRIGGER cycle_receipt_abort BEFORE UPDATE ON client_cycle_state WHEN NEW.client_id='cycle-empty' AND NEW.last_cycle IS NOT OLD.last_cycle AND json_extract(NEW.last_cycle,'$.sync_recorded_at') IS NOT NULL BEGIN SELECT RAISE(ABORT,'receipt-write-cause'); END`); err != nil {
		t.Fatal(err)
	}
	// New distinct future plan, introduced through normal setter rather than seeded progress.
	newPlan := *plan
	newPlan.FirstResetAt = time.Now().UTC().Add(80 * time.Millisecond)
	if _, err := setter.SetClientPolicy(ctx, "cycle-empty", d.ClientPolicyPatch{ResetPolicyPresent: true, ResetPolicy: &newPlan}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Until(newPlan.FirstResetAt) + 5*time.Millisecond)
	err = service.CheckClientCycles(ctx)
	if err == nil || !containsError(err, "receipt-write-cause") {
		t.Fatal(err)
	}
	unknown, err := pr.GetClientCycle(ctx, "cycle-empty")
	if err != nil || unknown.LastCycle == nil || unknown.LastCycle.Sync != nil || unknown.LastCycle.SyncRecordedAt != nil || unknown.LastFailure.Phase != "receipt" || !*unknown.LastFailure.ResetCommitted {
		t.Fatal(unknown, err)
	}
	calls := sync.calls
	if err := service.CheckClientCycles(ctx); err != nil {
		t.Fatal(err)
	}
	if calls != sync.calls {
		t.Fatal("replayed unknown F12")
	}
	// Original ordinary F12 success never edits automatic receipt/failure.
	sync.SyncClientEligibility(ctx, "cycle-empty")
	again, err := pr.GetClientCycle(ctx, "cycle-empty")
	if err != nil || !reflect.DeepEqual(unknown.LastCycle, again.LastCycle) || !reflect.DeepEqual(unknown.LastFailure, again.LastFailure) {
		t.Fatal("ordinary sync rewrote cycle", again, err)
	}
	if kind != "fixed" {
		var seq int
		var name, path string
		if err := db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		reopened := openControllerDB(t, path)
		defer reopened.Close()
		r := st.NewRepository(reopened)
		view, err := r.GetClientCycle(ctx, "cycle-empty")
		if err != nil || !reflect.DeepEqual(unknown.LastCycle, view.LastCycle) || !reflect.DeepEqual(unknown.LastFailure, view.LastFailure) {
			t.Fatal("unknown reopened", view, err)
		}
		tx := core.NewTransactor(reopened)
		calls := sync.calls
		if err := d.NewClientCycleService(tx, sc.NewRepository(reopened, tx), r, sync).CheckClientCycles(ctx); err != nil || sync.calls != calls {
			t.Fatal("unknown replayed after reopen", err, sync.calls, calls)
		}
	}
}
func containsError(err error, text string) bool {
	return err != nil && strings.Contains(err.Error(), text)
}

func openClientCycleTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "controller.db"))
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func seedClientCycleTestClient(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	execClientPolicyFixture(t, db, `INSERT INTO clients(id,name,email,vless_uuid,hy2_auth,xray_user_stat_identity,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, id, id, id+"@test", id+"-uuid", id+"-auth", id+"-stat", now, now)
}

func TestCalendarBMissedBoundariesAndReopenedCarrier(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "controller.db")
	db := openControllerDB(t, path)
	if _, e := app.RunControllerMigrations(ctx, db); e != nil {
		t.Fatal(e)
	}
	tx := core.NewTransactor(db)
	r := st.NewRepository(db)
	cr := sc.NewRepository(db, tx)
	sync := &cycleSync{}
	first := time.Date(2020, 1, 31, 4, 5, 6, 123456789, time.UTC)
	for _, kind := range []string{"daily", "weekly", "monthly"} {
		id := "plover-" + kind
		seedClientCycleTestClient(t, db, id)
		p := &policy.FixedResetPolicy{Kind: kind, FirstResetAt: first}
		// Original repository accepts persisted/restored past anchors; the normal
		// administrator setter retains its future-new-plan gate.
		if e := tx.WithTx(ctx, func(tx *sql.Tx) error {
			_, err := r.PutClientPolicyTx(ctx, tx, d.GlobalClientPolicy{ClientID: id, QuotaBytes: 393216, Enabled: true, ResetPolicy: p, RecentResetPolicy: p})
			return err
		}); e != nil {
			t.Fatal(e)
		}
		if _, e := st.NewContributionRepository(db).IngestClientContributions(ctx, contract.TrafficContributionSnapshot{NodeID: "plover", Source: "persisted_node_counters", Clients: []contract.DirectionalTrafficObservation{{ScopeID: id, UplinkTotal: 19, DownlinkTotal: 29, UpdatedAt: first}}}); e != nil {
			t.Fatal(e)
		}
	}
	s := d.NewClientCycleService(tx, cr, r, sync)
	before := time.Now().UTC()
	if e := s.CheckClientCycles(ctx); e != nil {
		t.Fatal(e)
	}
	after := time.Now().UTC()
	views := map[string]d.ClientCycleView{}
	for _, kind := range []string{"daily", "weekly", "monthly"} {
		id := "plover-" + kind
		v, e := r.GetClientCycle(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		expected, ok := v.ResetPolicy.LatestDue(before)
		end, _ := v.ResetPolicy.LatestDue(after)
		next, e := v.ResetPolicy.Next(expected)
		if !ok || e != nil || !expected.Equal(end) || v.LastResetAt == nil || !v.LastResetAt.Equal(expected) || !v.NextResetAt.Equal(next) || v.LastCycle.SyncRecordedAt == nil {
			t.Fatal(v, e)
		}
		views[id] = v
		var plan, state string
		if e = db.QueryRow(`SELECT reset_policy FROM client_quota_policies WHERE client_id=?`, id).Scan(&plan); e != nil {
			t.Fatal(e)
		}
		if e = db.QueryRow(`SELECT json_object('next',next_reset_at,'last',last_reset_at,'committed',last_committed_at,'result',json(last_cycle)) FROM client_cycle_state WHERE client_id=?`, id).Scan(&state); e != nil {
			t.Fatal(e)
		}
		t.Logf("real original SQLite kind=%s plan=%s state=%s", kind, plan, state)
	}
	if e := db.Close(); e != nil {
		t.Fatal(e)
	}
	db = openControllerDB(t, path)
	defer db.Close()
	r = st.NewRepository(db)
	for id, original := range views {
		v, e := r.GetClientCycle(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		v.ReadAt = original.ReadAt
		if !reflect.DeepEqual(original, v) {
			t.Fatal("reopened state carrier", id, v)
		}
	}
	// A repeated normal check on the reopened database retains all committed facts.
	tx = core.NewTransactor(db)
	cr = sc.NewRepository(db, tx)
	sync.calls = 0
	s = d.NewClientCycleService(tx, cr, r, sync)
	if e := s.CheckClientCycles(ctx); e != nil || sync.calls != 0 {
		t.Fatal("replayed reopened carrier", e, sync.calls)
	}
}
