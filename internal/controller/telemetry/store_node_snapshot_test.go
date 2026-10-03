//go:build linux

package telemetry_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertelemetry "github.com/wcyws/xui/internal/controller/telemetry"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/ipc/common"
	nodetelemetry "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/state/counters"
	"modernc.org/sqlite"
)

func TestStoreNodeSnapshotBooksRealNodeTrafficAndReadsLedger(t *testing.T) {
	ctx := context.Background()
	fixture := newParserSnapshotFixture(t)
	oldSourceTime := time.Now().UTC().Add(-3 * time.Minute).Truncate(time.Second)
	for _, row := range []struct {
		scope counters.TrafficScope
		up    int64
		down  int64
	}{
		{counters.TrafficScope{Type: "node", ID: fixture.nodeID}, 900, 800},
		{counters.TrafficScope{Type: "client", ID: "client-disabled"}, 100, 50},
		{counters.TrafficScope{Type: "client", ID: "client-unbound"}, 7, 9},
		{counters.TrafficScope{Type: "inbound", ID: "inbound-a"}, 300, 200},
		{counters.TrafficScope{Type: "outbound", ID: "outbound-a"}, 500, 400},
	} {
		if _, err := fixture.counterRepo.AddDelta(row.scope, counters.TrafficDelta{Uplink: row.up, Downlink: row.down}, row.up+row.down, row.up, row.down, "boot-1"); err != nil {
			t.Fatalf("AddDelta(%s/%s): %v", row.scope.Type, row.scope.ID, err)
		}
	}
	setParserCounterUpdatedAt(t, fixture.db, "client", "client-disabled", oldSourceTime)
	setParserCounterUpdatedAt(t, fixture.db, "client", "client-unbound", oldSourceTime)

	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(nodetelemetry.CommandSnapshot, nodetelemetry.NewSnapshotHandler(metrics.NewNodeSnapshotService(fixture.collectors))); err != nil {
		t.Fatalf("RegisterCommand(snapshot): %v", err)
	}
	parseObservation := func(requestID string) controllertelemetry.NodeObservation {
		t.Helper()
		raw := runParserSnapshotCommand(t, registry, requestID)
		observation, err := controllertelemetry.ParseNodeSnapshot(raw)
		if err != nil {
			t.Fatalf("ParseNodeSnapshot(%q): %v", requestID, err)
		}
		if observation.RequestID != requestID || observation.SchemaVersion != nodetelemetry.SnapshotSchemaVersion || observation.Traffic.Error != nil {
			t.Fatalf("parsed observation = %#v, want successful traffic and actual version/request ID", observation)
		}
		return observation
	}
	oldObservation := parseObservation("first-snapshot")
	if oldObservation.Traffic.Value.NodeID != fixture.nodeID || oldObservation.Traffic.Value.Source != "persisted_node_counters" {
		t.Fatalf("traffic source = %#v, want persisted Node identity", oldObservation.Traffic.Value)
	}
	if len(oldObservation.Traffic.Value.Clients) != 2 || oldObservation.Traffic.Value.Node == nil || len(oldObservation.Traffic.Value.Inbounds) != 1 || len(oldObservation.Traffic.Value.Outbounds) != 1 {
		t.Fatalf("traffic scopes = %#v, want real Node/client/inbound/outbound rows", oldObservation.Traffic.Value)
	}

	db := openSnapshotControllerDB(t)
	seedSnapshotClient(t, db, "client-disabled")
	seedSnapshotClient(t, db, "client-unbound")
	seedSnapshotNode(t, db, fixture.nodeID)
	var policyRows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM client_quota_policies`).Scan(&policyRows); err != nil || policyRows != 0 {
		t.Fatalf("client policies = %d, %v; want no policy for either client", policyRows, err)
	}
	bindings := storeclients.NewRepository(db, storecore.NewTransactor(db))
	if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: fixture.nodeID, ClientID: "client-disabled", Enabled: false}); err != nil {
		t.Fatalf("UpsertBinding(disabled): %v", err)
	}
	ledger := storetraffic.NewContributionRepository(db)
	ingester := &recordingContributionIngester{repository: ledger}
	store := controllertelemetry.NewNodeSnapshotStore(ingester)
	if err := store.StoreNodeSnapshot(ctx, fixture.nodeID, oldObservation); err != nil {
		t.Fatalf("StoreNodeSnapshot(first): %v", err)
	}
	if ingester.calls != 1 || ingester.ctx != ctx || !reflect.DeepEqual(ingester.value, oldObservation.Traffic.Value) {
		t.Fatalf("ingester call = %d, value = %#v; want one call with original traffic value", ingester.calls, ingester.value)
	}

	disabledLedger := readSnapshotLedger(t, ledger, "client-disabled")
	assertSnapshotUsage(t, disabledLedger, 100, 50)
	if len(disabledLedger.Watermarks) != 1 || disabledLedger.Watermarks[0].NodeID != fixture.nodeID || disabledLedger.Watermarks[0].SourceUpdatedAt != oldSourceTime || !disabledLedger.Watermarks[0].ReceivedAt.After(oldSourceTime.Add(90*time.Second)) {
		t.Fatalf("disabled client watermark = %#v, want old source and current receipt", disabledLedger.Watermarks)
	}
	unboundLedger := readSnapshotLedger(t, ledger, "client-unbound")
	assertSnapshotUsage(t, unboundLedger, 7, 9)
	reader := controllertraffic.NewClientNodeReader(bindings, ledger)
	disabledNodes, err := reader.ListClientNodes(ctx, "client-disabled")
	if err != nil || len(disabledNodes) != 1 || disabledNodes[0].Binding.Enabled || disabledNodes[0].BookedLifetime == nil || disabledNodes[0].BookedLifetime.UplinkHighWatermark != 100 {
		t.Fatalf("ListClientNodes(disabled) = %#v, %v", disabledNodes, err)
	}
	unboundNodes, err := reader.ListClientNodes(ctx, "client-unbound")
	if err != nil || len(unboundNodes) != 0 {
		t.Fatalf("ListClientNodes(unbound) = %#v, %v; want no current binding while ledger remains", unboundNodes, err)
	}

	if _, err := fixture.counterRepo.AddDelta(counters.TrafficScope{Type: "client", ID: "client-disabled"}, counters.TrafficDelta{Uplink: 20, Downlink: 5}, 25, 120, 55, "boot-1"); err != nil {
		t.Fatalf("AddDelta(new contribution): %v", err)
	}
	newObservation := parseObservation("second-snapshot")
	certificateError := "certificate section unavailable"
	newObservation.Certificates.Error = &certificateError
	if err := store.StoreNodeSnapshot(ctx, fixture.nodeID, newObservation); err != nil {
		t.Fatalf("StoreNodeSnapshot(other section failed): %v", err)
	}
	if err := store.StoreNodeSnapshot(ctx, fixture.nodeID, oldObservation); err != nil {
		t.Fatalf("StoreNodeSnapshot(older repeat): %v", err)
	}
	if err := store.StoreNodeSnapshot(ctx, fixture.nodeID, newObservation); err != nil {
		t.Fatalf("StoreNodeSnapshot(duplicate): %v", err)
	}
	if ingester.calls != 4 {
		t.Fatalf("ingester calls = %d, want one per successful traffic section", ingester.calls)
	}
	disabledLedger = readSnapshotLedger(t, ledger, "client-disabled")
	assertSnapshotUsage(t, disabledLedger, 120, 55)
	if len(disabledLedger.Watermarks) != 1 || disabledLedger.Watermarks[0].UplinkHighWatermark != 120 || disabledLedger.Watermarks[0].DownlinkHighWatermark != 55 {
		t.Fatalf("watermark after old/duplicate reports = %#v", disabledLedger.Watermarks)
	}
}

func TestStoreNodeSnapshotRejectsFailedTrafficOrWrongTarget(t *testing.T) {
	ctx := context.Background()
	ingester := &recordingContributionIngester{}
	store := controllertelemetry.NewNodeSnapshotStore(ingester)
	observation := controllertelemetry.NodeObservation{
		Traffic: controllertelemetry.NodeObservationSection[trafficcontract.TrafficContributionSnapshot]{
			Value: trafficcontract.TrafficContributionSnapshot{NodeID: "node-a", Source: "persisted_node_counters"},
		},
	}
	emptyError := ""
	observation.Traffic.Error = &emptyError
	if err := store.StoreNodeSnapshot(ctx, "node-a", observation); err == nil || ingester.calls != 0 {
		t.Fatalf("failed traffic section: error = %v, calls = %d", err, ingester.calls)
	}
	observation.Traffic.Error = nil
	for _, target := range []string{"", "node-b"} {
		if err := store.StoreNodeSnapshot(ctx, target, observation); err == nil || ingester.calls != 0 {
			t.Fatalf("target %q: error = %v, calls = %d", target, err, ingester.calls)
		}
	}
	otherError := "unavailable"
	observation.System.Error = &otherError
	observation.Xray.Error = &otherError
	observation.RunningConfig.Error = &otherError
	observation.Certificates.Error = &otherError
	if err := store.StoreNodeSnapshot(ctx, "node-a", observation); err != nil || ingester.calls != 1 || ingester.ctx != ctx || !reflect.DeepEqual(ingester.value, observation.Traffic.Value) {
		t.Fatalf("independent traffic: error = %v, calls = %d, value = %#v", err, ingester.calls, ingester.value)
	}
}

func TestStoreNodeSnapshotReturnsOriginalRepositoryCause(t *testing.T) {
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	if _, err := db.Exec(`CREATE TRIGGER reject_contribution BEFORE INSERT ON client_contribution_watermarks BEGIN SELECT RAISE(ABORT, 'ledger write failed'); END`); err != nil {
		t.Fatalf("create SQLite failure trigger: %v", err)
	}
	ingester := &recordingContributionIngester{repository: storetraffic.NewContributionRepository(db)}
	store := controllertelemetry.NewNodeSnapshotStore(ingester)
	observation := controllertelemetry.NodeObservation{
		Traffic: controllertelemetry.NodeObservationSection[trafficcontract.TrafficContributionSnapshot]{
			Value: trafficcontract.TrafficContributionSnapshot{
				NodeID: "node-a", Source: "persisted_node_counters",
				Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: "client-a", UplinkTotal: 1, UpdatedAt: time.Now().UTC()}},
			},
		},
	}
	err := store.StoreNodeSnapshot(ctx, "node-a", observation)
	if err == nil || err != ingester.err || ingester.calls != 1 {
		t.Fatalf("repository error = %v, recorded = %v, calls = %d; want identical error", err, ingester.err, ingester.calls)
	}
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		t.Fatalf("repository error = %v, want original SQLite cause", err)
	}
}

type recordingContributionIngester struct {
	repository *storetraffic.ContributionRepository
	calls      int
	ctx        context.Context
	value      trafficcontract.TrafficContributionSnapshot
	err        error
}

func (r *recordingContributionIngester) IngestClientContributions(ctx context.Context, value trafficcontract.TrafficContributionSnapshot) (controllertraffic.GlobalUsageUpdate, error) {
	r.calls++
	r.ctx = ctx
	r.value = value
	if r.repository == nil {
		return controllertraffic.GlobalUsageUpdate{}, nil
	}
	result, err := r.repository.IngestClientContributions(ctx, value)
	r.err = err
	return controllertraffic.GlobalUsageUpdate{Ingested: err == nil, Contribution: result}, err
}

func openSnapshotControllerDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations: %v", err)
	}
	return db
}

func seedSnapshotClient(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO clients (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, id, id+"@example.com", id+"-vless", id+"-hy2", id+"-stat", "2026-09-24T00:00:00Z", "2026-09-24T00:00:00Z"); err != nil {
		t.Fatalf("seed client %q: %v", id, err)
	}
}

func seedSnapshotNode(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at) VALUES (?, ?, 'password', 'node-user', ?, ?, ?)`, id+"-credential", id, []byte("secret"), "2026-09-24T00:00:00Z", "2026-09-24T00:00:00Z"); err != nil {
		t.Fatalf("seed credential: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at) VALUES (?, ?, ?, 22, ?, ?, ?)`, id, id, id+".example.com", id+"-credential", "2026-09-24T00:00:00Z", "2026-09-24T00:00:00Z"); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func readSnapshotLedger(t *testing.T, repository *storetraffic.ContributionRepository, clientID string) controllertraffic.ClientLedger {
	t.Helper()
	ledger, err := repository.GetClientLedger(context.Background(), clientID)
	if err != nil {
		t.Fatalf("GetClientLedger(%q): %v", clientID, err)
	}
	return ledger
}

func assertSnapshotUsage(t *testing.T, ledger controllertraffic.ClientLedger, uplink, downlink int64) {
	t.Helper()
	if ledger.Usage == nil || ledger.Usage.LifetimeUplink != uplink || ledger.Usage.LifetimeDownlink != downlink || ledger.Usage.CycleUplink != uplink || ledger.Usage.CycleDownlink != downlink {
		t.Fatalf("ledger usage = %#v, want lifetime/current B cycle %d/%d", ledger.Usage, uplink, downlink)
	}
}

var _ controllertelemetry.ClientContributionIngester = (*recordingContributionIngester)(nil)
