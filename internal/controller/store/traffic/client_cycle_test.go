package traffic_test

import (
	"context"
	"encoding/json"
	"errors"
	p "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
	"path/filepath"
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
	plan := p.FixedResetPolicy{Kind: "fixed", FirstResetAt: now.Add(-time.Hour), IntervalSeconds: 61}
	planID := plan.ID()
	c := d.ClientCycle{ClientID: "client-a", PlanID: planID, ResetAt: plan.FirstResetAt, CommittedAt: now, Sync: &d.ClientEligibilitySyncResult{ClientID: "client-a", PolicyID: p.EligibilityContentID(p.ClientEligibility{ClientID: "client-a", Eligible: true}), Nodes: []d.PerNodeEnforcementResult{}}, SyncRecordedAt: &now}
	raw, _ := json.Marshal(c)
	current := p.FixedResetPolicy{Kind: "fixed", FirstResetAt: now.Add(time.Hour), IntervalSeconds: 71}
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
