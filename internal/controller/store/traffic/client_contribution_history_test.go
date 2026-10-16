package traffic_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	contract "github.com/wcyws/xui/internal/contracts/traffic"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	clients "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	store "github.com/wcyws/xui/internal/controller/store/traffic"
	domain "github.com/wcyws/xui/internal/controller/traffic"
	"modernc.org/sqlite"
)

func TestClientContributionHistoryAtomicBookingAndResetOrder(t *testing.T) {
	ctx := context.Background()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "history.db"))
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	ledger := store.NewContributionRepository(db)
	from := time.Now().UTC().Add(-time.Minute)
	q := domain.ClientContributionHistoryRange{From: from, To: from.Add(time.Hour), Limit: 500}
	read := func() domain.ClientContributionHistoryPage {
		t.Helper()
		p, e := ledger.QueryClientContributionHistory(ctx, q)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	at := time.Date(2020, 1, 2, 3, 4, 5, 123456789, time.FixedZone("old", 8*3600))
	snapshot := contract.TrafficContributionSnapshot{NodeID: "historic-node-a", Source: "original-source", Clients: []contract.DirectionalTrafficObservation{
		{ScopeID: "historic-client", UplinkTotal: 9007199254741017, DownlinkTotal: 0, UpdatedAt: at},
		{ScopeID: "zero", UpdatedAt: at},
	}}
	first, e := ledger.IngestClientContributions(ctx, snapshot)
	if e != nil {
		t.Fatal(e)
	}
	p := read()
	if len(p.Events) != 1 || p.Events[0].UplinkDelta != 9007199254741017 || p.Events[0].DownlinkDelta != 0 || !p.Events[0].ReceivedAt.Equal(first.ReceivedAt) || !p.Events[0].SourceUpdatedAt.Equal(at) {
		t.Fatal(p)
	}
	before, _ := ledger.GetClientLedger(ctx, "historic-client")
	if _, e = ledger.IngestClientContributions(ctx, snapshot); e != nil {
		t.Fatal(e)
	}
	snapshot.Clients[0].UplinkTotal--
	if _, e = ledger.IngestClientContributions(ctx, snapshot); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(read().Events, p.Events) {
		t.Fatal("duplicate/older report appended")
	}
	// Abort after watermark and usage have both been written, on the second
	// event, so the earlier event from this same snapshot must also roll back.
	_, e = db.Exec(`CREATE TRIGGER history_abort BEFORE INSERT ON client_contribution_history WHEN NEW.client_id='reject' BEGIN SELECT CASE WHEN (SELECT lifetime_uplink FROM client_traffic_usage WHERE client_id='reject')=7 THEN RAISE(ABORT,'after-usage-history-abort') ELSE RAISE(ABORT,'usage-was-not-written') END; END`)
	if e != nil {
		t.Fatal(e)
	}
	snapshot.Clients = []contract.DirectionalTrafficObservation{{ScopeID: "historic-client", UplinkTotal: 9007199254741020, DownlinkTotal: 9, UpdatedAt: at}, {ScopeID: "reject", UplinkTotal: 7, UpdatedAt: at}}
	cr := clients.NewRepository(db, core.NewTransactor(db))
	policies := store.NewRepository(db)
	// Real F12 has no policy. Its eligibility failure must not replace the SQL
	// cause on an aborted F11; after commit it must retain all booked facts.
	syncer := domain.NewEligibilitySynchronizer(domain.NewClientEligibilityService(policies, ledger), domain.NewClientNodeReader(cr, ledger), nil)
	coordinator := domain.NewContributionCoordinator(ledger, syncer)
	failed, e := coordinator.IngestClientContributions(ctx, snapshot)
	var se *sqlite.Error
	if e == nil || !strings.Contains(e.Error(), "after-usage-history-abort") || !errors.As(e, &se) || !reflect.DeepEqual(failed, domain.GlobalUsageUpdate{}) {
		t.Fatal(failed, e)
	}
	after, _ := ledger.GetClientLedger(ctx, "historic-client")
	rejected, _ := ledger.GetClientLedger(ctx, "reject")
	if !reflect.DeepEqual(before, after) || rejected.Usage != nil || len(rejected.Watermarks) != 0 || !reflect.DeepEqual(p.Events, read().Events) {
		t.Fatal("partial transaction", after, rejected)
	}
	if _, e = db.Exec(`DROP TRIGGER history_abort`); e != nil {
		t.Fatal(e)
	}
	committed, e := coordinator.IngestClientContributions(ctx, snapshot)
	if e == nil || !committed.Ingested || len(committed.Contribution.Updates) != 2 || len(committed.ClientResults) != 2 || len(read().Events) != 3 {
		t.Fatal(committed, e)
	}
	duplicate, e := coordinator.IngestClientContributions(ctx, snapshot)
	if e == nil || !duplicate.Ingested || len(duplicate.Contribution.Updates) != 0 || len(duplicate.ClientResults) != 2 || len(read().Events) != 3 {
		t.Fatal("duplicate must still reach real missing-policy F12", duplicate, e)
	}
	// Manual reset and the public automatic commit seam only clear cycle.
	events := read().Events
	before, _ = ledger.GetClientLedger(ctx, "historic-client")
	if _, e = ledger.ResetClientCycle(ctx, "historic-client"); e != nil {
		t.Fatal(e)
	}
	after, _ = ledger.GetClientLedger(ctx, "historic-client")
	if after.Usage.CycleUplink != 0 || after.Usage.CycleDownlink != 0 || after.Usage.LifetimeUplink != before.Usage.LifetimeUplink || !reflect.DeepEqual(after.Watermarks, before.Watermarks) || !reflect.DeepEqual(events, read().Events) {
		t.Fatal("manual changed history")
	}
	snapshot.Clients = snapshot.Clients[:1]
	snapshot.Clients[0].UplinkTotal += 5
	if _, e = ledger.IngestClientContributions(ctx, snapshot); e != nil {
		t.Fatal(e)
	}
	after, _ = ledger.GetClientLedger(ctx, "historic-client")
	if after.Usage.CycleUplink != 5 {
		t.Fatal(after)
	}
	// The due production repository seam is exercised in the same real tx;
	// schedule selection and unchanged Core enforcement belong to #2050.
	plan := policy.FixedResetPolicy{Kind: "fixed", FirstResetAt: time.Now().UTC(), IntervalSeconds: 61}
	if _, e = db.Exec(`INSERT INTO client_cycle_state(client_id,progress_plan_id,next_reset_at) VALUES(?,?,?)`, "historic-client", plan.ID(), plan.FirstResetAt.Format(time.RFC3339Nano)); e != nil {
		t.Fatal(e)
	}
	events = read().Events
	c := &domain.ClientCycle{ClientID: "historic-client", PlanID: plan.ID(), ResetAt: plan.FirstResetAt, CommittedAt: time.Now().UTC()}
	e = core.NewTransactor(db).WithTx(ctx, func(tx *sql.Tx) error {
		return policies.CommitClientCycleTx(ctx, tx, c, plan.FirstResetAt.Add(61*time.Second))
	})
	if e != nil {
		t.Fatal(e)
	}
	after, _ = ledger.GetClientLedger(ctx, "historic-client")
	if after.Usage.CycleUplink != 0 || after.Usage.CycleDownlink != 0 || !reflect.DeepEqual(events, read().Events) {
		t.Fatal("due changed history", after)
	}
	snapshot.Clients[0].DownlinkTotal += 11
	if _, e = ledger.IngestClientContributions(ctx, snapshot); e != nil {
		t.Fatal(e)
	}
	after, _ = ledger.GetClientLedger(ctx, "historic-client")
	if after.Usage.CycleUplink != 0 || after.Usage.CycleDownlink != 11 || after.Usage.LifetimeUplink != before.Usage.LifetimeUplink+5 {
		t.Fatal("late source not in current cycle", after)
	}
}

func TestClientContributionHistoryStableCursorAndReadFailures(t *testing.T) {
	ctx := context.Background()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "page.db"))
	defer db.Close()
	if _, e := app.RunControllerMigrations(ctx, db); e != nil {
		t.Fatal(e)
	}
	r := store.NewContributionRepository(db)
	at := time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)
	insert := func(received time.Time) {
		t.Helper()
		_, e := db.Exec(`INSERT INTO client_contribution_history(node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at) VALUES('old-node','old-client',1,0,'source',?,?)`, at.Format(domain.ClientContributionHistoryTimeLayout), received.Format(domain.ClientContributionHistoryTimeLayout))
		if e != nil {
			t.Fatal(e)
		}
	}
	insert(at.Add(10 * time.Nanosecond))
	insert(at.Add(10 * time.Nanosecond))
	insert(at.Add(time.Second))
	q := domain.ClientContributionHistoryRange{From: at, To: at.Add(time.Second), Limit: 1}
	p, e := r.QueryClientContributionHistory(ctx, q)
	if e != nil || p.Next == nil || p.UpperID != 2 || p.Events[0].EventID != 1 {
		t.Fatal(p, e)
	}
	// Submitted later, but received before the initial cursor within the range.
	insert(at.Add(5 * time.Nanosecond))
	insert(at.Add(-time.Nanosecond))
	q.UpperID = &p.UpperID
	q.After = p.Next
	next, e := r.QueryClientContributionHistory(ctx, q)
	if e != nil || next.Next != nil || len(next.Events) != 1 || next.Events[0].EventID != 2 {
		t.Fatal(next, e)
	}
	q.UpperID = nil
	q.After = nil
	q.Limit = 500
	all, e := r.QueryClientContributionHistory(ctx, q)
	if e != nil || len(all.Events) != 3 || all.Events[0].EventID != 4 {
		t.Fatal(all, e)
	}
	var before, after int
	db.QueryRow(`SELECT total_changes()`).Scan(&before)
	if _, e = r.QueryClientContributionHistory(ctx, q); e != nil {
		t.Fatal(e)
	}
	db.QueryRow(`SELECT total_changes()`).Scan(&after)
	if before != after {
		t.Fatal("reader wrote")
	}
	if _, e = db.Exec(`UPDATE client_contribution_history SET source_updated_at='broken' WHERE event_id=2`); e != nil {
		t.Fatal(e)
	}
	bad, e := r.QueryClientContributionHistory(ctx, q)
	var parse *time.ParseError
	if !errors.As(e, &parse) || !reflect.DeepEqual(bad, domain.ClientContributionHistoryPage{}) {
		t.Fatal(bad, e)
	}
	if _, e = db.Exec(`ALTER TABLE client_contribution_history RENAME TO missing_history`); e != nil {
		t.Fatal(e)
	}
	bad, e = r.QueryClientContributionHistory(ctx, q)
	var sq *sqlite.Error
	if !errors.As(e, &sq) || !reflect.DeepEqual(bad, domain.ClientContributionHistoryPage{}) {
		t.Fatal(bad, e)
	}
	if _, e = db.Exec(`ALTER TABLE missing_history RENAME TO client_contribution_history`); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE client_contribution_history SET source_updated_at=?`, at.Format(domain.ClientContributionHistoryTimeLayout)); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE schema_migrations SET applied_at='bad' WHERE version=2017`); e != nil {
		t.Fatal(e)
	}
	if _, e = r.QueryClientContributionHistory(ctx, q); !errors.As(e, &parse) {
		t.Fatal(e)
	}
	if _, e = db.Exec(`DELETE FROM schema_migrations WHERE version=2017`); e != nil {
		t.Fatal(e)
	}
	if _, e = r.QueryClientContributionHistory(ctx, q); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
}
