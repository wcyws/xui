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

func TestCurrentPolicyMigrationDefinitionsUseUniqueVersions(t *testing.T) {
	definitions := trafficmigrations.Definitions()
	if len(definitions) != 4 {
		t.Fatalf("traffic migration definitions = %d, want ordered v2, v3, v5, and v7 definitions", len(definitions))
	}
	wantVersions := []int{
		trafficmigrations.TrafficCountersMigrationVersion,
		trafficmigrations.CurrentTrafficPolicyMigrationVersion,
		trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion,
		trafficmigrations.EnforcementStatesMigrationVersion,
	}
	for i, want := range wantVersions {
		if definitions[i].Version != want {
			t.Fatalf("traffic migration definition[%d].Version = %d, want %d", i, definitions[i].Version, want)
		}
	}
	if definitions[0].Version == definitions[1].Version || definitions[1].Version == definitions[2].Version || definitions[2].Version == definitions[3].Version {
		t.Fatalf("traffic migration versions are not unique: %#v", wantVersions)
	}
}

func TestRepositoryReplaceAndReadKeepsSingletonAndCountersUnchanged(t *testing.T) {
	db := openPolicyTestDB(t)
	seedTrafficCounter(t, db)
	before := readTrafficCounter(t, db)
	repo := NewRepository(db)

	first := samplePolicy(contractpolicy.NodeUsageModeMaxInOut)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), first); err != nil {
		t.Fatalf("first ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	assertCurrentPolicy(t, repo, first)
	assertCurrentPolicyRowCount(t, db, 1)

	second := samplePolicy(contractpolicy.NodeUsageModeOutboundOnly)
	second.ClientIdentities[0].XrayUserStatIdentity = "xui-client:client-b"
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), second); err != nil {
		t.Fatalf("second ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	assertCurrentPolicy(t, repo, second)
	assertCurrentPolicyRowCount(t, db, 1)

	after := readTrafficCounter(t, db)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("traffic counter changed from %#v to %#v", before, after)
	}
}

func TestRepositoryCurrentPolicyPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	first := openPolicyTestDBAt(t, path)
	want := samplePolicy(contractpolicy.NodeUsageModeSumInOut)
	if err := NewRepository(first).ReplaceCurrentTrafficPolicy(context.Background(), want); err != nil {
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
	assertCurrentPolicy(t, NewRepository(reopened), want)
}

func TestRepositoryCurrentTrafficCollectionPolicyMissingPreservesNotFoundIdentity(t *testing.T) {
	db := openPolicyTestDB(t)

	_, err := NewRepository(db).CurrentTrafficCollectionPolicy(context.Background())
	if err == nil {
		t.Fatal("CurrentTrafficCollectionPolicy() error = nil, want not-found error")
	}
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) = false: %v", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("CurrentTrafficCollectionPolicy() error = %T, want DomainError", err)
	}
	if domainErr.Op != readOperation || domainErr.Err == nil {
		t.Fatalf("missing error = %#v, want read operation and SQL cause", domainErr)
	}
}

func TestRepositoryCurrentTrafficCollectionPolicyRejectsInvalidStoredValue(t *testing.T) {
	db := openPolicyTestDB(t)
	if _, err := db.Exec(`INSERT INTO current_traffic_policy (singleton_id, node_usage_mode, policy_json) VALUES (1, 'invalid', ?)`,
		`{"node_usage_mode":"invalid","client_identities":[],"inbound_identities":[],"outbound_identities":[]}`); err != nil {
		t.Fatalf("seed invalid policy: %v", err)
	}

	_, err := NewRepository(db).CurrentTrafficCollectionPolicy(context.Background())
	assertInvalidPolicyRead(t, err)
}

func TestRepositoryCurrentTrafficCollectionPolicyRejectsCorruptStoredJSON(t *testing.T) {
	db := openPolicyTestDB(t)
	repo := NewRepository(db)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), samplePolicy(contractpolicy.NodeUsageModeSumInOut)); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	if _, err := db.Exec(`UPDATE current_traffic_policy SET policy_json = '{'`); err != nil {
		t.Fatalf("corrupt current policy JSON: %v", err)
	}

	_, err := repo.CurrentTrafficCollectionPolicy(context.Background())
	assertInvalidPolicyRead(t, err)
}

func TestRepositoryCurrentTrafficCollectionPolicyRejectsStoredModeMismatch(t *testing.T) {
	db := openPolicyTestDB(t)
	repo := NewRepository(db)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), samplePolicy(contractpolicy.NodeUsageModeSumInOut)); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	if _, err := db.Exec(`UPDATE current_traffic_policy SET node_usage_mode = 'outbound_only'`); err != nil {
		t.Fatalf("corrupt current policy mode: %v", err)
	}

	_, err := repo.CurrentTrafficCollectionPolicy(context.Background())
	assertInvalidPolicyRead(t, err)
}

func TestRepositoryReadFailurePreservesDatabaseCause(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	_, err = NewRepository(db).CurrentTrafficCollectionPolicy(context.Background())
	if err == nil {
		t.Fatal("CurrentTrafficCollectionPolicy() error = nil on closed database")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("CurrentTrafficCollectionPolicy() error = %T, want DomainError", err)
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

	err = NewRepository(db).ReplaceCurrentTrafficPolicy(context.Background(), samplePolicy(contractpolicy.NodeUsageModeMaxInOut))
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

func TestRepositoryFailedReplacementLeavesPolicyAndCountersUnchanged(t *testing.T) {
	db := openPolicyTestDB(t)
	seedTrafficCounter(t, db)
	repo := NewRepository(db)
	oldPolicy := samplePolicy(contractpolicy.NodeUsageModeSumInOut)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), oldPolicy); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	beforeCounter := readTrafficCounter(t, db)

	if _, err := db.Exec(`CREATE TRIGGER reject_current_policy_update
BEFORE UPDATE ON current_traffic_policy
BEGIN
    SELECT RAISE(ABORT, 'policy store failure');
END`); err != nil {
		t.Fatalf("create policy failure trigger: %v", err)
	}
	newPolicy := samplePolicy(contractpolicy.NodeUsageModeOutboundOnly)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), newPolicy); err == nil {
		t.Fatal("ReplaceCurrentTrafficPolicy() error = nil, want trigger failure")
	}
	assertCurrentPolicy(t, repo, oldPolicy)
	if after := readTrafficCounter(t, db); !reflect.DeepEqual(after, beforeCounter) {
		t.Fatalf("traffic counter changed from %#v to %#v", beforeCounter, after)
	}
}

func TestRepositoryInvalidReplacementLeavesPolicyAndCountersUnchanged(t *testing.T) {
	db := openPolicyTestDB(t)
	seedTrafficCounter(t, db)
	repo := NewRepository(db)
	oldPolicy := samplePolicy(contractpolicy.NodeUsageModeSumInOut)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), oldPolicy); err != nil {
		t.Fatalf("seed current policy: %v", err)
	}
	beforeCounter := readTrafficCounter(t, db)

	invalidPolicy := samplePolicy(contractpolicy.NodeUsageModeOutboundOnly)
	invalidPolicy.ClientIdentities = append(invalidPolicy.ClientIdentities, invalidPolicy.ClientIdentities[0])
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), invalidPolicy); err == nil {
		t.Fatal("ReplaceCurrentTrafficPolicy() error = nil, want validation failure")
	}
	assertCurrentPolicy(t, repo, oldPolicy)
	if after := readTrafficCounter(t, db); !reflect.DeepEqual(after, beforeCounter) {
		t.Fatalf("traffic counter changed from %#v to %#v", beforeCounter, after)
	}
}

func TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections(t *testing.T) {
	db := openHistoricalV3PolicyDB(t)
	report, err := statecore.MigrateStateDB(db)
	if err != nil {
		t.Fatalf("MigrateStateDB() historical v3 upgrade error = %v", err)
	}
	if report.CurrentVersion != trafficmigrations.EnforcementStatesMigrationVersion {
		t.Fatalf("MigrateStateDB() CurrentVersion = %d, want %d", report.CurrentVersion, trafficmigrations.EnforcementStatesMigrationVersion)
	}
	want := emptyPolicy(contractpolicy.NodeUsageModeSumInOut)
	repo := NewRepository(db)
	assertCurrentPolicy(t, repo, want)
	if got, err := repo.CurrentTrafficPolicy(context.Background()); !reflect.DeepEqual(got, contractpolicy.TrafficPolicyDocument{}) || err == nil || !strings.Contains(err.Error(), "required together") {
		t.Fatalf("upgraded four-field row as complete policy = %#v, %v", got, err)
	}

	var raw string
	if err := db.QueryRow(`SELECT policy_json FROM current_traffic_policy WHERE singleton_id = 1`).Scan(&raw); err != nil {
		t.Fatalf("read upgraded policy JSON: %v", err)
	}
	if raw == "" {
		t.Fatal("upgraded policy JSON is empty")
	}
}

func TestRepositoryFreshProductionMigrationSupportsFullPolicy(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB(): %v", err)
	}

	want := samplePolicy(contractpolicy.NodeUsageModeMaxInOut)
	repo := NewRepository(db)
	if err := repo.ReplaceCurrentTrafficPolicy(context.Background(), want); err != nil {
		t.Fatalf("ReplaceCurrentTrafficPolicy() after production migration: %v", err)
	}
	assertCurrentPolicy(t, repo, want)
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

func openHistoricalV3PolicyDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	if _, err := db.Exec(nodemigrations.CreateSchemaMigrationsSQL); err != nil {
		t.Fatalf("create schema migrations: %v", err)
	}
	if _, err := db.Exec(nodemigrations.CreateNodeMetaSQL); err != nil {
		t.Fatalf("create node metadata: %v", err)
	}
	if _, err := db.Exec(trafficmigrations.CreateTrafficCountersSQL); err != nil {
		t.Fatalf("create traffic counters: %v", err)
	}
	if _, err := db.Exec(trafficmigrations.CreateCurrentTrafficPolicySQL); err != nil {
		t.Fatalf("create v3 current policy: %v", err)
	}
	for _, migration := range []struct {
		version int
		name    string
	}{
		{version: 1, name: nodemigrations.CreateNodeMetaMigrationName},
		{version: trafficmigrations.TrafficCountersMigrationVersion, name: trafficmigrations.TrafficCountersMigrationName},
		{version: trafficmigrations.CurrentTrafficPolicyMigrationVersion, name: trafficmigrations.CurrentTrafficPolicyMigrationName},
	} {
		if _, err := db.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, migration.version, migration.name); err != nil {
			t.Fatalf("record migration %d: %v", migration.version, err)
		}
	}
	if _, err := db.Exec(`INSERT INTO current_traffic_policy (singleton_id, node_usage_mode) VALUES (1, ?)`, contractpolicy.NodeUsageModeSumInOut); err != nil {
		t.Fatalf("seed v3 mode-only policy: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func applyTrafficMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	definitions := trafficmigrations.Definitions()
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

func samplePolicy(mode contractpolicy.NodeUsageMode) contractpolicy.TrafficPolicyDocument {
	return contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: mode,
		ClientIdentities: []contractpolicy.ClientTrafficIdentity{{
			ClientID: "client-a", XrayUserStatIdentity: "xui-client:client-a",
		}},
		InboundIdentities: []contractpolicy.TaggedTrafficIdentity{{
			ObjectID: "inbound-a", XrayTag: "inbound-tag-a",
		}},
		OutboundIdentities: []contractpolicy.TaggedTrafficIdentity{{
			ObjectID: "outbound-a", XrayTag: "outbound-tag-a",
		}},
	}
}

func emptyPolicy(mode contractpolicy.NodeUsageMode) contractpolicy.TrafficPolicyDocument {
	return contractpolicy.TrafficPolicyDocument{
		NodeUsageMode:      mode,
		ClientIdentities:   []contractpolicy.ClientTrafficIdentity{},
		InboundIdentities:  []contractpolicy.TaggedTrafficIdentity{},
		OutboundIdentities: []contractpolicy.TaggedTrafficIdentity{},
	}
}

func assertCurrentPolicy(t *testing.T, repo *Repository, want contractpolicy.TrafficPolicyDocument) {
	t.Helper()
	got, err := repo.CurrentTrafficCollectionPolicy(context.Background())
	if err != nil {
		t.Fatalf("CurrentTrafficCollectionPolicy() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CurrentTrafficCollectionPolicy() = %#v, want %#v", got, want)
	}
}

func assertInvalidPolicyRead(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("CurrentTrafficCollectionPolicy() error = nil, want invalid stored-value error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("CurrentTrafficCollectionPolicy() error = %T, want DomainError", err)
	}
	if domainErr.Code != CodeCurrentTrafficPolicyInvalid || domainErr.Op != readOperation || domainErr.Err == nil {
		t.Fatalf("invalid stored-value error = %#v, want invalid code/read operation/cause", domainErr)
	}
	if errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("invalid stored-value error classified as not found: %v", err)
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
