package traffic_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertelemetry "github.com/wcyws/xui/internal/controller/telemetry"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/ipc/common"
	nodetelemetry "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
	"modernc.org/sqlite"
)

func TestContributionRepositoryIngestsRealNodeSnapshotsAndReopens(t *testing.T) {
	ctx := context.Background()
	controllerPath := filepath.Join(t.TempDir(), "controller.db")
	db := openControllerDB(t, controllerPath)
	preQuota := runPreQuotaMigrations(t, db)
	if preQuota.CurrentVersion != 2014 {
		t.Fatalf("pre-quota migration version = %d, want 2014", preQuota.CurrentVersion)
	}
	trafficDefinitions := trafficmigrations.Definitions()
	pre2012, err := storecore.NewMigrator(db, trafficDefinitions[:2]).Migrate(ctx)
	if err != nil {
		t.Fatalf("2011 traffic migrations error = %v", err)
	}
	if !reflect.DeepEqual(pre2012, storecore.MigrationReport{
		Applied: []storecore.AppliedMigration{
			{Version: 2010, Name: "create_node_quota_policies"},
			{Version: 2011, Name: "create_client_quota_policies"},
		},
		CurrentVersion: 2014,
	}) {
		t.Fatalf("2011 migration report = %#v, want only 2010/2011 applied/current 2014", pre2012)
	}
	firstMigration, err := app.RunControllerMigrations(ctx, db)
	if err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	if !reflect.DeepEqual(firstMigration, storecore.MigrationReport{
		Applied: []storecore.AppliedMigration{
			{Version: 2012, Name: "create_client_contribution_ledger"},
			{Version: 2015, Name: "add_node_a_fixed_reset"},
			{Version: 2016, Name: "add_client_b_fixed_cycle"},
			{Version: 2017, Name: "create_client_contribution_history"},
			{Version: 3006, Name: "create_templates"},
			{Version: 3007, Name: "create_node_observations"},
			{Version: 3008, Name: "create_task_logs"},
			{Version: 3009, Name: "create_node_proxy_probes"},
			{Version: 3010, Name: "create_node_traffic_history"},
		},
		CurrentVersion: 3010,
	}) {
		t.Fatalf("2011 to production migration report = %#v, want production migrations through 3010 including 2017", firstMigration)
	}
	repository := storetraffic.NewContributionRepository(db)

	emptySnapshot := trafficcontract.TrafficContributionSnapshot{
		NodeID:    "empty-node",
		Source:    "persisted_node_counters",
		Node:      &trafficcontract.NodeTrafficObservation{InboundTotal: 7, OutboundTotal: 8, CycleUsage: 9},
		Clients:   []trafficcontract.DirectionalTrafficObservation{},
		Inbounds:  []trafficcontract.DirectionalTrafficObservation{{ScopeID: "inbound-only", UplinkTotal: 10}},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{{ScopeID: "outbound-only", DownlinkTotal: 11}},
	}
	emptyResult, err := repository.IngestClientContributions(ctx, emptySnapshot)
	if err != nil {
		t.Fatalf("empty Clients ingest error = %v", err)
	}
	if emptyResult.NodeID != emptySnapshot.NodeID || len(emptyResult.Updates) != 0 {
		t.Fatalf("empty Clients result = %#v, want node identity and no updates", emptyResult)
	}
	if got := tableRowCount(t, db, "client_contribution_watermarks"); got != 0 {
		t.Fatalf("watermark rows after empty Clients = %d, want 0", got)
	}
	if got := tableRowCount(t, db, "client_traffic_usage"); got != 0 {
		t.Fatalf("usage rows after empty Clients = %d, want 0", got)
	}

	oldUpdatedAt := time.Date(2020, time.January, 2, 3, 4, 5, 6, time.UTC)
	nodeADB, snapshotA := makeNodeSnapshot(t, "node-a", []nodeCounterSeed{
		{scope: counters.TrafficScope{Type: "node", ID: "node-a"}, delta: counters.TrafficDelta{Uplink: 700, Downlink: 800}, cycle: 1500, rawUplink: 700, rawDownlink: 800, bootID: "boot-a"},
		{scope: counters.TrafficScope{Type: "client", ID: "client-shared"}, delta: counters.TrafficDelta{Uplink: 100, Downlink: 50}, cycle: 150, rawUplink: 100, rawDownlink: 50, bootID: "boot-a"},
		{scope: counters.TrafficScope{Type: "client", ID: "client-unbound"}, delta: counters.TrafficDelta{Uplink: 3, Downlink: 4}, cycle: 7, rawUplink: 3, rawDownlink: 4, bootID: "boot-a"},
		{scope: counters.TrafficScope{Type: "inbound", ID: "inbound-a"}, delta: counters.TrafficDelta{Uplink: 300, Downlink: 400}, cycle: 700, rawUplink: 300, rawDownlink: 400, bootID: "boot-a"},
		{scope: counters.TrafficScope{Type: "outbound", ID: "outbound-a"}, delta: counters.TrafficDelta{Uplink: 500, Downlink: 600}, cycle: 1100, rawUplink: 500, rawDownlink: 600, bootID: "boot-a"},
	})
	if _, err := nodeADB.Exec(`UPDATE traffic_counters SET updated_at = ? WHERE scope_type = 'client' AND scope_id = 'client-unbound'`, oldUpdatedAt.Format(time.RFC3339Nano)); err != nil {
		t.Fatalf("set old client UpdatedAt = %v", err)
	}
	snapshotA, err = nodetraffic.NewTrafficSnapshotter("node-a", counters.NewCounterRepo(nodeADB)).SnapshotTraffic()
	if err != nil {
		t.Fatalf("SnapshotTraffic(node-a) error = %v", err)
	}
	if snapshotA.Node == nil || len(snapshotA.Clients) != 2 || len(snapshotA.Inbounds) != 1 || len(snapshotA.Outbounds) != 1 {
		t.Fatalf("node-a snapshot = %#v, want all four scopes and two Clients", snapshotA)
	}

	firstResult, err := repository.IngestClientContributions(ctx, snapshotA)
	if err != nil {
		t.Fatalf("first node-a ingest error = %v", err)
	}
	assertContributionUpdates(t, firstResult, map[string]controllertraffic.ClientContributionUpdate{
		"client-shared":  {ClientID: "client-shared", UplinkDelta: 100, DownlinkDelta: 50, LifetimeUplink: 100, LifetimeDownlink: 50, CycleUplink: 100, CycleDownlink: 50},
		"client-unbound": {ClientID: "client-unbound", UplinkDelta: 3, DownlinkDelta: 4, LifetimeUplink: 3, LifetimeDownlink: 4, CycleUplink: 3, CycleDownlink: 4},
	})
	if firstResult.ReceivedAt.IsZero() {
		t.Fatal("first ingest result has zero Controller received time")
	}
	unboundWatermark := readWatermark(t, db, "node-a", "client-unbound")
	if unboundWatermark.SourceUpdatedAt != oldUpdatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("source_updated_at = %q, want original row time %q", unboundWatermark.SourceUpdatedAt, oldUpdatedAt.Format(time.RFC3339Nano))
	}
	parsedReceivedAt, err := time.Parse(time.RFC3339Nano, unboundWatermark.ReceivedAt)
	if err != nil {
		t.Fatalf("parse received_at %q: %v", unboundWatermark.ReceivedAt, err)
	}
	if !parsedReceivedAt.After(oldUpdatedAt) {
		t.Fatalf("received_at = %s, want later than old source time %s", parsedReceivedAt, oldUpdatedAt)
	}

	repeatedResult, err := repository.IngestClientContributions(ctx, snapshotA)
	if err != nil {
		t.Fatalf("repeated node-a ingest error = %v", err)
	}
	if len(repeatedResult.Updates) != 0 {
		t.Fatalf("repeated node-a updates = %#v, want none", repeatedResult.Updates)
	}

	seedReceivedAt := "2026-09-20T01:02:03.000000004Z"
	if _, err := db.Exec(`
INSERT INTO client_contribution_watermarks
    (node_id, client_id, uplink_high_watermark, downlink_high_watermark, source, source_updated_at, received_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`, "node-b", "client-preexisting", 5, 6, "seed", "2019-01-01T00:00:00Z", seedReceivedAt); err != nil {
		t.Fatalf("seed preexisting watermark: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO client_traffic_usage
    (client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)
VALUES (?, ?, ?, ?, ?, ?)`, "client-preexisting", 1000, 2000, 7, 8, seedReceivedAt); err != nil {
		t.Fatalf("seed preexisting usage: %v", err)
	}

	nodeBDB, snapshotB := makeNodeSnapshot(t, "node-b", []nodeCounterSeed{
		{scope: counters.TrafficScope{Type: "client", ID: "client-preexisting"}, delta: counters.TrafficDelta{Uplink: 30, Downlink: 70}, cycle: 100, rawUplink: 30, rawDownlink: 70, bootID: "boot-b"},
		{scope: counters.TrafficScope{Type: "client", ID: "client-shared"}, delta: counters.TrafficDelta{Uplink: 30, Downlink: 70}, cycle: 100, rawUplink: 30, rawDownlink: 70, bootID: "boot-b"},
	})
	if snapshotB.Node != nil {
		t.Fatalf("node-b snapshot Node = %#v, want missing node observation", snapshotB.Node)
	}
	parsedB := parseTrafficSnapshotResponse(t, snapshotB)
	if !reflect.DeepEqual(parsedB, snapshotB) {
		t.Fatalf("production parser traffic = %#v, want source snapshot %#v", parsedB, snapshotB)
	}
	secondResult, err := repository.IngestClientContributions(ctx, parsedB)
	if err != nil {
		t.Fatalf("node-b parsed ingest error = %v", err)
	}
	assertContributionUpdates(t, secondResult, map[string]controllertraffic.ClientContributionUpdate{
		"client-preexisting": {ClientID: "client-preexisting", UplinkDelta: 25, DownlinkDelta: 64, LifetimeUplink: 1025, LifetimeDownlink: 2064, CycleUplink: 32, CycleDownlink: 72},
		"client-shared":      {ClientID: "client-shared", UplinkDelta: 30, DownlinkDelta: 70, LifetimeUplink: 130, LifetimeDownlink: 120, CycleUplink: 130, CycleDownlink: 120},
	})

	oldSnapshot := snapshotA
	oldSnapshot.Clients = append([]trafficcontract.DirectionalTrafficObservation(nil), snapshotA.Clients...)
	for i := range oldSnapshot.Clients {
		if oldSnapshot.Clients[i].ScopeID == "client-shared" {
			oldSnapshot.Clients[i].UplinkTotal = 90
			oldSnapshot.Clients[i].DownlinkTotal = 40
		}
	}
	oldResult, err := repository.IngestClientContributions(ctx, oldSnapshot)
	if err != nil {
		t.Fatalf("old node-a ingest error = %v", err)
	}
	if len(oldResult.Updates) != 0 {
		t.Fatalf("old node-a updates = %#v, want none", oldResult.Updates)
	}
	if got := readWatermark(t, db, "node-a", "client-unbound"); !reflect.DeepEqual(got, unboundWatermark) {
		t.Fatalf("old report changed full watermark = %#v, want %#v", got, unboundWatermark)
	}

	if _, err := counters.NewCounterRepo(nodeADB).AddDelta(
		counters.TrafficScope{Type: "client", ID: "client-shared"},
		counters.TrafficDelta{Uplink: 20}, 20, 120, 50, "boot-a",
	); err != nil {
		t.Fatalf("single-direction node-a growth = %v", err)
	}
	growthSourceUpdatedAt := time.Date(2026, time.September, 21, 1, 2, 3, 400, time.UTC)
	if _, err := nodeADB.Exec(`
UPDATE traffic_counters
SET downlink_total = ?, updated_at = ?
WHERE scope_type = 'client' AND scope_id = 'client-shared'`, 40, growthSourceUpdatedAt.Format(time.RFC3339Nano)); err != nil {
		t.Fatalf("lower stale downlink direction = %v", err)
	}
	grownSnapshot, err := nodetraffic.NewTrafficSnapshotter("node-a", counters.NewCounterRepo(nodeADB)).SnapshotTraffic()
	if err != nil {
		t.Fatalf("grown node-a SnapshotTraffic() error = %v", err)
	}
	grownClient, found := findClientObservation(grownSnapshot, "client-shared")
	if !found {
		t.Fatal("grown node-a snapshot is missing client-shared")
	}
	if grownSnapshot.Source != "persisted_node_counters" || grownClient.UplinkTotal != 120 || grownClient.DownlinkTotal != 40 || !grownClient.UpdatedAt.Equal(growthSourceUpdatedAt) {
		t.Fatalf("grown client observation = %#v, want source persisted counters, 120/40, updated_at %s", grownClient, growthSourceUpdatedAt)
	}
	grownResult, err := repository.IngestClientContributions(ctx, grownSnapshot)
	if err != nil {
		t.Fatalf("single-direction growth ingest error = %v", err)
	}
	assertContributionUpdates(t, grownResult, map[string]controllertraffic.ClientContributionUpdate{
		"client-shared": {ClientID: "client-shared", UplinkDelta: 20, DownlinkDelta: 0, LifetimeUplink: 150, LifetimeDownlink: 120, CycleUplink: 150, CycleDownlink: 120},
	})
	grownWatermark := readWatermark(t, db, "node-a", "client-shared")
	if grownWatermark.UplinkHighWatermark != 120 || grownWatermark.DownlinkHighWatermark != 50 || grownWatermark.Source != grownSnapshot.Source || grownWatermark.SourceUpdatedAt != growthSourceUpdatedAt.Format(time.RFC3339Nano) || grownWatermark.ReceivedAt == "" {
		t.Fatalf("grown watermark = %#v, want 120/50 with source row provenance", grownWatermark)
	}

	if got := tableRowCount(t, db, "client_contribution_watermarks"); got != 4 {
		t.Fatalf("watermark rows = %d, want only node/client pairs from Clients", got)
	}
	if got := tableRowCount(t, db, "client_traffic_usage"); got != 3 {
		t.Fatalf("usage rows = %d, want three Clients", got)
	}
	if got := readUsage(t, db, "client-shared"); got != (usageRow{lifetimeUplink: 150, lifetimeDownlink: 120, cycleUplink: 150, cycleDownlink: 120}) {
		t.Fatalf("shared usage = %#v, want merged two-node lifetime/current cycle", got)
	}
	if got := readUsage(t, db, "client-unbound"); got != (usageRow{lifetimeUplink: 3, lifetimeDownlink: 4, cycleUplink: 3, cycleDownlink: 4}) {
		t.Fatalf("unbound usage = %#v, want persisted contribution", got)
	}
	if got := readUsage(t, db, "client-preexisting"); got != (usageRow{lifetimeUplink: 1025, lifetimeDownlink: 2064, cycleUplink: 32, cycleDownlink: 72}) {
		t.Fatalf("preexisting usage = %#v, want lifetime/cycle addition without reset", got)
	}
	sharedUsageBeforeReopen := readUsageState(t, db, "client-shared")
	sharedWatermarkBeforeReopen := grownWatermark

	if err := nodeADB.Close(); err != nil {
		t.Fatalf("close node-a database: %v", err)
	}
	if err := nodeBDB.Close(); err != nil {
		t.Fatalf("close node-b database: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close first Controller database: %v", err)
	}
	reopened := openControllerDB(t, controllerPath)
	secondMigration, err := app.RunControllerMigrations(ctx, reopened)
	if err != nil {
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	if len(secondMigration.Applied) != 0 || secondMigration.CurrentVersion != 3010 {
		t.Fatalf("reopen migration report = %#v, want no applied/current 3010", secondMigration)
	}
	reopenedRepository := storetraffic.NewContributionRepository(reopened)
	if repeated, err := reopenedRepository.IngestClientContributions(ctx, grownSnapshot); err != nil {
		t.Fatalf("reopen repeated grown ingest error = %v", err)
	} else if len(repeated.Updates) != 0 {
		t.Fatalf("reopen repeated grown updates = %#v, want none", repeated.Updates)
	}
	if repeated, err := reopenedRepository.IngestClientContributions(ctx, parsedB); err != nil {
		t.Fatalf("reopen repeated parsed ingest error = %v", err)
	} else if len(repeated.Updates) != 0 {
		t.Fatalf("reopen repeated parsed updates = %#v, want none", repeated.Updates)
	}
	if got := readWatermark(t, reopened, "node-a", "client-shared"); !reflect.DeepEqual(got, sharedWatermarkBeforeReopen) {
		t.Fatalf("reopened shared watermark = %#v, want exact persisted value %#v", got, sharedWatermarkBeforeReopen)
	}
	if got := readUsageState(t, reopened, "client-shared"); !reflect.DeepEqual(got, sharedUsageBeforeReopen) {
		t.Fatalf("reopened shared usage = %#v, want exact persisted value %#v", got, sharedUsageBeforeReopen)
	}
}

func TestContributionRepositoryRollsBackWatermarkAndUsageOnWriteFailure(t *testing.T) {
	ctx := context.Background()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "controller.db"))
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	repository := storetraffic.NewContributionRepository(db)
	base := trafficcontract.TrafficContributionSnapshot{
		NodeID: "node-rollback",
		Source: "persisted_node_counters",
		Clients: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID: "client-ok", UplinkTotal: 10, DownlinkTotal: 20, UpdatedAt: time.Date(2026, 9, 20, 1, 2, 3, 4, time.UTC),
		}},
	}
	if _, err := repository.IngestClientContributions(ctx, base); err != nil {
		t.Fatalf("baseline ingest error = %v", err)
	}
	baselineWatermark := readWatermark(t, db, "node-rollback", "client-ok")
	baselineUsage := readUsageState(t, db, "client-ok")
	if _, err := db.Exec(`
CREATE TRIGGER fail_client_traffic_usage_insert
BEFORE INSERT ON client_traffic_usage
WHEN NEW.client_id = 'client-fail'
BEGIN
    SELECT RAISE(ABORT, 'controlled usage write failure');
END`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
	failed := trafficcontract.TrafficContributionSnapshot{
		NodeID: "node-rollback",
		Source: "persisted_node_counters",
		Clients: []trafficcontract.DirectionalTrafficObservation{
			{ScopeID: "client-ok", UplinkTotal: 12, DownlinkTotal: 25, UpdatedAt: time.Date(2026, 9, 20, 1, 2, 4, 5, time.UTC)},
			{ScopeID: "client-fail", UplinkTotal: 7, DownlinkTotal: 8, UpdatedAt: time.Date(2026, 9, 20, 1, 2, 4, 4, time.UTC)},
		},
	}
	result, err := repository.IngestClientContributions(ctx, failed)
	if err == nil {
		t.Fatal("failed ingest error = nil, want controlled usage write failure")
	}
	if !strings.Contains(err.Error(), "controlled usage write failure") {
		t.Fatalf("failed ingest error = %v, want original SQLite cause", err)
	}
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		t.Fatalf("failed ingest error = %T %v, want concrete SQLite cause", err, err)
	}
	if !reflect.DeepEqual(result, controllertraffic.ContributionIngestResult{}) {
		t.Fatalf("failed ingest result = %#v, want zero result", result)
	}
	if got := tableRowCount(t, db, "client_contribution_watermarks"); got != 1 {
		t.Fatalf("watermark rows after failed ingest = %d, want baseline only", got)
	}
	if got := tableRowCount(t, db, "client_traffic_usage"); got != 1 {
		t.Fatalf("usage rows after failed ingest = %d, want baseline only", got)
	}
	if got := readWatermark(t, db, "node-rollback", "client-ok"); !reflect.DeepEqual(got, baselineWatermark) {
		t.Fatalf("baseline watermark after rollback = %#v, want unchanged %#v", got, baselineWatermark)
	}
	if got := readUsageState(t, db, "client-ok"); !reflect.DeepEqual(got, baselineUsage) {
		t.Fatalf("baseline usage after rollback = %#v, want unchanged %#v", got, baselineUsage)
	}
	if got := tableRowCountForClient(t, db, "client_contribution_watermarks", "client-fail"); got != 0 {
		t.Fatalf("failed Client watermark rows = %d, want rollback", got)
	}

	if _, err := db.Exec(`DROP TRIGGER fail_client_traffic_usage_insert`); err != nil {
		t.Fatalf("drop failure trigger: %v", err)
	}
	recovered, err := repository.IngestClientContributions(ctx, failed)
	if err != nil {
		t.Fatalf("recovered ingest error = %v", err)
	}
	assertContributionUpdates(t, recovered, map[string]controllertraffic.ClientContributionUpdate{
		"client-fail": {ClientID: "client-fail", UplinkDelta: 7, DownlinkDelta: 8, LifetimeUplink: 7, LifetimeDownlink: 8, CycleUplink: 7, CycleDownlink: 8},
		"client-ok":   {ClientID: "client-ok", UplinkDelta: 2, DownlinkDelta: 5, LifetimeUplink: 12, LifetimeDownlink: 25, CycleUplink: 12, CycleDownlink: 25},
	})
	recoveredWatermark := readWatermark(t, db, "node-rollback", "client-ok")
	recoveredUsage := readUsageState(t, db, "client-ok")
	recoveredFailedWatermark := readWatermark(t, db, "node-rollback", "client-fail")
	recoveredFailedUsage := readUsageState(t, db, "client-fail")
	replayed, err := repository.IngestClientContributions(ctx, failed)
	if err != nil {
		t.Fatalf("replayed recovered ingest error = %v", err)
	}
	if len(replayed.Updates) != 0 {
		t.Fatalf("replayed recovered updates = %#v, want none", replayed.Updates)
	}
	if got := readWatermark(t, db, "node-rollback", "client-ok"); !reflect.DeepEqual(got, recoveredWatermark) {
		t.Fatalf("replayed client-ok watermark = %#v, want exact %#v", got, recoveredWatermark)
	}
	if got := readUsageState(t, db, "client-ok"); !reflect.DeepEqual(got, recoveredUsage) {
		t.Fatalf("replayed client-ok usage = %#v, want exact %#v", got, recoveredUsage)
	}
	if got := readWatermark(t, db, "node-rollback", "client-fail"); !reflect.DeepEqual(got, recoveredFailedWatermark) {
		t.Fatalf("replayed client-fail watermark = %#v, want exact %#v", got, recoveredFailedWatermark)
	}
	if got := readUsageState(t, db, "client-fail"); !reflect.DeepEqual(got, recoveredFailedUsage) {
		t.Fatalf("replayed client-fail usage = %#v, want exact %#v", got, recoveredFailedUsage)
	}
}

type nodeCounterSeed struct {
	scope       counters.TrafficScope
	delta       counters.TrafficDelta
	cycle       int64
	rawUplink   int64
	rawDownlink int64
	bootID      string
}

func makeNodeSnapshot(t *testing.T, nodeID string, seeds []nodeCounterSeed) (*sql.DB, trafficcontract.TrafficContributionSnapshot) {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "node-state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(%q) error = %v", nodeID, err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		_ = db.Close()
		t.Fatalf("MigrateStateDB(%q) error = %v", nodeID, err)
	}
	meta := statecore.NewMetaRepository(db)
	if err := meta.SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		_ = db.Close()
		t.Fatalf("SetMeta(%q) error = %v", nodeID, err)
	}
	stableNodeID, err := meta.GetMeta(statecore.NodeIDMetaKey)
	if err != nil {
		_ = db.Close()
		t.Fatalf("GetMeta(%q) error = %v", nodeID, err)
	}
	if stableNodeID != nodeID {
		_ = db.Close()
		t.Fatalf("GetMeta(node.id) = %q, want %q", stableNodeID, nodeID)
	}
	counterRepository := counters.NewCounterRepo(db)
	for _, seed := range seeds {
		if _, err := counterRepository.AddDelta(seed.scope, seed.delta, seed.cycle, seed.rawUplink, seed.rawDownlink, seed.bootID); err != nil {
			_ = db.Close()
			t.Fatalf("AddDelta(%s/%s) error = %v", seed.scope.Type, seed.scope.ID, err)
		}
	}
	snapshot, err := nodetraffic.NewTrafficSnapshotter(stableNodeID, counterRepository).SnapshotTraffic()
	if err != nil {
		_ = db.Close()
		t.Fatalf("SnapshotTraffic(%q) error = %v", nodeID, err)
	}
	return db, snapshot
}

func parseTrafficSnapshotResponse(t *testing.T, snapshot trafficcontract.TrafficContributionSnapshot) trafficcontract.TrafficContributionSnapshot {
	t.Helper()
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(
		nodetelemetry.CommandSnapshot,
		nodetelemetry.NewSnapshotHandler(trafficSnapshotProvider{snapshot: snapshot}),
	); err != nil {
		t.Fatalf("RegisterCommand(snapshot) error = %v", err)
	}
	raw := runProductionSnapshotCommand(t, registry, "contribution-ledger-test")
	parsed, err := controllertelemetry.ParseNodeSnapshot(raw)
	if err != nil {
		t.Fatalf("ParseNodeSnapshot() error = %v", err)
	}
	if parsed.Traffic.Error != nil {
		t.Fatalf("ParseNodeSnapshot() traffic error = %v", *parsed.Traffic.Error)
	}
	return parsed.Traffic.Value
}

type trafficSnapshotProvider struct {
	snapshot trafficcontract.TrafficContributionSnapshot
}

func (p trafficSnapshotProvider) GetNodeSnapshot(context.Context) metrics.NodeSnapshot {
	return metrics.NodeSnapshot{
		Traffic: metrics.SnapshotSection[trafficcontract.TrafficContributionSnapshot]{Value: p.snapshot},
	}
}

func runProductionSnapshotCommand(t *testing.T, registry *common.CommandRegistry, requestID string) []byte {
	t.Helper()
	request, err := json.Marshal(command.CommandRequest{
		SchemaVersion: command.SchemaVersionV1,
		RequestID:     requestID,
		Command:       nodetelemetry.CommandSnapshot,
		Payload:       json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("json.Marshal(snapshot command request) error = %v", err)
	}
	server, client := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- registry.HandleCommand(server) }()
	if _, err := client.Write(append(request, '\n')); err != nil {
		t.Fatalf("snapshot command client.Write() error = %v", err)
	}
	raw, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("snapshot command io.ReadAll() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("snapshot command client.Close() error = %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("snapshot command HandleCommand() error = %v", err)
	}
	frame := bytes.TrimSuffix(raw, []byte{'\n'})
	var response command.CommandResponse
	if err := json.Unmarshal(frame, &response); err != nil {
		t.Fatalf("decode production snapshot command response error = %v; raw = %q", err, raw)
	}
	if response.Type != command.ResponseType || response.RequestID != requestID || !response.OK || response.Error != nil {
		t.Fatalf("production snapshot command response = %+v, want successful correlated response", response)
	}
	return frame
}

func assertContributionUpdates(t *testing.T, result controllertraffic.ContributionIngestResult, wants map[string]controllertraffic.ClientContributionUpdate) {
	t.Helper()
	if len(result.Updates) != len(wants) {
		t.Fatalf("contribution updates = %#v, want %d updates", result.Updates, len(wants))
	}
	got := make(map[string]controllertraffic.ClientContributionUpdate, len(result.Updates))
	for _, update := range result.Updates {
		got[update.ClientID] = update
	}
	if !reflect.DeepEqual(got, wants) {
		t.Fatalf("contribution updates = %#v, want %#v", got, wants)
	}
}

func findClientObservation(snapshot trafficcontract.TrafficContributionSnapshot, clientID string) (trafficcontract.DirectionalTrafficObservation, bool) {
	for _, client := range snapshot.Clients {
		if client.ScopeID == clientID {
			return client, true
		}
	}
	return trafficcontract.DirectionalTrafficObservation{}, false
}

type usageRow struct {
	lifetimeUplink   int64
	lifetimeDownlink int64
	cycleUplink      int64
	cycleDownlink    int64
}

type usageState struct {
	values     usageRow
	receivedAt string
}

func readUsage(t *testing.T, db *sql.DB, clientID string) usageRow {
	t.Helper()
	return readUsageState(t, db, clientID).values
}

func readUsageState(t *testing.T, db *sql.DB, clientID string) usageState {
	t.Helper()
	var state usageState
	if err := db.QueryRow(`SELECT lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at FROM client_traffic_usage WHERE client_id = ?`, clientID).Scan(&state.values.lifetimeUplink, &state.values.lifetimeDownlink, &state.values.cycleUplink, &state.values.cycleDownlink, &state.receivedAt); err != nil {
		t.Fatalf("read usage %q: %v", clientID, err)
	}
	return state
}

type watermarkRow struct {
	UplinkHighWatermark   int64
	DownlinkHighWatermark int64
	Source                string
	SourceUpdatedAt       string
	ReceivedAt            string
}

func readWatermark(t *testing.T, db *sql.DB, nodeID, clientID string) watermarkRow {
	t.Helper()
	var row watermarkRow
	if err := db.QueryRow(`
SELECT uplink_high_watermark, downlink_high_watermark, source, source_updated_at, received_at
	FROM client_contribution_watermarks
	WHERE node_id = ? AND client_id = ?`, nodeID, clientID).Scan(
		&row.UplinkHighWatermark,
		&row.DownlinkHighWatermark,
		&row.Source,
		&row.SourceUpdatedAt,
		&row.ReceivedAt,
	); err != nil {
		t.Fatalf("read watermark %s/%s: %v", nodeID, clientID, err)
	}
	return row
}

func tableRowCount(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
		t.Fatalf("count %s rows: %v", table, err)
	}
	return count
}

func tableRowCountForClient(t *testing.T, db *sql.DB, table, clientID string) int {
	t.Helper()
	var count int
	query := "SELECT COUNT(*) FROM " + table + " WHERE client_id = ?"
	if err := db.QueryRow(query, clientID).Scan(&count); err != nil {
		t.Fatalf("count %s rows for %s: %v", table, clientID, err)
	}
	return count
}
