//go:build linux

package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

// The production owner must commit before its blocked/source gates, and a
// failed outcome write must leave pending without re-clearing new usage.
func TestScheduledOwnerBlockedAndOutcomeFailure(t *testing.T) {
	testScheduledOwnerBlockedAndOutcomeFailure(t, "fixed")
}
func TestCalendarScheduledOwnerBlockedAndOutcomeFailure(t *testing.T) {
	for _, kind := range []string{"daily", "weekly", "monthly"} {
		t.Run(kind, func(t *testing.T) { testScheduledOwnerBlockedAndOutcomeFailure(t, kind) })
	}
}
func testScheduledOwnerBlockedAndOutcomeFailure(t *testing.T, kind string) {
	db, e := core.OpenStateDB(t.TempDir() + "/state.db")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = core.MigrateStateDB(db); e != nil {
		t.Fatal(e)
	}
	meta := core.NewMetaRepository(db)
	if e = meta.SetMeta(core.NodeIDMetaKey, "n"); e != nil {
		t.Fatal(e)
	}
	store := statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db))
	p := &policy.FixedResetPolicy{Kind: kind, FirstResetAt: time.Now().UTC().Add(-time.Second)}
	if kind == "fixed" {
		p.IntervalSeconds = 86400
	}
	r := policy.NodeQuotaRequest{NodeID: "n", ReceivedNodeQuota: policy.ReceivedNodeQuota{NodeQuotaBytes: 50, NodeUsageMode: policy.NodeUsageModeOutboundOnly, ResetPolicy: p, ResetPolicyPresent: true}}
	r.PolicyID = policy.NodeQuotaContentID(50, r.NodeUsageMode, p)
	if e = store.SaveNodeQuota(context.Background(), r); e != nil {
		t.Fatal(e)
	}
	repo := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: "n"}
	if _, e = repo.AddDelta(scope, counters.TrafficDelta{Downlink: 20}, 20, 0, 20, "boot"); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`CREATE TRIGGER proof_result_failure BEFORE UPDATE ON node_meta WHEN NEW.key='traffic.node_a_cycle' AND json_extract(NEW.value,'$.execution') != 'pending' BEGIN SELECT RAISE(ABORT,'proof-result-write-failure'); END`); e != nil {
		t.Fatal(e)
	}
	o := &trafficRuntime{db: db, nodeID: "n"}
	blocked := true
	var window *trafficWindow
	result := o.scheduledTick(context.Background(), &window, &blocked)
	if result.Phase != "reset_result" || result.err == nil || !strings.Contains(result.err.Error(), "proof-result-write-failure") || !blocked {
		t.Fatalf("%+v error=%v blocked=%v", result, result.err, blocked)
	}
	counter, _ := repo.Get(scope)
	if counter.CycleUsage != 0 || counter.LastRawDownlink != 20 {
		t.Fatal(counter)
	}
	raw, e := meta.GetMeta(statepolicy.NodeCycleKey)
	if e != nil {
		t.Fatal(e)
	}
	var c statepolicy.NodeCycleState
	if e = json.Unmarshal([]byte(raw), &c); e != nil || c.Execution == nil || *c.Execution != "pending" {
		t.Fatalf("%s %v", raw, e)
	}
	if _, e = repo.AddDelta(scope, counters.TrafficDelta{Downlink: 7}, 7, 0, 27, "boot"); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`DROP TRIGGER proof_result_failure`); e != nil {
		t.Fatal(e)
	}
	result = o.scheduledTick(context.Background(), &window, &blocked)
	if result.Phase != "owner" || !blocked {
		t.Fatalf("%+v", result)
	}
	after, _ := repo.Get(scope)
	if after.CycleUsage != 7 {
		t.Fatal(after)
	}
	afterRaw, _ := meta.GetMeta(statepolicy.NodeCycleKey)
	if afterRaw != raw {
		t.Fatalf("pending overwritten %s", afterRaw)
	}
}
