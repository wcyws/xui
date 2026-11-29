package traffic_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	p "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	d "github.com/wcyws/xui/internal/controller/traffic"
)

func TestClientSyncStoredShapeAssociationReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sync.db")
	db := openControllerDB(t, path)
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	r := st.NewRepository(db)
	at := time.Date(2026, 10, 23, 1, 2, 3, 123456789, time.UTC)
	e := p.ReceivedEligibility{ClientID: "exact", Eligible: true}
	e.PolicyID = p.EligibilityContentID(e.Eligibility())
	a := d.ClientSyncAttempt{AttemptID: "unique", AttemptedAt: at, Eligibility: &e, TargetNodeIDs: []string{"old-target"}, Sync: &d.ClientEligibilitySyncResult{ClientID: "exact", PolicyID: e.PolicyID, Nodes: []d.PerNodeEnforcementResult{{NodeID: "old-target", Received: &p.EligibilityResponse{NodeID: "old-target", ClientID: "exact", PolicyID: e.PolicyID, Saved: true, Applicability: "not_applicable", Execution: "not_applicable"}}}}, SyncRecordedAt: &at}
	if err := r.BeginClientSync(ctx, "exact", a); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openControllerDB(t, path)
	defer db.Close()
	r = st.NewRepository(db)
	got, err := r.GetClientSyncAttempt(ctx, "exact")
	if err != nil || !reflect.DeepEqual(got, &a) {
		t.Fatal(got, err)
	}
	for _, coreType := range []string{"xray", "sing-box"} {
		t.Run(coreType, func(t *testing.T) {
			receipt := a.Sync.Nodes[0].Received
			receipt.Applicability, receipt.Execution = "applicable", "complete"
			receipt.Enforcement = &p.EligibilityEnforcement{
				NodeID: "old-target", RevisionID: "running", CoreType: coreType, CoreBootID: "boot",
				Complete: true, Actions: []p.EligibilityAction{}, Recorded: []p.EligibilityRecord{},
			}
			if err := r.FinishClientSync(ctx, "exact", a); err != nil {
				t.Fatal(err)
			}
			got, err := r.GetClientSyncAttempt(ctx, "exact")
			if err != nil || !reflect.DeepEqual(got, &a) {
				t.Fatal(got, err)
			}
		})
	}
	raw, _ := json.Marshal(a)
	cases := map[string]func(map[string]any){
		"missing field":                          func(v map[string]any) { delete(v, "target_node_ids") },
		"attempt association":                    func(v map[string]any) { v["attempt_id"] = "other" },
		"eligibility association":                func(v map[string]any) { v["eligibility"].(map[string]any)["client_id"] = "other" },
		"unknown eligibility with known targets": func(v map[string]any) { v["eligibility"] = nil; v["sync"] = nil; v["sync_recorded_at"] = nil },
		"target association":                     func(v map[string]any) { v["target_node_ids"] = []string{"new-target"} },
		"duplicate targets":                      func(v map[string]any) { v["target_node_ids"] = []string{"old-target", "old-target"} },
		"Node association": func(v map[string]any) {
			v["sync"].(map[string]any)["nodes"].([]any)[0].(map[string]any)["received"].(map[string]any)["node_id"] = "other"
		},
		"unsafe extra": func(v map[string]any) {
			v["sync"].(map[string]any)["nodes"].([]any)[0].(map[string]any)["received"].(map[string]any)["raw"] = "must not leak"
		},
		"result missing recorded time": func(v map[string]any) { v["sync_recorded_at"] = nil },
		"unknown with receipt":         func(v map[string]any) { v["sync"] = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			var v map[string]any
			json.Unmarshal(raw, &v)
			mutate(v)
			bad, _ := json.Marshal(v)
			if _, err := db.Exec(`UPDATE client_sync_state SET attempt=?`, string(bad)); err != nil {
				t.Fatal(err)
			}
			if got, err := r.GetClientSyncAttempt(ctx, "exact"); err == nil || got != nil {
				t.Fatal("corrupt public facts accepted", got, err)
			}
		})
	}
	db.Exec(`UPDATE client_sync_state SET attempt='!'`)
	_, err = r.GetClientSyncAttempt(ctx, "exact")
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatal("original decode cause lost", err)
	}
	db.Exec(`UPDATE client_sync_state SET attempt=?`, string(raw))
	if _, err = r.GetClientSyncAttempt(ctx, "exact"); err != nil {
		t.Fatal("explicit repair unreadable", err)
	}
}
