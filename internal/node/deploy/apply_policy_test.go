package deploy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestApplyPolicyDocumentStoresAllModesFromBundleTrafficPolicy(t *testing.T) {
	cases := []struct {
		name string
		mode contractpolicy.NodeUsageMode
	}{
		{name: "max_in_out", mode: contractpolicy.NodeUsageModeMaxInOut},
		{name: "sum_in_out", mode: contractpolicy.NodeUsageModeSumInOut},
		{name: "outbound_only", mode: contractpolicy.NodeUsageModeOutboundOnly},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := bundle.NewBundle(bundle.Manifest{})
			if err := policy.AddComponent(bundle.ComponentDescriptor{
				Kind: bundle.KindTrafficPolicy,
				JSON: json.RawMessage(`{"node_usage_mode":"` + string(tc.mode) + `"}`),
			}); err != nil {
				t.Fatalf("AddComponent(): %v", err)
			}

			store := &recordingTrafficPolicyStore{}
			got, err := ApplyPolicyDocument(context.Background(), policy.TrafficPolicy(), store)
			if err != nil {
				t.Fatalf("ApplyPolicyDocument() error = %v", err)
			}
			if got != (PolicyApplyResult{Applied: true}) {
				t.Fatalf("ApplyPolicyDocument() result = %#v, want applied result", got)
			}
			if store.calls != 1 {
				t.Fatalf("ReplaceCurrentTrafficPolicy() calls = %d, want 1", store.calls)
			}
			want := contractpolicy.TrafficPolicyDocument{NodeUsageMode: tc.mode}
			if store.policy != want {
				t.Fatalf("stored policy = %#v, want %#v", store.policy, want)
			}
		})
	}
}

func TestApplyPolicyDocumentRejectsStrictDecodeFailuresWithoutStore(t *testing.T) {
	cases := []struct {
		name   string
		policy json.RawMessage
	}{
		{name: "missing mode", policy: json.RawMessage(`{}`)},
		{name: "unknown mode", policy: json.RawMessage(`{"node_usage_mode":"invalid"}`)},
		{name: "unknown field", policy: json.RawMessage(`{"node_usage_mode":"sum_in_out","extra":true}`)},
		{name: "malformed JSON", policy: json.RawMessage(`{"node_usage_mode":`)},
		{name: "extra JSON value", policy: json.RawMessage(`{"node_usage_mode":"sum_in_out"}{}`)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &recordingTrafficPolicyStore{}
			got, err := ApplyPolicyDocument(context.Background(), tc.policy, store)
			if err == nil {
				t.Fatal("ApplyPolicyDocument() error = nil, want strict decode/validation error")
			}
			if got != (PolicyApplyResult{}) {
				t.Fatalf("ApplyPolicyDocument() result = %#v on error, want zero result", got)
			}
			if store.calls != 0 {
				t.Fatalf("ReplaceCurrentTrafficPolicy() calls = %d, want 0", store.calls)
			}
		})
	}
}

func TestApplyPolicyDocumentStopsOnStoreFailureAndPreservesCause(t *testing.T) {
	cause := errors.New("policy store unavailable")
	store := &recordingTrafficPolicyStore{err: cause}

	got, err := ApplyPolicyDocument(
		context.Background(),
		json.RawMessage(`{"node_usage_mode":"sum_in_out"}`),
		store,
	)
	if err == nil {
		t.Fatal("ApplyPolicyDocument() error = nil, want store error")
	}
	if !errors.Is(err, cause) {
		t.Fatalf("errors.Is(err, cause) = false: %v", err)
	}
	if got != (PolicyApplyResult{}) {
		t.Fatalf("ApplyPolicyDocument() result = %#v on store error, want zero result", got)
	}
	if store.calls != 1 {
		t.Fatalf("ReplaceCurrentTrafficPolicy() calls = %d, want 1", store.calls)
	}
}

func TestApplyPolicyDocumentRealRepositorySuccessPreservesCounters(t *testing.T) {
	db := openApplyPolicyTestDB(t)
	seedApplyPolicyCounter(t, db)
	repo := statepolicy.NewRepository(db)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeMaxInOut,
	}); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	before := readApplyPolicyCounter(t, db)

	got, err := ApplyPolicyDocument(
		context.Background(),
		json.RawMessage(`{"node_usage_mode":"outbound_only"}`),
		repo,
	)
	if err != nil {
		t.Fatalf("ApplyPolicyDocument() error = %v", err)
	}
	if got != (PolicyApplyResult{Applied: true}) {
		t.Fatalf("ApplyPolicyDocument() result = %#v, want applied result", got)
	}
	assertApplyPolicyMode(t, repo, contractpolicy.NodeUsageModeOutboundOnly)
	if after := readApplyPolicyCounter(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("traffic counter changed from %#v to %#v", before, after)
	}
}

func TestApplyPolicyDocumentRealRepositoryFailurePreservesPolicyAndCounters(t *testing.T) {
	db := openApplyPolicyTestDB(t)
	seedApplyPolicyCounter(t, db)
	repo := statepolicy.NewRepository(db)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeSumInOut,
	}); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	before := readApplyPolicyCounter(t, db)

	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TRIGGER reject_current_policy_update
BEFORE UPDATE ON current_traffic_policy
BEGIN
    SELECT RAISE(ABORT, 'policy store failure');
END`); err != nil {
		t.Fatalf("create policy failure trigger: %v", err)
	}

	got, err := ApplyPolicyDocument(
		context.Background(),
		json.RawMessage(`{"node_usage_mode":"outbound_only"}`),
		repo,
	)
	if err == nil {
		t.Fatal("ApplyPolicyDocument() error = nil, want store failure")
	}
	if got != (PolicyApplyResult{}) {
		t.Fatalf("ApplyPolicyDocument() result = %#v on store error, want zero result", got)
	}
	assertApplyPolicyMode(t, repo, contractpolicy.NodeUsageModeSumInOut)
	if after := readApplyPolicyCounter(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("traffic counter changed from %#v to %#v", before, after)
	}
}

type recordingTrafficPolicyStore struct {
	calls  int
	policy contractpolicy.TrafficPolicyDocument
	err    error
}

func (s *recordingTrafficPolicyStore) ReplaceCurrentTrafficPolicy(_ context.Context, policy contractpolicy.TrafficPolicyDocument) error {
	s.calls++
	s.policy = policy
	return s.err
}

type applyPolicyCounterRow struct {
	uplinkTotal     int64
	downlinkTotal   int64
	cycleUsage      int64
	lastRawUplink   int64
	lastRawDownlink int64
	xrayBootID      string
	updatedAt       string
}

func openApplyPolicyTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		_ = db.Close()
		t.Fatalf("MigrateStateDB(): %v", err)
	}
	tx, err := db.Begin()
	if err != nil {
		_ = db.Close()
		t.Fatalf("begin traffic migrations: %v", err)
	}
	for _, migration := range trafficmigrations.Definitions() {
		if err := migration.Up(tx); err != nil {
			_ = tx.Rollback()
			_ = db.Close()
			t.Fatalf("apply traffic migration %d (%s): %v", migration.Version, migration.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		_ = db.Close()
		t.Fatalf("commit traffic migrations: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func seedApplyPolicyCounter(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec(`
INSERT INTO traffic_counters (
    scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
    last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
) VALUES ('node', 'node-a', 11, 13, 24, 101, 202, 'boot-a', '2026-08-24T00:00:00Z')`)
	if err != nil {
		t.Fatalf("seed traffic counter: %v", err)
	}
}

func readApplyPolicyCounter(t *testing.T, db *sql.DB) applyPolicyCounterRow {
	t.Helper()
	var row applyPolicyCounterRow
	err := db.QueryRow(`
SELECT uplink_total, downlink_total, cycle_usage,
       last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
FROM traffic_counters
WHERE scope_type = 'node' AND scope_id = 'node-a'`).Scan(
		&row.uplinkTotal,
		&row.downlinkTotal,
		&row.cycleUsage,
		&row.lastRawUplink,
		&row.lastRawDownlink,
		&row.xrayBootID,
		&row.updatedAt,
	)
	if err != nil {
		t.Fatalf("read traffic counter: %v", err)
	}
	return row
}

func assertApplyPolicyMode(t *testing.T, repo *statepolicy.Repository, want contractpolicy.NodeUsageMode) {
	t.Helper()
	got, err := repo.CurrentNodeUsageMode(context.Background())
	if err != nil {
		t.Fatalf("CurrentNodeUsageMode() error = %v", err)
	}
	if got != want {
		t.Fatalf("CurrentNodeUsageMode() = %q, want %q", got, want)
	}
}
