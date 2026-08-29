package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/state/trafficpolicy"
	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
	_ "modernc.org/sqlite"
)

func TestMigrateStateDB_FreshDatabaseAppliesAllNodeDefinitions(t *testing.T) {
	db := openMigrationTestDB(t)

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 5 {
		t.Fatalf("Applied = %#v, want v1-v5 migrations", report.Applied)
	}
	if got := report.Applied[0]; got.Version != 1 || got.Name != nodemigrations.CreateNodeMetaMigrationName {
		t.Fatalf("Applied[0] = %#v, want version 1/%s", got, nodemigrations.CreateNodeMetaMigrationName)
	}
	if got := report.Applied[1]; got.Version != trafficmigrations.TrafficCountersMigrationVersion || got.Name != trafficmigrations.TrafficCountersMigrationName {
		t.Fatalf("Applied[1] = %#v, want version %d/%s", got, trafficmigrations.TrafficCountersMigrationVersion, trafficmigrations.TrafficCountersMigrationName)
	}
	if got := report.Applied[2]; got.Version != trafficmigrations.CurrentTrafficPolicyMigrationVersion || got.Name != trafficmigrations.CurrentTrafficPolicyMigrationName {
		t.Fatalf("Applied[2] = %#v, want version %d/%s", got, trafficmigrations.CurrentTrafficPolicyMigrationVersion, trafficmigrations.CurrentTrafficPolicyMigrationName)
	}
	if got := report.Applied[3]; got.Version != slotmigrations.CoreSlotsMigrationVersion || got.Name != slotmigrations.CoreSlotsMigrationName {
		t.Fatalf("Applied[3] = %#v, want version %d/%s", got, slotmigrations.CoreSlotsMigrationVersion, slotmigrations.CoreSlotsMigrationName)
	}
	if got := report.Applied[4]; got.Version != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion || got.Name != trafficmigrations.CurrentTrafficPolicyCollectionMigrationName {
		t.Fatalf("Applied[4] = %#v, want version %d/%s", got, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion, trafficmigrations.CurrentTrafficPolicyCollectionMigrationName)
	}
	if report.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("CurrentVersion = %d, want %d", report.CurrentVersion, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}
	if got := migrationRecords(t, db); len(got) != 5 || got[0] != report.Applied[0] || got[1] != report.Applied[1] || got[2] != report.Applied[2] || got[3] != report.Applied[3] || got[4] != report.Applied[4] {
		t.Fatalf("migration metadata = %#v, want report %#v", got, report.Applied)
	}
	if got := migrationTableNames(t, db); len(got) != 5 || got[0] != "core_slots" || got[1] != "current_traffic_policy" || got[2] != "node_meta" || got[3] != "schema_migrations" || got[4] != "traffic_counters" {
		t.Fatalf("fresh user tables = %#v, want [core_slots current_traffic_policy node_meta schema_migrations traffic_counters]", got)
	}
	assertSeededSlotPair(t, db)
}

func TestMigrateStateDB_MigratedDatabaseSupportsTrafficRepositories(t *testing.T) {
	db := openMigrationTestDB(t)
	if _, err := MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	scope := counters.TrafficScope{Type: "node", ID: "node-a"}
	counterRepo := counters.NewCounterRepo(db)
	if _, err := counterRepo.Get(scope); err == nil {
		t.Fatal("CounterRepo.Get() error = nil, want not-found for missing row")
	} else {
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("CounterRepo.Get() error = %v, want not-found identity", err)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("CounterRepo.Get() error = %v, want sql.ErrNoRows cause", err)
		}
		if strings.Contains(strings.ToLower(err.Error()), "no such table") {
			t.Fatalf("CounterRepo.Get() error = %v, want migrated table with normal not-found", err)
		}
	}

	if _, err := counterRepo.AddDelta(scope, counters.TrafficDelta{Uplink: 11, Downlink: 7}, 18, 101, 202, "boot-a"); err != nil {
		t.Fatalf("CounterRepo.AddDelta() error = %v", err)
	}
	gotCounter, err := counterRepo.Get(scope)
	if err != nil {
		t.Fatalf("CounterRepo.Get() after AddDelta() error = %v", err)
	}
	if gotCounter.UplinkTotal != 11 || gotCounter.DownlinkTotal != 7 || gotCounter.CycleUsage != 18 {
		t.Fatalf("CounterRepo.Get() = %#v, want totals (11, 7, 18)", gotCounter)
	}

	policyRepo := trafficpolicy.NewRepository(db)
	if err := policyRepo.ReplaceCurrentTrafficPolicy(context.Background(), contractpolicy.TrafficPolicyDocument{
		NodeUsageMode: contractpolicy.NodeUsageModeSumInOut,
	}); err != nil {
		t.Fatalf("ReplaceCurrentTrafficPolicy() error = %v", err)
	}
	gotMode, err := policyRepo.CurrentNodeUsageMode(context.Background())
	if err != nil {
		t.Fatalf("CurrentNodeUsageMode() error = %v", err)
	}
	if gotMode != contractpolicy.NodeUsageModeSumInOut {
		t.Fatalf("CurrentNodeUsageMode() = %q, want %q", gotMode, contractpolicy.NodeUsageModeSumInOut)
	}
}

func TestMigrateStateDB_SecondRunIsNoOp(t *testing.T) {
	db := openMigrationTestDB(t)

	if _, err := MigrateStateDB(db); err != nil {
		t.Fatalf("first MigrateStateDB() error = %v", err)
	}

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("second MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 0 {
		t.Fatalf("second Applied = %#v, want empty", report.Applied)
	}
	if report.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("second CurrentVersion = %d, want %d", report.CurrentVersion, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}
	assertSeededSlotPair(t, db)
}

func TestMigrateStateDB_ReopenPreservesVersionAndNodeMetaData(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	first := openMigrationTestDBAt(t, dbPath)
	if _, err := MigrateStateDB(first); err != nil {
		t.Fatalf("first MigrateStateDB() error = %v", err)
	}
	if _, err := first.Exec(`INSERT INTO node_meta (key, value) VALUES ('manual.key', 'kept')`); err != nil {
		t.Fatalf("insert manual node_meta row: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened := openMigrationTestDBAt(t, dbPath)
	report, err := MigrateStateDB(reopened)
	if err != nil {
		t.Fatalf("reopened MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("reopened report = %#v, want no-op/current %d", report, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}

	var value string
	if err := reopened.QueryRow(`SELECT value FROM node_meta WHERE key = 'manual.key'`).Scan(&value); err != nil {
		t.Fatalf("read manual node_meta row: %v", err)
	}
	if value != "kept" {
		t.Fatalf("manual node_meta value = %q, want kept", value)
	}
	if got := migrationTableNames(t, reopened); len(got) != 5 || got[0] != "core_slots" || got[1] != "current_traffic_policy" || got[2] != "node_meta" || got[3] != "schema_migrations" || got[4] != "traffic_counters" {
		t.Fatalf("reopened user tables = %#v, want [core_slots current_traffic_policy node_meta schema_migrations traffic_counters]", got)
	}
	assertSeededSlotPair(t, reopened)
}

func TestMigrateStateDB_UpgradesHistoricalV1AndV4DatabaseAndReplaysNoOp(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db := openMigrationTestDBAt(t, dbPath)
	if _, err := db.Exec(nodemigrations.CreateSchemaMigrationsSQL); err != nil {
		t.Fatalf("create legacy migration metadata: %v", err)
	}
	if _, err := db.Exec(nodemigrations.CreateNodeMetaSQL); err != nil {
		t.Fatalf("create legacy node metadata: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, 1, nodemigrations.CreateNodeMetaMigrationName); err != nil {
		t.Fatalf("record legacy core migration: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO node_meta (key, value) VALUES ('legacy.key', 'kept')`); err != nil {
		t.Fatalf("seed legacy node metadata: %v", err)
	}
	seedRecordedMigration(t, db, slotmigrations.Definitions()[0])
	if _, err := db.Exec(`
		UPDATE core_slots
		SET version = 'legacy-v4', binary_path = '/var/lib/xui/xray',
			config_path = '/etc/xui/xray.json', revision_id = 'legacy-revision',
			state = 'active'
		WHERE slot = 'A'
	`); err != nil {
		t.Fatalf("seed historical slot state: %v", err)
	}

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("legacy upgrade MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 3 || report.Applied[0].Version != trafficmigrations.TrafficCountersMigrationVersion || report.Applied[0].Name != trafficmigrations.TrafficCountersMigrationName || report.Applied[1].Version != trafficmigrations.CurrentTrafficPolicyMigrationVersion || report.Applied[1].Name != trafficmigrations.CurrentTrafficPolicyMigrationName || report.Applied[2].Version != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion || report.Applied[2].Name != trafficmigrations.CurrentTrafficPolicyCollectionMigrationName {
		t.Fatalf("historical upgrade report = %#v, want only v2/%s, v3/%s, and v5/%s", report, trafficmigrations.TrafficCountersMigrationName, trafficmigrations.CurrentTrafficPolicyMigrationName, trafficmigrations.CurrentTrafficPolicyCollectionMigrationName)
	}
	if report.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("historical upgrade CurrentVersion = %d, want %d", report.CurrentVersion, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}
	wantMetadata := []AppliedMigration{
		{Version: 1, Name: nodemigrations.CreateNodeMetaMigrationName},
		{Version: trafficmigrations.TrafficCountersMigrationVersion, Name: trafficmigrations.TrafficCountersMigrationName},
		{Version: trafficmigrations.CurrentTrafficPolicyMigrationVersion, Name: trafficmigrations.CurrentTrafficPolicyMigrationName},
		{Version: slotmigrations.CoreSlotsMigrationVersion, Name: slotmigrations.CoreSlotsMigrationName},
		{Version: trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion, Name: trafficmigrations.CurrentTrafficPolicyCollectionMigrationName},
	}
	gotMetadata := migrationRecords(t, db)
	if len(gotMetadata) != len(wantMetadata) {
		t.Fatalf("legacy upgrade migration metadata = %#v, want %#v", gotMetadata, wantMetadata)
	}
	for i, got := range gotMetadata {
		if got != wantMetadata[i] {
			t.Fatalf("legacy upgrade migration metadata[%d] = %#v, want %#v", i, got, wantMetadata[i])
		}
	}
	var value string
	if err := db.QueryRow(`SELECT value FROM node_meta WHERE key = 'legacy.key'`).Scan(&value); err != nil {
		t.Fatalf("read legacy node metadata after upgrade: %v", err)
	}
	if value != "kept" {
		t.Fatalf("historical node metadata after upgrade = %q, want kept", value)
	}
	assertHistoricalSlotPair(t, db)

	replay, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("historical replay MigrateStateDB() error = %v", err)
	}
	if len(replay.Applied) != 0 || replay.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("historical replay report = %#v, want no-op/current %d", replay, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}
	gotMetadata = migrationRecords(t, db)
	if len(gotMetadata) != len(wantMetadata) {
		t.Fatalf("historical replay migration metadata = %#v, want %#v", gotMetadata, wantMetadata)
	}
	for i, got := range gotMetadata {
		if got != wantMetadata[i] {
			t.Fatalf("historical replay migration metadata[%d] = %#v, want %#v", i, got, wantMetadata[i])
		}
	}
	if err := db.QueryRow(`SELECT value FROM node_meta WHERE key = 'legacy.key'`).Scan(&value); err != nil {
		t.Fatalf("read historical node metadata after replay: %v", err)
	}
	if value != "kept" {
		t.Fatalf("historical node metadata after replay = %q, want kept", value)
	}
	assertHistoricalSlotPair(t, db)

	if err := db.Close(); err != nil {
		t.Fatalf("close historical database: %v", err)
	}
	reopened := openMigrationTestDBAt(t, dbPath)
	reopenReport, err := MigrateStateDB(reopened)
	if err != nil {
		t.Fatalf("historical reopen MigrateStateDB() error = %v", err)
	}
	if len(reopenReport.Applied) != 0 || reopenReport.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("historical reopen report = %#v, want no-op/current %d", reopenReport, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}
	assertHistoricalSlotPair(t, reopened)
	if err := reopened.QueryRow(`SELECT value FROM node_meta WHERE key = 'legacy.key'`).Scan(&value); err != nil {
		t.Fatalf("read historical node metadata after reopen: %v", err)
	}
	if value != "kept" {
		t.Fatalf("historical node metadata after reopen = %q, want kept", value)
	}
}

func TestMigrateStateDB_RejectsRecordedVersionWithDifferentName(t *testing.T) {
	db := openMigrationTestDB(t)
	if _, err := db.Exec(`
		CREATE TABLE schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO schema_migrations (version, name) VALUES (1, 'different_name');
	`); err != nil {
		t.Fatalf("seed conflicting migration metadata: %v", err)
	}

	_, err := MigrateStateDB(db)
	if err == nil {
		t.Fatal("MigrateStateDB() error = nil, want version/name conflict")
	}
	assertNodeMigrationCode(t, err, CodeMigrationConflict)
	if tableExists(t, db, "node_meta") {
		t.Fatal("node_meta exists after version/name conflict")
	}
}

func TestMigrateStateDB_RollsBackSchemaAndMetadataOnFailureAndCanRetry(t *testing.T) {
	db := openMigrationTestDB(t)
	if _, err := db.Exec(`
		CREATE TABLE schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TRIGGER reject_node_migration_record
		BEFORE INSERT ON schema_migrations
		BEGIN
			SELECT RAISE(ABORT, 'forced migration metadata failure');
		END;
	`); err != nil {
		t.Fatalf("seed failing migration metadata: %v", err)
	}

	report, err := MigrateStateDB(db)
	if err == nil {
		t.Fatal("MigrateStateDB() error = nil, want migration failure")
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 0 {
		t.Fatalf("failed report = %#v, want no applied/current 0", report)
	}
	var migrationErr *MigrationError
	if !errors.As(err, &migrationErr) {
		t.Fatalf("error type = %T, want *MigrationError", err)
	}
	if migrationErr.Version != 1 || migrationErr.Name != nodemigrations.CreateNodeMetaMigrationName {
		t.Fatalf("MigrationError = %+v, want version 1/%s", migrationErr, nodemigrations.CreateNodeMetaMigrationName)
	}
	if !strings.Contains(err.Error(), "forced migration metadata failure") {
		t.Fatalf("error = %q, want trigger cause", err)
	}
	assertNodeMigrationCause(t, err)
	if tableExists(t, db, "node_meta") {
		t.Fatal("node_meta exists after failed migration rollback")
	}
	if got := countAppliedMigration(t, db, 1); got != 0 {
		t.Fatalf("version 1 metadata rows after rollback = %d, want 0", got)
	}

	if _, err := db.Exec(`DROP TRIGGER reject_node_migration_record`); err != nil {
		t.Fatalf("remove failing migration trigger: %v", err)
	}
	retry, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("retry MigrateStateDB() error = %v", err)
	}
	if len(retry.Applied) != 5 || retry.Applied[0].Version != 1 || retry.Applied[0].Name != nodemigrations.CreateNodeMetaMigrationName || retry.Applied[1].Version != trafficmigrations.TrafficCountersMigrationVersion || retry.Applied[1].Name != trafficmigrations.TrafficCountersMigrationName || retry.Applied[2].Version != trafficmigrations.CurrentTrafficPolicyMigrationVersion || retry.Applied[2].Name != trafficmigrations.CurrentTrafficPolicyMigrationName || retry.Applied[3].Version != slotmigrations.CoreSlotsMigrationVersion || retry.Applied[3].Name != slotmigrations.CoreSlotsMigrationName || retry.Applied[4].Version != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion || retry.Applied[4].Name != trafficmigrations.CurrentTrafficPolicyCollectionMigrationName || retry.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("retry report = %#v, want v1/v2/v3/v4/v5/current %d", retry, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}
	assertSeededSlotPair(t, db)
}

func TestMigrateStateDB_RejectsNilAndClosedDatabaseWithNodeCause(t *testing.T) {
	_, err := MigrateStateDB(nil)
	if err == nil {
		t.Fatal("MigrateStateDB(nil) error = nil")
	}
	assertNodeMigrationCause(t, err)

	db := openMigrationTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
	_, err = MigrateStateDB(db)
	if err == nil {
		t.Fatal("MigrateStateDB(closed) error = nil")
	}
	assertNodeMigrationCause(t, err)
}

func openMigrationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	return openMigrationTestDBAt(t, filepath.Join(t.TempDir(), "state.db"))
}

func openMigrationTestDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func migrationTableNames(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`
		SELECT name
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
		ORDER BY name
	`)
	if err != nil {
		t.Fatalf("list migration tables: %v", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan migration table: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read migration tables: %v", err)
	}
	return names
}

func migrationRecords(t *testing.T, db *sql.DB) []AppliedMigration {
	t.Helper()
	rows, err := db.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("read migration metadata: %v", err)
	}
	defer rows.Close()

	var records []AppliedMigration
	for rows.Next() {
		var record AppliedMigration
		if err := rows.Scan(&record.Version, &record.Name); err != nil {
			t.Fatalf("scan migration metadata: %v", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read migration metadata rows: %v", err)
	}
	return records
}

func assertSeededSlotPair(t *testing.T, db *sql.DB) {
	t.Helper()
	pair, err := stateslots.NewSlotRepo(db).GetPair()
	if err != nil {
		t.Fatalf("SlotRepo.GetPair() error = %v", err)
	}
	wantA := stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty}
	wantB := stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty}
	if pair.A != wantA || pair.B != wantB {
		t.Fatalf("SlotRepo.GetPair() = %#v, want empty A/B seed", pair)
	}
	if pair.Active != nil {
		t.Fatalf("SlotRepo.GetPair().Active = %#v, want nil for empty seed", pair.Active)
	}
}

func seedRecordedMigration(t *testing.T, db *sql.DB, migration nodemigrations.Migration) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin historical migration transaction: %v", err)
	}
	if err := migration.Up(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("apply historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
	if _, err := tx.Exec(
		"INSERT INTO "+nodemigrations.SchemaMigrationsTable+" (version, name) VALUES (?, ?)",
		migration.Version,
		migration.Name,
	); err != nil {
		_ = tx.Rollback()
		t.Fatalf("record historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
}

func assertHistoricalSlotPair(t *testing.T, db *sql.DB) {
	t.Helper()
	pair, err := stateslots.NewSlotRepo(db).GetPair()
	if err != nil {
		t.Fatalf("SlotRepo.GetPair() error = %v", err)
	}
	wantA := stateslots.CoreSlot{
		Slot:       stateslots.SlotA,
		Core:       stateslots.CoreXray,
		Version:    "legacy-v4",
		BinaryPath: "/var/lib/xui/xray",
		ConfigPath: "/etc/xui/xray.json",
		RevisionID: "legacy-revision",
		State:      stateslots.SlotStateActive,
	}
	wantB := stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty}
	if pair.A != wantA || pair.B != wantB {
		t.Fatalf("historical SlotRepo.GetPair() = %#v, want preserved A/B state", pair)
	}
	if pair.Active == nil || *pair.Active != wantA {
		t.Fatalf("historical SlotRepo.GetPair().Active = %#v, want preserved active A", pair.Active)
	}
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&count); err != nil {
		t.Fatalf("check table %q: %v", name, err)
	}
	return count == 1
}

func countAppliedMigration(t *testing.T, db *sql.DB, version int) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&count); err != nil {
		t.Fatalf("count migration version %d: %v", version, err)
	}
	return count
}

func assertNodeMigrationCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != want {
		t.Fatalf("error code = %q, want %q", domainErr.Code, want)
	}
}

func assertNodeMigrationCause(t *testing.T, err error) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if !strings.HasPrefix(string(domainErr.Code), "node.") {
		t.Fatalf("error code = %q, want Node namespace", domainErr.Code)
	}
	if domainErr.Err == nil {
		t.Fatalf("error did not retain cause: %v", err)
	}
	if strings.TrimSpace(fmt.Sprint(domainErr.Err)) == "" {
		t.Fatalf("retained cause is empty: %v", err)
	}
}
