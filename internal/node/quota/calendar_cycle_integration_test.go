package quota_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	sp "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

func TestCalendarARealSQLite(t *testing.T) {
	ctx := context.Background()
	path := t.TempDir() + "/state.db"
	db, e := core.OpenStateDB(path)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { db.Close() }()
	if _, e = core.MigrateStateDB(db); e != nil {
		t.Fatal(e)
	}
	meta := core.NewMetaRepository(db)
	if e = meta.SetMeta(core.NodeIDMetaKey, "plover"); e != nil {
		t.Fatal(e)
	}
	store := sp.NewEligibilityStore(meta, sp.NewRepository(db))
	repo := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: "plover"}
	first := time.Date(2027, 1, 31, 4, 5, 6, 123456789, time.UTC)
	p := &policy.FixedResetPolicy{Kind: "monthly", FirstResetAt: first}
	save := func(plan *policy.FixedResetPolicy) {
		t.Helper()
		r := policy.NodeQuotaRequest{NodeID: "plover", ReceivedNodeQuota: policy.ReceivedNodeQuota{NodeQuotaBytes: 524288, NodeUsageMode: policy.NodeUsageModeSumInOut, ResetPolicy: plan, ResetPolicyPresent: true}}
		r.PolicyID = policy.NodeQuotaContentID(r.NodeQuotaBytes, r.NodeUsageMode, plan)
		if e = store.SaveNodeQuota(ctx, r); e != nil {
			t.Fatal(e)
		}
	}
	save(p)
	before, e := repo.AddDelta(scope, counters.TrafficDelta{Uplink: 19, Downlink: 29}, 48, 19, 29, "plover-boot")
	if e != nil {
		t.Fatal(e)
	}
	other := counters.TrafficScope{Type: "client", ID: "plover-user"}
	otherBefore, e := repo.AddDelta(other, counters.TrafficDelta{Uplink: 7, Downlink: 11}, 18, 7, 11, "plover-boot")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`CREATE TRIGGER calendar_abort BEFORE UPDATE ON node_meta WHEN NEW.key='traffic.node_a_cycle' AND json_extract(NEW.value,'$.last_reset_at') IS NOT NULL BEGIN SELECT CASE WHEN (SELECT cycle_usage FROM traffic_counters WHERE scope_type='node' AND scope_id='plover')=0 THEN RAISE(ABORT,'after-real-counter-write') ELSE RAISE(ABORT,'counter-not-written') END; END`); e != nil {
		t.Fatal(e)
	}
	now := time.Date(2027, 6, 15, 0, 0, 0, 0, time.UTC)
	if c, e := quota.ProcessScheduledResets(ctx, db, "plover", now); c != nil || e == nil || !strings.Contains(e.Error(), "after-real-counter-write") {
		t.Fatal(c, e)
	}
	after, e := repo.Get(scope)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("rollback", before, after, e)
	}
	if _, e = db.Exec(`DROP TRIGGER calendar_abort`); e != nil {
		t.Fatal(e)
	}
	c, e := quota.ProcessScheduledResets(ctx, db, "plover", now)
	if e != nil || c == nil || c.LastResetAt.Format(time.RFC3339Nano) != "2027-05-31T04:05:06.123456789Z" || c.NextResetAt.Format(time.RFC3339Nano) != "2027-06-30T04:05:06.123456789Z" || *c.Execution != "pending" {
		t.Fatal(c, e)
	}
	after, e = repo.Get(scope)
	if e != nil || after.CycleUsage != 0 || after.UplinkTotal != before.UplinkTotal || after.DownlinkTotal != before.DownlinkTotal || after.LastRawUplink != before.LastRawUplink || after.LastRawDownlink != before.LastRawDownlink || after.XrayBootID != before.XrayBootID {
		t.Fatal(after, e)
	}
	otherAfter, e := repo.Get(other)
	if e != nil || !reflect.DeepEqual(otherBefore, otherAfter) {
		t.Fatal("other scope", otherAfter, e)
	}
	if e = quota.SaveScheduledExecution(ctx, db, *c, "unavailable", "source"); e != nil {
		t.Fatal(e)
	}
	if _, e = repo.AddDelta(scope, counters.TrafficDelta{Uplink: 13, Downlink: 17}, 30, 32, 46, "plover-boot"); e != nil {
		t.Fatal(e)
	}
	save(nil)
	save(p)
	if c, e = quota.ProcessScheduledResets(ctx, db, "plover", now); e != nil || c != nil {
		t.Fatal("same boundary", c, e)
	}
	if c, e = quota.ProcessScheduledResets(ctx, db, "plover", first); e != nil || c != nil {
		t.Fatal("clock rollback", c, e)
	}
	obs, e := store.NodeACycleObservation(ctx, "plover", now)
	if e != nil || *obs.Execution != "unavailable" {
		t.Fatal(obs, e)
	}
	raw, _ := json.Marshal(obs)
	t.Logf("A raw observation: %s", raw)
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	db, e = core.OpenStateDB(path)
	if e != nil {
		t.Fatal(e)
	}
	store = sp.NewEligibilityStore(core.NewMetaRepository(db), sp.NewRepository(db))
	repo = counters.NewCounterRepo(db)
	reopened, e := store.NodeACycleObservation(ctx, "plover", now)
	if e != nil || !reflect.DeepEqual(obs, reopened) {
		t.Fatal("reopen", reopened, e)
	}
	after, e = repo.Get(scope)
	if e != nil || after.CycleUsage != 30 {
		t.Fatal(after, e)
	}
	// The original restore carrier preserves every measured counter and traffic
	// metadata entry, including the received two-key plan and committed result.
	doc := policy.TrafficPolicyDocument{NodeUsageMode: policy.NodeUsageModeSumInOut, ClientIdentities: []policy.ClientTrafficIdentity{}, InboundIdentities: []policy.TaggedTrafficIdentity{}, OutboundIdentities: []policy.TaggedTrafficIdentity{}}
	if e = sp.NewRepository(db).ReplaceCurrentTrafficPolicy(ctx, doc); e != nil {
		t.Fatal(e)
	}
	candidatePath := t.TempDir() + "/candidate.db"
	candidate, e := core.OpenStateDB(candidatePath)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = core.MigrateStateDB(candidate); e != nil {
		t.Fatal(e)
	}
	if e = core.NewMetaRepository(candidate).SetMeta(core.NodeIDMetaKey, "plover"); e != nil {
		t.Fatal(e)
	}
	if e = sp.NewRepository(candidate).ReplaceCurrentTrafficPolicy(ctx, doc); e != nil {
		t.Fatal(e)
	}
	if e = candidate.Close(); e != nil {
		t.Fatal(e)
	}
	if e = events.PreserveCurrentFacts(ctx, path, candidatePath); e != nil {
		t.Fatal(e)
	}
	candidate, e = core.OpenStateDB(candidatePath)
	if e != nil {
		t.Fatal(e)
	}
	defer candidate.Close()
	preserved, e := sp.NewEligibilityStore(core.NewMetaRepository(candidate), sp.NewRepository(candidate)).NodeACycleObservation(ctx, "plover", now)
	if e != nil || !reflect.DeepEqual(obs, preserved) {
		t.Fatal("restore plan carrier", preserved, e)
	}
	for _, scope := range []counters.TrafficScope{scope, other} {
		a, err := repo.Get(scope)
		b, err2 := counters.NewCounterRepo(candidate).Get(scope)
		if err != nil || err2 != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("restore measured counters", a, b, err, err2)
		}
	}
	var currentMeta, candidateMeta string
	if e = db.QueryRow(`SELECT json_group_array(json_array(key,value,updated_at)) FROM (SELECT * FROM node_meta WHERE key LIKE 'traffic.%' ORDER BY key)`).Scan(&currentMeta); e != nil {
		t.Fatal(e)
	}
	if e = candidate.QueryRow(`SELECT json_group_array(json_array(key,value,updated_at)) FROM (SELECT * FROM node_meta WHERE key LIKE 'traffic.%' ORDER BY key)`).Scan(&candidateMeta); e != nil || currentMeta != candidateMeta {
		t.Fatal("traffic metadata carrier", currentMeta, candidateMeta, e)
	}
	t.Logf("PreserveCurrentFacts original carrier: %s", candidateMeta)
	// The original reader and due provider consume all kinds; fixed remains mixed.
	for _, kind := range []string{"daily", "weekly", "fixed"} {
		p = &policy.FixedResetPolicy{Kind: kind, FirstResetAt: now}
		if kind == "fixed" {
			p.IntervalSeconds = 149
		}
		save(p)
		if c, e = quota.ProcessScheduledResets(ctx, db, "plover", now); e != nil || c == nil {
			t.Fatal(kind, c, e)
		}
	}
	if _, e = db.Exec(`DELETE FROM traffic_counters WHERE scope_type='node' AND scope_id='plover'`); e != nil {
		t.Fatal(e)
	}
	p = &policy.FixedResetPolicy{Kind: "daily", FirstResetAt: now.AddDate(0, 0, 1)}
	save(p)
	if c, e = quota.ProcessScheduledResets(ctx, db, "plover", p.FirstResetAt); e == nil || c != nil {
		t.Fatal("missing counter", c, e)
	}
	var count int
	if e = db.QueryRow(`SELECT COUNT(*) FROM traffic_counters WHERE scope_type='node'`).Scan(&count); e != nil || count != 0 {
		t.Fatal("fabricated counter", count, e)
	}
}
