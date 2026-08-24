package trafficpolicy

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestCurrentPolicyMigrationDefinitionUsesUniqueVersion(t *testing.T) {
	counterDefinitions := trafficmigrations.Definitions()
	policyDefinitions := trafficmigrations.CurrentPolicyDefinitions()
	if len(counterDefinitions) != 1 || len(policyDefinitions) != 1 {
		t.Fatalf("migration definitions = (%d, %d), want one counter and one policy", len(counterDefinitions), len(policyDefinitions))
	}
	if counterDefinitions[0].Version == policyDefinitions[0].Version {
		t.Fatalf("counter and policy migration versions both equal %d", counterDefinitions[0].Version)
	}
	if policyDefinitions[0].Version != trafficmigrations.CurrentTrafficPolicyMigrationVersion {
		t.Fatalf("policy migration version = %d, want %d", policyDefinitions[0].Version, trafficmigrations.CurrentTrafficPolicyMigrationVersion)
	}
}

func TestRepositoryReplaceAndReadKeepsSingletonAndCountersUnchanged(t *testing.T) {
	db := openPolicyTestDB(t)
	seedTrafficCounter(t, db)
	before := readTrafficCounter(t, db)
	repo := NewRepository(db)

	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeMaxInOut,
	}); err != nil {
		t.Fatalf("first ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	assertCurrentPolicyRowCount(t, db, 1)
	assertCurrentMode(t, repo, contractpolicy.NodeUsageModeMaxInOut)

	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeOutboundOnly,
	}); err != nil {
		t.Fatalf("second ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	assertCurrentPolicyRowCount(t, db, 1)
	assertCurrentMode(t, repo, contractpolicy.NodeUsageModeOutboundOnly)

	after := readTrafficCounter(t, db)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("traffic counter changed from %#v to %#v", before, after)
	}
}

func TestRepositoryCurrentPolicyPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	first := openPolicyTestDBAt(t, path)
	if err := NewRepository(first).ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeSumInOut,
	}); err != nil {
		t.Fatalf("ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(reopened): %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	assertCurrentMode(t, NewRepository(reopened), contractpolicy.NodeUsageModeSumInOut)
}

func TestRepositoryCurrentNodeUsageModeMissingPreservesNotFoundIdentity(t *testing.T) {
	db := openPolicyTestDB(t)

	_, err := NewRepository(db).CurrentNodeUsageMode(context.Background())
	if err == nil {
		t.Fatal("CurrentNodeUsageMode() error = nil, want not-found error")
	}
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) = false: %v", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("CurrentNodeUsageMode() error = %T, want DomainError", err)
	}
	if domainErr.Op != readOperation || domainErr.Err == nil {
		t.Fatalf("missing error = %#v, want read operation and SQL cause", domainErr)
	}
}

func TestRepositoryCurrentNodeUsageModeRejectsInvalidStoredValue(t *testing.T) {
	db := openPolicyTestDB(t)
	if _, err := db.Exec(`INSERT INTO current_traffic_policy (singleton_id, node_usage_mode) VALUES (1, 'invalid')`); err != nil {
		t.Fatalf("seed invalid policy: %v", err)
	}

	_, err := NewRepository(db).CurrentNodeUsageMode(context.Background())
	if err == nil {
		t.Fatal("CurrentNodeUsageMode() error = nil, want invalid stored-value error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("CurrentNodeUsageMode() error = %T, want DomainError", err)
	}
	if domainErr.Code != CodeCurrentTrafficPolicyInvalid || domainErr.Op != readOperation || domainErr.Err == nil {
		t.Fatalf("invalid stored-value error = %#v, want invalid code/read operation/cause", domainErr)
	}
	if errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("invalid stored-value error classified as not found: %v", err)
	}
}

func TestRepositoryReadFailurePreservesDatabaseCause(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	_, err = NewRepository(db).CurrentNodeUsageMode(context.Background())
	if err == nil {
		t.Fatal("CurrentNodeUsageMode() error = nil on closed database")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("CurrentNodeUsageMode() error = %T, want DomainError", err)
	}
	if domainErr.Code != CodeCurrentTrafficPolicyReadFailed || domainErr.Err == nil {
		t.Fatalf("read failure = %#v, want read-failed code with cause", domainErr)
	}
	if !strings.Contains(strings.ToLower(domainErr.Err.Error()), "closed") {
		t.Fatalf("read failure cause = %q, want closed-database detail", domainErr.Err)
	}
}

func TestRepositoryReplaceFailurePreservesDatabaseCause(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	err = NewRepository(db).ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeMaxInOut,
	})
	if err == nil {
		t.Fatal("ReplaceCurrentTrafficPolicy() error = nil without policy migration")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("ReplaceCurrentTrafficPolicy() error = %T, want DomainError", err)
	}
	if domainErr.Code != CodeCurrentTrafficPolicyReplaceFailed || domainErr.Err == nil {
		t.Fatalf("replace failure = %#v, want replace-failed code with cause", domainErr)
	}
}

func openPolicyTestDB(t *testing.T) *sql.DB {
	return openPolicyTestDBAt(t, filepath.Join(t.TempDir(), "state.db"))
}

func openPolicyTestDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q): %v", path, err)
	}
	applyTrafficMigrations(t, db)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func applyTrafficMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	definitions := append([]nodemigrations.Migration{}, trafficmigrations.Definitions()...)
	definitions = append(definitions, trafficmigrations.CurrentPolicyDefinitions()...)
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin traffic migrations: %v", err)
	}
	for _, definition := range definitions {
		if err := definition.Up(tx); err != nil {
			_ = tx.Rollback()
			t.Fatalf("apply migration %d (%s): %v", definition.Version, definition.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit traffic migrations: %v", err)
	}
}

func seedTrafficCounter(t *testing.T, db *sql.DB) {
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

type counterRow struct {
	scopeType       string
	scopeID         string
	uplinkTotal     int64
	downlinkTotal   int64
	cycleUsage      int64
	lastRawUplink   int64
	lastRawDownlink int64
	xrayBootID      string
	updatedAt       string
}

func readTrafficCounter(t *testing.T, db *sql.DB) counterRow {
	t.Helper()
	var row counterRow
	err := db.QueryRow(`
SELECT scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
       last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
FROM traffic_counters
WHERE scope_type = 'node' AND scope_id = 'node-a'`).Scan(
		&row.scopeType,
		&row.scopeID,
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

func assertCurrentPolicyRowCount(t *testing.T, db *sql.DB, want int) {
	t.Helper()
	var got int
	if err := db.QueryRow(`SELECT COUNT(*) FROM current_traffic_policy`).Scan(&got); err != nil {
		t.Fatalf("count current policy rows: %v", err)
	}
	if got != want {
		t.Fatalf("current policy row count = %d, want %d", got, want)
	}
}

func assertCurrentMode(t *testing.T, repo *Repository, want contractpolicy.NodeUsageMode) {
	t.Helper()
	got, err := repo.CurrentNodeUsageMode(context.Background())
	if err != nil {
		t.Fatalf("CurrentNodeUsageMode() error = %v", err)
	}
	if got != want {
		t.Fatalf("CurrentNodeUsageMode() = %q, want %q", got, want)
	}
}
