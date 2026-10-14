package trafficpolicy_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

func TestScheduledResetAtomicProgressAndSamePlan(t *testing.T) {
	ctx := context.Background()
	db, err := core.OpenStateDB(t.TempDir() + "/state.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	meta := core.NewMetaRepository(db)
	if err = meta.SetMeta(core.NodeIDMetaKey, "n"); err != nil {
		t.Fatal(err)
	}
	repo := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: "n"}
	if _, err = repo.AddDelta(scope, counters.TrafficDelta{Uplink: 10, Downlink: 20}, 30, 10, 20, "boot"); err != nil {
		t.Fatal(err)
	}
	store := statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db))
	anchor := time.Date(2026, 10, 14, 12, 30, 0, 0, time.UTC)
	p := &trafficpolicy.FixedResetPolicy{Kind: "fixed", FirstResetAt: anchor, IntervalSeconds: 149}
	r := trafficpolicy.NodeQuotaRequest{NodeID: "n", ReceivedNodeQuota: trafficpolicy.ReceivedNodeQuota{NodeQuotaBytes: 50, NodeUsageMode: trafficpolicy.NodeUsageModeOutboundOnly, ResetPolicy: p, ResetPolicyPresent: true}}
	r.PolicyID = trafficpolicy.NodeQuotaContentID(50, r.NodeUsageMode, p)
	if err = store.SaveNodeQuota(ctx, r); err != nil {
		t.Fatal(err)
	}
	before, _ := repo.Get(scope)
	if _, err = db.Exec(`CREATE TRIGGER fail_cycle BEFORE UPDATE ON node_meta WHEN NEW.key='traffic.node_a_cycle' BEGIN SELECT RAISE(ABORT,'proof progress failure after counter write'); END`); err != nil {
		t.Fatal(err)
	}
	c, err := quota.ProcessScheduledResets(ctx, db, "n", anchor.Add(time.Second))
	if err == nil || !strings.Contains(err.Error(), "proof progress failure") || c != nil {
		t.Fatalf("%+v %v", c, err)
	}
	after, _ := repo.Get(scope)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("counter did not rollback: %+v %+v", before, after)
	}
	if _, err = db.Exec(`DROP TRIGGER fail_cycle`); err != nil {
		t.Fatal(err)
	}
	c, err = quota.ProcessScheduledResets(ctx, db, "n", anchor.Add(time.Second))
	if err != nil || c == nil || *c.Execution != "pending" {
		t.Fatalf("%+v %v", c, err)
	}
	cleared, _ := repo.Get(scope)
	if cleared.CycleUsage != 0 || cleared.UplinkTotal != before.UplinkTotal || cleared.LastRawDownlink != before.LastRawDownlink || cleared.XrayBootID != before.XrayBootID {
		t.Fatal(cleared)
	}
	if err = quota.SaveScheduledExecution(ctx, db, *c, "unavailable", "source"); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.AddDelta(scope, counters.TrafficDelta{Uplink: 1, Downlink: 2}, 2, 11, 22, "boot"); err != nil {
		t.Fatal(err)
	}
	oldLast := *c.LastResetAt
	r.NodeQuotaBytes++
	r.PolicyID = trafficpolicy.NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode, p)
	if err = store.SaveNodeQuota(ctx, r); err != nil {
		t.Fatal(err)
	}
	if c, err = quota.ProcessScheduledResets(ctx, db, "n", anchor.Add(5*time.Second)); err != nil || c != nil {
		t.Fatalf("same boundary %+v %v", c, err)
	}
	legacy := r
	legacy.ResetPolicyPresent = false
	legacy.ResetPolicy = nil
	legacy.PolicyID = trafficpolicy.NodeQuotaContentID(legacy.NodeQuotaBytes, legacy.NodeUsageMode)
	if err = store.SaveNodeQuota(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	observation, err := store.NodeACycleObservation(ctx, "n", anchor.Add(6*time.Second))
	if err != nil || observation.ResetPolicy == nil || !observation.LastResetAt.Equal(oldLast) || *observation.Execution != "unavailable" {
		t.Fatalf("%+v %v", observation, err)
	}
	r.ResetPolicy = nil
	r.PolicyID = trafficpolicy.NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode, nil)
	if err = store.SaveNodeQuota(ctx, r); err != nil {
		t.Fatal(err)
	}
	observation, err = store.NodeACycleObservation(ctx, "n", anchor)
	if err != nil || observation.ResetPolicy != nil || observation.NextResetAt != nil || observation.LastResetAt == nil {
		t.Fatalf("%+v %v", observation, err)
	}
	r.ResetPolicy = p
	r.PolicyID = trafficpolicy.NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode, p)
	if err = store.SaveNodeQuota(ctx, r); err != nil {
		t.Fatal(err)
	}
	c, err = quota.ProcessScheduledResets(ctx, db, "n", anchor.Add(4*149*time.Second+time.Second))
	if err != nil || c == nil || !c.LastResetAt.Equal(anchor.Add(4*149*time.Second)) {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err = meta.GetMeta(counters.NodeCycleEpochKey); err == nil {
		t.Fatal("automatic reset changed manual epoch")
	}
	if _, err = repo.ResetCycle(scope, anchor.Add(4*149*time.Second+2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err = core.WithStateTx(db, func(tx *sql.Tx) error {
		v, e := statepolicy.ReadNodeCycleTx(ctx, tx)
		if e != nil {
			return e
		}
		a, _ := json.Marshal(v)
		b, _ := json.Marshal(c)
		if string(a) != string(b) {
			t.Errorf("manual changed progress %s %s", a, b)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// An absent exact counter must fail without fabricating zero or advancing.
	beforeMissing, err := meta.GetMeta(statepolicy.NodeCycleKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DELETE FROM traffic_counters WHERE scope_type='node' AND scope_id='n'`); err != nil {
		t.Fatal(err)
	}
	if advanced, failure := quota.ProcessScheduledResets(ctx, db, "n", anchor.Add(5*149*time.Second)); failure == nil || advanced != nil {
		t.Fatalf("missing exact counter: %+v %v", advanced, failure)
	}
	afterMissing, err := meta.GetMeta(statepolicy.NodeCycleKey)
	if err != nil || afterMissing != beforeMissing {
		t.Fatalf("missing counter advanced progress %s %v", afterMissing, err)
	}

}
