package traffic_test

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

func TestClientEligibilityServiceReadsGlobalCurrentCycle(t *testing.T) {
	ctx := context.Background()
	db := openClientEligibilityDB(t)
	policyReader := storetraffic.NewRepository(db)
	ledgerReader := storetraffic.NewContributionRepository(db)
	service := controllertraffic.NewClientEligibilityService(policyReader, ledgerReader)
	clientID := " client-main "
	expiresAt := time.Date(2030, 1, 2, 3, 4, 5, 123456789, time.FixedZone("input", 8*60*60))
	storedExpiry := expiresAt.UTC()

	for _, node := range []struct {
		id   string
		up   int64
		down int64
	}{
		{"node-a", 80, 40},
		{"node-b", 20, 10},
	} {
		_, err := ledgerReader.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{
			NodeID: node.id,
			Source: "persisted_node_counters",
			Clients: []trafficcontract.DirectionalTrafficObservation{{
				ScopeID: clientID, UplinkTotal: node.up, DownlinkTotal: node.down, UpdatedAt: expiresAt,
			}},
		})
		if err != nil {
			t.Fatalf("IngestClientContributions(%s): %v", node.id, err)
		}
	}
	// Model only a future B-cycle reset in the fixture. Lifetime and per-Node
	// booked watermarks retain both contributions.
	if _, err := db.Exec(`UPDATE client_traffic_usage SET cycle_uplink = 4, cycle_downlink = 5 WHERE client_id = ?`, clientID); err != nil {
		t.Fatalf("set future B cycle: %v", err)
	}
	ledger, err := ledgerReader.GetClientLedger(ctx, clientID)
	if err != nil || ledger.Usage == nil || ledger.Usage.LifetimeUplink != 100 || ledger.Usage.LifetimeDownlink != 50 ||
		ledger.Usage.CycleUplink != 4 || ledger.Usage.CycleDownlink != 5 || len(ledger.Watermarks) != 2 ||
		ledger.Watermarks[0].UplinkHighWatermark != 80 || ledger.Watermarks[1].UplinkHighWatermark != 20 {
		t.Fatalf("two-Node history/current-cycle fixture = %#v, %v", ledger, err)
	}

	for _, tc := range []struct {
		name     string
		enabled  bool
		quota    int64
		expiry   *time.Time
		now      time.Time
		eligible bool
		reason   controllertraffic.ClientEligibilityReason
	}{
		{"under quota and before expiry", true, 10, &expiresAt, expiresAt.Add(-time.Nanosecond), true, ""},
		{"at expiry", true, 10, &expiresAt, expiresAt, false, controllertraffic.ClientEligibilityReasonExpired},
		{"after expiry", true, 10, &expiresAt, expiresAt.Add(time.Nanosecond), false, controllertraffic.ClientEligibilityReasonExpired},
		{"at quota", true, 9, nil, expiresAt, false, controllertraffic.ClientEligibilityReasonQuotaExhausted},
		{"above quota", true, 8, nil, expiresAt, false, controllertraffic.ClientEligibilityReasonQuotaExhausted},
		{"zero quota", true, 0, nil, expiresAt, false, controllertraffic.ClientEligibilityReasonQuotaExhausted},
		{"disabled wins", false, 0, &expiresAt, expiresAt, false, controllertraffic.ClientEligibilityReasonDisabled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := policyReader.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{
				ClientID: clientID, QuotaBytes: tc.quota, Enabled: tc.enabled, ExpiresAt: tc.expiry,
			})
			if err != nil {
				t.Fatal(err)
			}
			beforePolicy, err := policyReader.GetClientPolicy(ctx, clientID)
			if err != nil {
				t.Fatal(err)
			}
			beforeLedger, err := ledgerReader.GetClientLedger(ctx, clientID)
			if err != nil {
				t.Fatal(err)
			}
			beforeChanges := clientEligibilityTotalChanges(t, db)

			got, err := service.GetClientEligibility(ctx, clientID, tc.now)
			if err != nil {
				t.Fatalf("GetClientEligibility: %v", err)
			}
			want := controllertraffic.ClientEligibility{
				ClientID: clientID, Eligible: tc.eligible, Reason: tc.reason,
			}
			if tc.expiry != nil {
				want.ExpiresAt = &storedExpiry
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("GetClientEligibility = %#v, want %#v", got, want)
			}
			assertClientEligibilityReadOnly(t, db, policyReader, ledgerReader, clientID, beforePolicy, beforeLedger, beforeChanges)
		})
	}

	// Both cycle directions fit int64 individually, but their sum does not.
	if _, err := db.Exec(`UPDATE client_traffic_usage SET cycle_uplink = ?, cycle_downlink = 5 WHERE client_id = ?`, int64(math.MaxInt64-2), clientID); err != nil {
		t.Fatal(err)
	}
	if _, err := policyReader.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: clientID, QuotaBytes: math.MaxInt64, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	beforePolicy, err := policyReader.GetClientPolicy(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	beforeLedger, err := ledgerReader.GetClientLedger(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	beforeChanges := clientEligibilityTotalChanges(t, db)
	got, err := service.GetClientEligibility(ctx, clientID, expiresAt)
	if err != nil || got != (controllertraffic.ClientEligibility{ClientID: clientID, Reason: controllertraffic.ClientEligibilityReasonQuotaExhausted}) {
		t.Fatalf("overflow-safe quota = %#v, %v", got, err)
	}
	assertClientEligibilityReadOnly(t, db, policyReader, ledgerReader, clientID, beforePolicy, beforeLedger, beforeChanges)
}

func TestClientEligibilityServiceEmptyAndZeroUsage(t *testing.T) {
	ctx := context.Background()
	db := openClientEligibilityDB(t)
	policyReader := storetraffic.NewRepository(db)
	ledgerReader := storetraffic.NewContributionRepository(db)
	service := controllertraffic.NewClientEligibilityService(policyReader, ledgerReader)
	now := time.Date(2030, 1, 2, 3, 4, 5, 123456789, time.UTC)
	if _, err := ledgerReader.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{
		NodeID: "node-zero", Source: "persisted_node_counters",
		Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: "zero-watermark", UpdatedAt: now}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO client_traffic_usage
		(client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)
		VALUES (?, 0, 0, 0, 0, ?)`, "real-zero-usage", now.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		clientID string
		quota    int64
		usage    bool
	}{
		{"empty-ledger", 1, false},
		{"zero-watermark", 1, false},
		{"real-zero-usage", 1, true},
		{"zero-quota-empty-ledger", 0, false},
	} {
		t.Run(tc.clientID, func(t *testing.T) {
			if _, err := policyReader.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: tc.clientID, QuotaBytes: tc.quota, Enabled: true}); err != nil {
				t.Fatal(err)
			}
			beforePolicy, err := policyReader.GetClientPolicy(ctx, tc.clientID)
			if err != nil {
				t.Fatal(err)
			}
			beforeLedger, err := ledgerReader.GetClientLedger(ctx, tc.clientID)
			if err != nil || (beforeLedger.Usage != nil) != tc.usage {
				t.Fatalf("usage fixture = %#v, %v", beforeLedger, err)
			}
			if tc.clientID == "zero-watermark" && (len(beforeLedger.Watermarks) != 1 || beforeLedger.Watermarks[0].UplinkHighWatermark != 0) {
				t.Fatalf("zero watermark fixture = %#v", beforeLedger)
			}
			beforeChanges := clientEligibilityTotalChanges(t, db)
			got, err := service.GetClientEligibility(ctx, tc.clientID, now)
			if err != nil {
				t.Fatal(err)
			}
			want := controllertraffic.ClientEligibility{ClientID: tc.clientID, Eligible: tc.quota > 0}
			if tc.quota == 0 {
				want.Reason = controllertraffic.ClientEligibilityReasonQuotaExhausted
			}
			if got != want {
				t.Fatalf("GetClientEligibility = %#v, want %#v", got, want)
			}
			assertClientEligibilityReadOnly(t, db, policyReader, ledgerReader, tc.clientID, beforePolicy, beforeLedger, beforeChanges)
		})
	}
}

func TestClientEligibilityServicePreservesReaderFailures(t *testing.T) {
	ctx := context.Background()
	db := openClientEligibilityDB(t)
	policyReader := storetraffic.NewRepository(db)
	ledgerReader := storetraffic.NewContributionRepository(db)
	countedLedger := &countingClientEligibilityLedger{reader: ledgerReader}
	service := controllertraffic.NewClientEligibilityService(policyReader, countedLedger)
	got, err := service.GetClientEligibility(ctx, "missing-policy", time.Time{})
	if got != (controllertraffic.ClientEligibility{}) || !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) || countedLedger.calls != 0 {
		t.Fatalf("missing policy = %#v, %v, ledger calls %d", got, err, countedLedger.calls)
	}

	clientID := "bad-ledger"
	if _, err := policyReader.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: clientID, QuotaBytes: 10, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO client_traffic_usage
		(client_id, lifetime_uplink, lifetime_downlink, cycle_uplink, cycle_downlink, received_at)
		VALUES (?, 1, 0, 1, 0, ?)`, clientID, "invalid-time"); err != nil {
		t.Fatal(err)
	}
	beforeChanges := clientEligibilityTotalChanges(t, db)
	got, err = service.GetClientEligibility(ctx, clientID, time.Time{})
	var parseErr *time.ParseError
	if got != (controllertraffic.ClientEligibility{}) || !errors.As(err, &parseErr) || countedLedger.calls != 1 {
		t.Fatalf("real ledger parse failure = %#v, %v, ledger calls %d", got, err, countedLedger.calls)
	}
	if after := clientEligibilityTotalChanges(t, db); after != beforeChanges {
		t.Fatalf("failed read changed SQLite: %d -> %d", beforeChanges, after)
	}
}

type countingClientEligibilityLedger struct {
	reader controllertraffic.ClientLedgerReader
	calls  int
}

func (r *countingClientEligibilityLedger) GetClientLedger(ctx context.Context, clientID string) (controllertraffic.ClientLedger, error) {
	r.calls++
	return r.reader.GetClientLedger(ctx, clientID)
}

func openClientEligibilityDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	return db
}

func clientEligibilityTotalChanges(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var changes int64
	if err := db.QueryRow(`SELECT total_changes()`).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	return changes
}

func assertClientEligibilityReadOnly(t *testing.T, db *sql.DB, policyReader *storetraffic.Repository, ledgerReader *storetraffic.ContributionRepository, clientID string, beforePolicy controllertraffic.GlobalClientPolicy, beforeLedger controllertraffic.ClientLedger, beforeChanges int64) {
	t.Helper()
	ctx := context.Background()
	afterPolicy, err := policyReader.GetClientPolicy(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	afterLedger, err := ledgerReader.GetClientLedger(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if changes := clientEligibilityTotalChanges(t, db); changes != beforeChanges || !reflect.DeepEqual(afterPolicy, beforePolicy) || !reflect.DeepEqual(afterLedger, beforeLedger) {
		t.Fatalf("eligibility read changed SQLite: changes %d -> %d, policy %#v -> %#v, ledger %#v -> %#v", beforeChanges, changes, beforePolicy, afterPolicy, beforeLedger, afterLedger)
	}
}
