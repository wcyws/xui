package core

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	_ "modernc.org/sqlite"
)

func TestMigrateStateDB_FreshDatabaseAppliesCoreAndSlotDefinitions(t *testing.T) {
	db := openMigrationTestDB(t)

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 2 {
		t.Fatalf("Applied = %#v, want core and slot migrations", report.Applied)
	}
	if got := report.Applied[0]; got.Version != 1 || got.Name != "create_node_meta" {
		t.Fatalf("Applied[0] = %#v, want version 1/create_node_meta", got)
	}
	if got := report.Applied[1]; got.Version != slotmigrations.CoreSlotsMigrationVersion || got.Name != slotmigrations.CoreSlotsMigrationName {
		t.Fatalf("Applied[1] = %#v, want version %d/%s", got, slotmigrations.CoreSlotsMigrationVersion, slotmigrations.CoreSlotsMigrationName)
	}
	if report.CurrentVersion != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("CurrentVersion = %d, want %d", report.CurrentVersion, slotmigrations.CoreSlotsMigrationVersion)
	}
	if got := migrationRecords(t, db); len(got) != 2 || got[0] != report.Applied[0] || got[1] != report.Applied[1] {
		t.Fatalf("migration metadata = %#v, want report %#v", got, report.Applied)
	}
	if got := migrationTableNames(t, db); len(got) != 3 || got[0] != "core_slots" || got[1] != "node_meta" || got[2] != "schema_migrations" {
		t.Fatalf("fresh user tables = %#v, want [core_slots node_meta schema_migrations]", got)
	}
	assertSeededSlotPair(t, db)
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
	if report.CurrentVersion != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("second CurrentVersion = %d, want %d", report.CurrentVersion, slotmigrations.CoreSlotsMigrationVersion)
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
	if len(report.Applied) != 0 || report.CurrentVersion != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("reopened report = %#v, want no-op/current %d", report, slotmigrations.CoreSlotsMigrationVersion)
	}

	var value string
	if err := reopened.QueryRow(`SELECT value FROM node_meta WHERE key = 'manual.key'`).Scan(&value); err != nil {
		t.Fatalf("read manual node_meta row: %v", err)
	}
	if value != "kept" {
		t.Fatalf("manual node_meta value = %q, want kept", value)
	}
	if got := migrationTableNames(t, reopened); len(got) != 3 || got[0] != "core_slots" || got[1] != "node_meta" || got[2] != "schema_migrations" {
		t.Fatalf("reopened user tables = %#v, want [core_slots node_meta schema_migrations]", got)
	}
	assertSeededSlotPair(t, reopened)
}

func TestMigrateStateDB_UpgradesLegacyCoreOnlyDatabaseAndReplaysNoOp(t *testing.T) {
	db := openMigrationTestDB(t)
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
	if tableExists(t, db, slotmigrations.CoreSlotsTable) {
		t.Fatal("legacy database unexpectedly contains core_slots")
	}

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("legacy upgrade MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 1 || report.Applied[0].Version != slotmigrations.CoreSlotsMigrationVersion || report.Applied[0].Name != slotmigrations.CoreSlotsMigrationName {
		t.Fatalf("legacy upgrade report = %#v, want only v%d/%s", report, slotmigrations.CoreSlotsMigrationVersion, slotmigrations.CoreSlotsMigrationName)
	}
	if report.CurrentVersion != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("legacy upgrade CurrentVersion = %d, want %d", report.CurrentVersion, slotmigrations.CoreSlotsMigrationVersion)
	}
	wantMetadata := []AppliedMigration{
		{Version: 1, Name: nodemigrations.CreateNodeMetaMigrationName},
		{Version: slotmigrations.CoreSlotsMigrationVersion, Name: slotmigrations.CoreSlotsMigrationName},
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
		t.Fatalf("legacy node metadata after upgrade = %q, want kept", value)
	}
	assertSeededSlotPair(t, db)

	replay, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("legacy replay MigrateStateDB() error = %v", err)
	}
	if len(replay.Applied) != 0 || replay.CurrentVersion != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("legacy replay report = %#v, want no-op/current %d", replay, slotmigrations.CoreSlotsMigrationVersion)
	}
	gotMetadata = migrationRecords(t, db)
	if len(gotMetadata) != len(wantMetadata) {
		t.Fatalf("legacy replay migration metadata = %#v, want %#v", gotMetadata, wantMetadata)
	}
	for i, got := range gotMetadata {
		if got != wantMetadata[i] {
			t.Fatalf("legacy replay migration metadata[%d] = %#v, want %#v", i, got, wantMetadata[i])
		}
	}
	if err := db.QueryRow(`SELECT value FROM node_meta WHERE key = 'legacy.key'`).Scan(&value); err != nil {
		t.Fatalf("read legacy node metadata after replay: %v", err)
	}
	if value != "kept" {
		t.Fatalf("legacy node metadata after replay = %q, want kept", value)
	}
	assertSeededSlotPair(t, db)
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
	if migrationErr.Version != 1 || migrationErr.Name != "create_node_meta" {
		t.Fatalf("MigrationError = %+v, want version 1/create_node_meta", migrationErr)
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
	if len(retry.Applied) != 2 || retry.Applied[0].Version != 1 || retry.Applied[0].Name != "create_node_meta" || retry.Applied[1].Version != slotmigrations.CoreSlotsMigrationVersion || retry.Applied[1].Name != slotmigrations.CoreSlotsMigrationName || retry.CurrentVersion != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("retry report = %#v, want v1/create_node_meta + v%d/%s/current %d", retry, slotmigrations.CoreSlotsMigrationVersion, slotmigrations.CoreSlotsMigrationName, slotmigrations.CoreSlotsMigrationVersion)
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
