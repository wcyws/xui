package traffic_test

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
)

func TestResetClientCyclePreservesLedgerAndLateContributions(t *testing.T) {
	ctx := context.Background()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "reset.db"))
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	r := storetraffic.NewContributionRepository(db)
	snapshot := trafficcontract.TrafficContributionSnapshot{NodeID: "node-1", Source: "persisted_node_counters", Clients: []trafficcontract.DirectionalTrafficObservation{
		{ScopeID: "client-1", UplinkTotal: 50, DownlinkTotal: 80, UpdatedAt: time.Now()},
		{ScopeID: " client-1 ", UplinkTotal: 9, DownlinkTotal: 8, UpdatedAt: time.Now()},
	}}
	if _, err := r.IngestClientContributions(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	before, _ := r.GetClientLedger(ctx, "client-1")
	other, _ := r.GetClientLedger(ctx, " client-1 ")
	present, err := r.ResetClientCycle(ctx, "client-1")
	if err != nil || !present {
		t.Fatalf("reset: present=%v err=%v", present, err)
	}
	after, _ := r.GetClientLedger(ctx, "client-1")
	before.Usage.CycleUplink, before.Usage.CycleDownlink = 0, 0
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("non-cycle ledger changed: %+v", after)
	}
	gotOther, _ := r.GetClientLedger(ctx, " client-1 ")
	if !reflect.DeepEqual(other, gotOther) {
		t.Fatal("exact target isolation lost")
	}
	if present, err := r.ResetClientCycle(ctx, "client-1"); !present || err != nil {
		t.Fatal("existing zero usage", present, err)
	}
	if present, err := r.ResetClientCycle(ctx, "no-usage"); present || err != nil {
		t.Fatal("empty cycle", present, err)
	}
	empty, _ := r.GetClientLedger(ctx, "no-usage")
	if empty.Usage != nil {
		t.Fatal("invented usage")
	}
	snapshot.Clients = snapshot.Clients[:1]
	snapshot.Clients[0].UplinkTotal, snapshot.Clients[0].DownlinkTotal = 70, 110
	snapshot.Clients[0].UpdatedAt = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := r.IngestClientContributions(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	late, _ := r.GetClientLedger(ctx, "client-1")
	if late.Usage.CycleUplink != 20 || late.Usage.CycleDownlink != 30 || late.Usage.LifetimeUplink != 70 || late.Usage.LifetimeDownlink != 110 {
		t.Fatalf("late delta %+v", late)
	}
	if _, err := r.IngestClientContributions(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	duplicate, _ := r.GetClientLedger(ctx, "client-1")
	if !reflect.DeepEqual(late, duplicate) {
		t.Fatal("duplicate altered ledger")
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_reset BEFORE UPDATE OF cycle_uplink ON client_traffic_usage BEGIN SELECT RAISE(ABORT, 'reset failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ResetClientCycle(ctx, "client-1"); err == nil {
		t.Fatal("expected real SQLite mutation failure")
	}
	failed, _ := r.GetClientLedger(ctx, "client-1")
	if !reflect.DeepEqual(late, failed) {
		t.Fatal("failed reset changed ledger")
	}
}
