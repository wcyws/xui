package traffic_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/state/counters"
)

func TestContributionRepositoryGetClientLedger(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openControllerDB(t, dbPath)
	db.SetMaxOpenConns(1)
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	repository := storetraffic.NewContributionRepository(db)

	nodeADB, snapshotA := makeNodeSnapshot(t, "node-a", []nodeCounterSeed{
		{scope: counters.TrafficScope{Type: "client", ID: "client-shared"}, delta: counters.TrafficDelta{Uplink: 100, Downlink: 50}, cycle: 150, rawUplink: 100, rawDownlink: 50, bootID: "boot-a"},
		{scope: counters.TrafficScope{Type: "client", ID: " client-other "}, delta: counters.TrafficDelta{Uplink: 9, Downlink: 8}, cycle: 17, rawUplink: 9, rawDownlink: 8, bootID: "boot-a"},
	})
	defer nodeADB.Close()
	if _, err := repository.IngestClientContributions(ctx, snapshotA); err != nil {
		t.Fatalf("node-a IngestClientContributions() error = %v", err)
	}

	seedReceivedAt := "2026-09-20T01:02:03.000000004Z"
	if _, err := db.Exec(`
INSERT INTO client_contribution_watermarks
    (node_id, client_id, uplink_high_watermark, downlink_high_watermark, source, source_updated_at, received_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`, "node-b", "client-history", 5, 6, "seed", "2019-01-01T00:00:00Z", seedReceivedAt); err != nil {
		t.Fatalf("seed history watermark: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO client_traffic_usage
    (client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)
VALUES (?, ?, ?, ?, ?, ?)`, "client-history", 1000, 2000, 7, 8, seedReceivedAt); err != nil {
		t.Fatalf("seed history usage: %v", err)
	}

	nodeBDB, snapshotB := makeNodeSnapshot(t, "node-b", []nodeCounterSeed{
		{scope: counters.TrafficScope{Type: "client", ID: "client-shared"}, delta: counters.TrafficDelta{Uplink: 30, Downlink: 70}, cycle: 100, rawUplink: 30, rawDownlink: 70, bootID: "boot-b"},
		{scope: counters.TrafficScope{Type: "client", ID: "client-history"}, delta: counters.TrafficDelta{Uplink: 30, Downlink: 70}, cycle: 100, rawUplink: 30, rawDownlink: 70, bootID: "boot-b"},
	})
	defer nodeBDB.Close()
	if _, err := repository.IngestClientContributions(ctx, snapshotB); err != nil {
		t.Fatalf("node-b IngestClientContributions() error = %v", err)
	}

	zeroSourceTime := time.Date(2026, time.September, 21, 1, 2, 3, 123, time.UTC)
	if _, err := repository.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{
		NodeID: "node-zero",
		Source: "persisted_node_counters",
		Clients: []trafficcontract.DirectionalTrafficObservation{{
			ScopeID:   "client-zero-watermark",
			UpdatedAt: zeroSourceTime,
		}},
	}); err != nil {
		t.Fatalf("zero contribution IngestClientContributions() error = %v", err)
	}
	zeroUsageReceivedAt := "2026-09-21T01:02:03.000000004Z"
	if _, err := db.Exec(`
INSERT INTO client_traffic_usage
    (client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)
VALUES (?, 0, 0, 0, 0, ?)`, "client-zero-usage", zeroUsageReceivedAt); err != nil {
		t.Fatalf("seed zero usage: %v", err)
	}

	oldSourceTime := "2020-01-02T03:04:05.000000006Z"
	if _, err := db.Exec(`
UPDATE client_contribution_watermarks
SET source_updated_at = ?, received_at = ?
WHERE node_id = ? AND client_id = ?`, oldSourceTime, oldSourceTime, "node-a", " client-other "); err != nil {
		t.Fatalf("set old source time: %v", err)
	}

	repeated, err := repository.IngestClientContributions(ctx, snapshotA)
	if err != nil {
		t.Fatalf("repeated node-a ingest error = %v", err)
	}
	if len(repeated.Updates) != 0 {
		t.Fatalf("repeated node-a updates = %#v, want none", repeated.Updates)
	}
	oldSnapshot := snapshotA
	oldSnapshot.Clients = append([]trafficcontract.DirectionalTrafficObservation(nil), snapshotA.Clients...)
	for i := range oldSnapshot.Clients {
		oldSnapshot.Clients[i].UplinkTotal = 1
		oldSnapshot.Clients[i].DownlinkTotal = 1
	}
	oldReport, err := repository.IngestClientContributions(ctx, oldSnapshot)
	if err != nil {
		t.Fatalf("old node-a ingest error = %v", err)
	}
	if len(oldReport.Updates) != 0 {
		t.Fatalf("old node-a updates = %#v, want none", oldReport.Updates)
	}

	got, err := repository.GetClientLedger(ctx, "client-shared")
	if err != nil {
		t.Fatalf("GetClientLedger(client-shared) error = %v", err)
	}
	if got.ClientID != "client-shared" || got.Usage == nil || len(got.Watermarks) != 2 {
		t.Fatalf("client-shared ledger = %#v, want usage and two node watermarks", got)
	}
	sharedUsage := readUsageState(t, db, "client-shared")
	wantSharedReceivedAt, err := time.Parse(time.RFC3339Nano, sharedUsage.receivedAt)
	if err != nil {
		t.Fatalf("parse shared usage received_at: %v", err)
	}
	wantSharedWatermarks := make([]controllertraffic.ClientLedgerWatermark, 0, 2)
	for _, nodeID := range []string{"node-a", "node-b"} {
		stored := readWatermark(t, db, nodeID, "client-shared")
		sourceUpdatedAt, err := time.Parse(time.RFC3339Nano, stored.SourceUpdatedAt)
		if err != nil {
			t.Fatalf("parse %s source_updated_at: %v", nodeID, err)
		}
		receivedAt, err := time.Parse(time.RFC3339Nano, stored.ReceivedAt)
		if err != nil {
			t.Fatalf("parse %s received_at: %v", nodeID, err)
		}
		wantSharedWatermarks = append(wantSharedWatermarks, controllertraffic.ClientLedgerWatermark{
			NodeID:                nodeID,
			UplinkHighWatermark:   stored.UplinkHighWatermark,
			DownlinkHighWatermark: stored.DownlinkHighWatermark,
			Source:                stored.Source,
			SourceUpdatedAt:       sourceUpdatedAt.UTC(),
			ReceivedAt:            receivedAt.UTC(),
		})
	}
	wantShared := controllertraffic.ClientLedger{
		ClientID: "client-shared",
		Usage: &controllertraffic.ClientLedgerUsage{
			LifetimeUplink:   130,
			LifetimeDownlink: 120,
			CycleUplink:      130,
			CycleDownlink:    120,
			ReceivedAt:       wantSharedReceivedAt.UTC(),
		},
		Watermarks: wantSharedWatermarks,
	}
	if !reflect.DeepEqual(got, wantShared) {
		t.Fatalf("client-shared ledger = %#v, want %#v", got, wantShared)
	}

	history, err := repository.GetClientLedger(ctx, "client-history")
	if err != nil {
		t.Fatalf("GetClientLedger(client-history) error = %v", err)
	}
	if history.Usage == nil || history.Usage.LifetimeUplink != 1025 || history.Usage.LifetimeDownlink != 2064 || history.Usage.CycleUplink != 32 || history.Usage.CycleDownlink != 72 {
		t.Fatalf("client-history usage = %#v, want lifetime 1025/2064 and cycle 32/72", history.Usage)
	}
	if len(history.Watermarks) != 1 || history.Watermarks[0].NodeID != "node-b" || history.Watermarks[0].UplinkHighWatermark != 30 || history.Watermarks[0].DownlinkHighWatermark != 70 {
		t.Fatalf("client-history watermarks = %#v, want node-b 30/70", history.Watermarks)
	}

	other, err := repository.GetClientLedger(ctx, " client-other ")
	if err != nil {
		t.Fatalf("GetClientLedger(client-other) error = %v", err)
	}
	if other.Usage == nil || other.Usage.LifetimeUplink != 9 || other.Usage.LifetimeDownlink != 8 || len(other.Watermarks) != 1 || other.Watermarks[0].SourceUpdatedAt.UTC().Format(time.RFC3339Nano) != oldSourceTime {
		t.Fatalf("client-other ledger = %#v, want isolated old source row", other)
	}

	zeroWatermark, err := repository.GetClientLedger(ctx, "client-zero-watermark")
	if err != nil {
		t.Fatalf("GetClientLedger(client-zero-watermark) error = %v", err)
	}
	if zeroWatermark.Usage != nil || len(zeroWatermark.Watermarks) != 1 || zeroWatermark.Watermarks[0].UplinkHighWatermark != 0 || zeroWatermark.Watermarks[0].DownlinkHighWatermark != 0 || !zeroWatermark.Watermarks[0].SourceUpdatedAt.Equal(zeroSourceTime) {
		t.Fatalf("zero-watermark ledger = %#v, want watermark without usage", zeroWatermark)
	}

	zeroUsage, err := repository.GetClientLedger(ctx, "client-zero-usage")
	if err != nil {
		t.Fatalf("GetClientLedger(client-zero-usage) error = %v", err)
	}
	wantZeroUsageReceivedAt, err := time.Parse(time.RFC3339Nano, zeroUsageReceivedAt)
	if err != nil {
		t.Fatalf("parse zero usage received_at: %v", err)
	}
	if zeroUsage.Usage == nil || *zeroUsage.Usage != (controllertraffic.ClientLedgerUsage{ReceivedAt: wantZeroUsageReceivedAt.UTC()}) || zeroUsage.Watermarks == nil || len(zeroUsage.Watermarks) != 0 {
		t.Fatalf("zero-usage ledger = %#v, want explicit zero usage and no watermark", zeroUsage)
	}

	empty, err := repository.GetClientLedger(ctx, "client-never-seen")
	if err != nil {
		t.Fatalf("GetClientLedger(client-never-seen) error = %v", err)
	}
	if empty.ClientID != "client-never-seen" || empty.Usage != nil || empty.Watermarks == nil || len(empty.Watermarks) != 0 {
		t.Fatalf("empty ledger = %#v, want client identity, nil usage and empty watermarks", empty)
	}

	before := captureClientLedgerStorage(t, db, "client-shared")
	if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("enable query_only: %v", err)
	}
	queryOnly, err := repository.GetClientLedger(ctx, "client-shared")
	if err != nil {
		t.Fatalf("query_only GetClientLedger() error = %v", err)
	}
	after := captureClientLedgerStorage(t, db, "client-shared")
	if !reflect.DeepEqual(queryOnly, got) || !reflect.DeepEqual(before, after) {
		t.Fatalf("query_only read changed result or storage: result=%#v before=%#v after=%#v", queryOnly, before, after)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close Controller database: %v", err)
	}
	reopened := openControllerDB(t, dbPath)
	if _, err := app.RunControllerMigrations(ctx, reopened); err != nil {
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	reopenedLedger, err := storetraffic.NewContributionRepository(reopened).GetClientLedger(ctx, "client-shared")
	if err != nil {
		t.Fatalf("reopened GetClientLedger() error = %v", err)
	}
	if !reflect.DeepEqual(reopenedLedger, got) {
		t.Fatalf("reopened ledger = %#v, want %#v", reopenedLedger, got)
	}
}

func TestContributionRepositoryGetClientLedgerErrors(t *testing.T) {
	ctx := context.Background()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "controller.db"))
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	repository := storetraffic.NewContributionRepository(db)

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	got, err := repository.GetClientLedger(canceled, "client-canceled")
	if !reflect.DeepEqual(got, controllertraffic.ClientLedger{}) || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled GetClientLedger() = %#v, %v, want zero result and context.Canceled", got, err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
	got, err = repository.GetClientLedger(ctx, "client-closed")
	var domainErr *derrors.DomainError
	if !reflect.DeepEqual(got, controllertraffic.ClientLedger{}) || err == nil || !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("closed-db GetClientLedger() = %#v, %v, want zero result and retained cause", got, err)
	}

	parseDB := openControllerDB(t, filepath.Join(t.TempDir(), "controller-parse.db"))
	if _, err := app.RunControllerMigrations(ctx, parseDB); err != nil {
		t.Fatalf("parse database migrations error = %v", err)
	}
	if _, err := parseDB.Exec(`
INSERT INTO client_contribution_watermarks
    (node_id, client_id, uplink_high_watermark, downlink_high_watermark, source, source_updated_at, received_at)
VALUES ('node-parse', 'client-parse', 1, 2, 'persisted_node_counters', 'not-a-time', '2026-09-21T01:02:03.000000004Z')`); err != nil {
		t.Fatalf("seed malformed watermark: %v", err)
	}
	got, err = storetraffic.NewContributionRepository(parseDB).GetClientLedger(ctx, "client-parse")
	var parseErr *time.ParseError
	if !reflect.DeepEqual(got, controllertraffic.ClientLedger{}) || !errors.As(err, &parseErr) {
		t.Fatalf("malformed timestamp GetClientLedger() = %#v, %v, want zero result and time.ParseError", got, err)
	}
}

type clientLedgerStorage struct {
	Usage      *clientLedgerUsageStorage
	Watermarks []clientLedgerWatermarkStorage
}

type clientLedgerUsageStorage struct {
	LifetimeUplink   int64
	LifetimeDownlink int64
	CycleUplink      int64
	CycleDownlink    int64
	ReceivedAt       string
}

type clientLedgerWatermarkStorage struct {
	NodeID                string
	UplinkHighWatermark   int64
	DownlinkHighWatermark int64
	Source                string
	SourceUpdatedAt       string
	ReceivedAt            string
}

func captureClientLedgerStorage(t *testing.T, db *sql.DB, clientID string) clientLedgerStorage {
	t.Helper()
	storage := clientLedgerStorage{Watermarks: make([]clientLedgerWatermarkStorage, 0)}
	var usage clientLedgerUsageStorage
	err := db.QueryRow(`
SELECT lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at
FROM client_traffic_usage
WHERE client_id = ?`, clientID).Scan(
		&usage.LifetimeUplink,
		&usage.LifetimeDownlink,
		&usage.CycleUplink,
		&usage.CycleDownlink,
		&usage.ReceivedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		storage.Usage = nil
	} else if err != nil {
		t.Fatalf("capture usage %q: %v", clientID, err)
	} else {
		storage.Usage = &usage
	}
	rows, err := db.Query(`
SELECT node_id, uplink_high_watermark, downlink_high_watermark, source, source_updated_at, received_at
FROM client_contribution_watermarks
WHERE client_id = ?
ORDER BY node_id`, clientID)
	if err != nil {
		t.Fatalf("capture watermarks %q: %v", clientID, err)
	}
	defer rows.Close()
	for rows.Next() {
		var watermark clientLedgerWatermarkStorage
		if err := rows.Scan(&watermark.NodeID, &watermark.UplinkHighWatermark, &watermark.DownlinkHighWatermark, &watermark.Source, &watermark.SourceUpdatedAt, &watermark.ReceivedAt); err != nil {
			t.Fatalf("capture watermark %q: %v", clientID, err)
		}
		storage.Watermarks = append(storage.Watermarks, watermark)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("capture watermark rows %q: %v", clientID, err)
	}
	return storage
}
