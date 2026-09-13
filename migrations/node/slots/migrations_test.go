package slots_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateCoreSlotsMigration(t *testing.T) {
	definitions := slotmigrations.Definitions()
	if len(definitions) != 2 {
		t.Fatalf("Definitions() length = %d, want v4 and v6", len(definitions))
	}
	if definitions[0].Version != slotmigrations.CoreSlotsMigrationVersion || definitions[0].Name != slotmigrations.CoreSlotsMigrationName || definitions[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 4/create_core_slots/up", definitions[0])
	}

	definitions[0].Version = 99
	fresh := slotmigrations.Definitions()
	if fresh[0].Version != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("Definitions() returned mutable shared state: version = %d, want %d", fresh[0].Version, slotmigrations.CoreSlotsMigrationVersion)
	}

	db := openSlotsMigrationDB(t)
	applyDefinition(t, db, fresh[0])

	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, slotmigrations.CoreSlotsTable).Scan(&tableCount); err != nil {
		t.Fatalf("inspect core_slots table: %v", err)
	}
	if tableCount != 1 {
		t.Fatalf("core_slots table count = %d, want 1", tableCount)
	}

	rows, err := db.Query(`PRAGMA table_info(core_slots)`)
	if err != nil {
		t.Fatalf("inspect core_slots columns: %v", err)
	}
	defer rows.Close()
	wantColumns := []struct {
		name    string
		typ     string
		notNull int
		pk      int
	}{
		{name: "slot", typ: "TEXT", notNull: 1, pk: 1},
		{name: "core", typ: "TEXT", notNull: 1},
		{name: "version", typ: "TEXT", notNull: 1},
		{name: "binary_path", typ: "TEXT", notNull: 1},
		{name: "config_path", typ: "TEXT", notNull: 1},
		{name: "revision_id", typ: "TEXT", notNull: 1},
		{name: "state", typ: "TEXT", notNull: 1},
	}
	for i, want := range wantColumns {
		if !rows.Next() {
			t.Fatalf("core_slots columns ended at %d, want %d columns", i, len(wantColumns))
		}
		var cid, notNull, pk int
		var name, typ, defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			t.Fatalf("scan core_slots column %d: %v", i, err)
		}
		if name.String != want.name || typ.String != want.typ || notNull != want.notNull || pk != want.pk {
			t.Fatalf("core_slots column %d = (%q, %q, %d, %d), want (%q, %q, %d, %d)", i, name.String, typ.String, notNull, pk, want.name, want.typ, want.notNull, want.pk)
		}
	}
	if rows.Next() {
		t.Fatal("core_slots has more columns than the seven frozen product fields")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read core_slots columns: %v", err)
	}

	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = ?`, slotmigrations.CoreSlotsTable).Scan(&tableSQL); err != nil {
		t.Fatalf("read core_slots SQL: %v", err)
	}
	for _, fragment := range []string{
		"CHECK (slot IN ('A', 'B'))",
		"CHECK (core = 'xray')",
		"CHECK (state IN ('empty', 'staged', 'active', 'standby', 'failed'))",
		"PRIMARY KEY (slot)",
	} {
		if !strings.Contains(tableSQL, fragment) {
			t.Fatalf("core_slots SQL = %q, missing %q", tableSQL, fragment)
		}
	}
	if strings.Contains(strings.ToLower(tableSQL), "updated_at") || strings.Contains(strings.ToLower(tableSQL), "created_at") {
		t.Fatalf("core_slots SQL unexpectedly contains a time column: %q", tableSQL)
	}

	var indexSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?`, slotmigrations.CoreSlotsActiveIndexName).Scan(&indexSQL); err != nil {
		t.Fatalf("read active index SQL: %v", err)
	}
	indexSQL = strings.ToLower(indexSQL)
	for _, fragment := range []string{"create unique index", "on core_slots", "where state = 'active'"} {
		if !strings.Contains(indexSQL, fragment) {
			t.Fatalf("active index SQL = %q, missing %q", indexSQL, fragment)
		}
	}

	var seedCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM core_slots`).Scan(&seedCount); err != nil {
		t.Fatalf("count seeded slots: %v", err)
	}
	if seedCount != 2 {
		t.Fatalf("seeded core_slots count = %d, want 2", seedCount)
	}
	rows, err = db.Query(`SELECT slot, core, version, binary_path, config_path, revision_id, state FROM core_slots ORDER BY slot`)
	if err != nil {
		t.Fatalf("read seeded slots: %v", err)
	}
	defer rows.Close()
	for _, wantSlot := range []string{"A", "B"} {
		if !rows.Next() {
			t.Fatalf("seed rows ended before slot %s", wantSlot)
		}
		var slot, core, version, binaryPath, configPath, revisionID, state string
		if err := rows.Scan(&slot, &core, &version, &binaryPath, &configPath, &revisionID, &state); err != nil {
			t.Fatalf("scan seed row %s: %v", wantSlot, err)
		}
		if slot != wantSlot || core != "xray" || version != "" || binaryPath != "" || configPath != "" || revisionID != "" || state != "empty" {
			t.Fatalf("seed row = (%q, %q, %q, %q, %q, %q, %q), want slot %s/xray/empty text fields", slot, core, version, binaryPath, configPath, revisionID, state, wantSlot)
		}
	}
	if rows.Next() {
		t.Fatal("core_slots has more than the two seeded rows")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read seeded slot rows: %v", err)
	}
}

func TestCreateCoreSlotsMigrationRollsBackAsOneTransaction(t *testing.T) {
	db := openSlotsMigrationDB(t)
	if _, err := db.Exec(`CREATE TABLE index_name_conflict (id INTEGER)`); err != nil {
		t.Fatalf("create conflict table: %v", err)
	}
	if _, err := db.Exec(`CREATE INDEX ` + slotmigrations.CoreSlotsActiveIndexName + ` ON index_name_conflict (id)`); err != nil {
		t.Fatalf("create conflict index: %v", err)
	}

	definition := slotmigrations.Definitions()[0]
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin migration transaction: %v", err)
	}
	if err := definition.Up(tx); err == nil {
		t.Fatal("definition.Up() error = nil with conflicting index name")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback failed migration transaction: %v", err)
	}

	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, slotmigrations.CoreSlotsTable).Scan(&tableCount); err != nil {
		t.Fatalf("inspect rolled-back core_slots table: %v", err)
	}
	if tableCount != 0 {
		t.Fatalf("rolled-back core_slots table count = %d, want 0", tableCount)
	}

	if _, err := db.Exec(`DROP TABLE index_name_conflict`); err != nil {
		t.Fatalf("drop conflict table: %v", err)
	}
	applyDefinition(t, db, definition)
}

func TestCreateCoreSlotsMigrationRerunIsIdempotentWhenRecorded(t *testing.T) {
	db := openSlotsMigrationDB(t)
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, name TEXT NOT NULL)`); err != nil {
		t.Fatalf("create migration metadata: %v", err)
	}
	definition := slotmigrations.Definitions()[0]

	if !applyRecordedDefinition(t, db, definition) {
		t.Fatal("first migration application was skipped")
	}
	if applyRecordedDefinition(t, db, definition) {
		t.Fatal("second migration application ran again")
	}

	var records int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ? AND name = ?`, definition.Version, definition.Name).Scan(&records); err != nil {
		t.Fatalf("count migration record: %v", err)
	}
	if records != 1 {
		t.Fatalf("migration record count = %d, want 1", records)
	}
}

func TestCreateCoreSlotsMigrationEnforcesSlotCoreStateAndActiveInvariants(t *testing.T) {
	db := openSlotsMigrationDB(t)
	applyDefinition(t, db, slotmigrations.Definitions()[0])

	for _, test := range []struct {
		name string
		sql  string
	}{
		{
			name: "invalid slot",
			sql:  `UPDATE core_slots SET slot = 'C' WHERE slot = 'A'`,
		},
		{
			name: "invalid core",
			sql:  `UPDATE core_slots SET core = 'sing-box' WHERE slot = 'A'`,
		},
		{
			name: "invalid state",
			sql:  `UPDATE core_slots SET state = 'corrupt' WHERE slot = 'A'`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := db.Exec(test.sql); err == nil {
				t.Fatal("invalid schema operation succeeded")
			}
		})
	}

	if _, err := db.Exec(`UPDATE core_slots SET state = 'active' WHERE slot = 'A'`); err != nil {
		t.Fatalf("activate A: %v", err)
	}
	if _, err := db.Exec(`UPDATE core_slots SET state = 'active' WHERE slot = 'B'`); err == nil {
		t.Fatal("second active slot update succeeded")
	}
	var activeCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM core_slots WHERE state = 'active'`).Scan(&activeCount); err != nil {
		t.Fatalf("count active slots: %v", err)
	}
	if activeCount != 1 {
		t.Fatalf("active slot count = %d, want 1 after rejected second activation", activeCount)
	}
}

func TestRunningConfigMigrationMovesOnlyActiveMetadataAndDropsOldTable(t *testing.T) {
	db := openSlotsMigrationDB(t)
	definitions := slotmigrations.Definitions()
	applyDefinition(t, db, definitions[0])
	if _, err := db.Exec(`UPDATE core_slots SET version = ?, binary_path = ?, config_path = ?, revision_id = ?, state = 'active' WHERE slot = 'A'`, "1.8.0", "/usr/bin/xray", "/etc/xui/config.json", "revision-source"); err != nil {
		t.Fatalf("seed active slot: %v", err)
	}
	if _, err := db.Exec(`UPDATE core_slots SET version = 'unused', revision_id = 'revision-standby', state = 'standby' WHERE slot = 'B'`); err != nil {
		t.Fatalf("seed standby slot: %v", err)
	}

	applyDefinition(t, db, definitions[1])
	var got struct {
		sourceRevisionID, requestedRevisionID, runningRevisionID string
		coreType, coreVersion, binaryPath, configPath            string
		runtimeState, status                                     string
	}
	if err := db.QueryRow(`SELECT source_revision_id, requested_revision_id, running_revision_id, core_type, core_version, binary_path, config_path, runtime_state, status FROM running_config WHERE singleton_id = 1`).Scan(
		&got.sourceRevisionID,
		&got.requestedRevisionID,
		&got.runningRevisionID,
		&got.coreType,
		&got.coreVersion,
		&got.binaryPath,
		&got.configPath,
		&got.runtimeState,
		&got.status,
	); err != nil {
		t.Fatalf("read migrated running config: %v", err)
	}
	if got.sourceRevisionID != "revision-source" || got.requestedRevisionID != "" || got.runningRevisionID != "" || got.coreType != "xray" || got.coreVersion != "1.8.0" || got.binaryPath != "/usr/bin/xray" || got.configPath != "/etc/xui/config.json" || got.runtimeState != "unknown" || got.status != "" {
		t.Fatalf("migrated running config = %#v, want active metadata as unknown source", got)
	}
	if tableExists(t, db, slotmigrations.CoreSlotsTable) || indexExists(t, db, slotmigrations.CoreSlotsActiveIndexName) {
		t.Fatal("v6 migration retained core_slots table or active index")
	}
}

func TestRunningConfigMigrationWithNoActiveSlotLeavesSingletonEmpty(t *testing.T) {
	db := openSlotsMigrationDB(t)
	definitions := slotmigrations.Definitions()
	applyDefinition(t, db, definitions[0])
	applyDefinition(t, db, definitions[1])

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM running_config`).Scan(&count); err != nil {
		t.Fatalf("count migrated running config rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("running_config rows = %d, want no singleton for no active slot", count)
	}
	if tableExists(t, db, slotmigrations.CoreSlotsTable) {
		t.Fatal("v6 migration retained core_slots table")
	}
}

func TestRunningConfigMigrationRollsBackOnMultipleActiveRows(t *testing.T) {
	db := openSlotsMigrationDB(t)
	definitions := slotmigrations.Definitions()
	applyDefinition(t, db, definitions[0])
	if _, err := db.Exec(`DROP INDEX ` + slotmigrations.CoreSlotsActiveIndexName); err != nil {
		t.Fatalf("drop active uniqueness index: %v", err)
	}
	if _, err := db.Exec(`UPDATE core_slots SET state = 'active'`); err != nil {
		t.Fatalf("seed multiple active slots: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin v6 migration: %v", err)
	}
	if err := definitions[1].Up(tx); err == nil {
		t.Fatal("v6 Up() error = nil, want singleton conflict")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback v6 migration: %v", err)
	}
	if !tableExists(t, db, slotmigrations.CoreSlotsTable) || tableExists(t, db, slotmigrations.RunningConfigTable) {
		t.Fatal("failed v6 migration did not preserve old table and remove new table")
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

func indexExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?`, name).Scan(&count); err != nil {
		t.Fatalf("check index %q: %v", name, err)
	}
	return count == 1
}

func openSlotsMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("db.Ping() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func applyDefinition(t *testing.T, db *sql.DB, definition nodemigrations.Migration) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin migration transaction: %v", err)
	}
	if err := definition.Up(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("definition.Up() error = %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit migration transaction: %v", err)
	}
}

func applyRecordedDefinition(t *testing.T, db *sql.DB, definition nodemigrations.Migration) bool {
	t.Helper()
	var recorded int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, definition.Version).Scan(&recorded); err != nil {
		t.Fatalf("read migration record: %v", err)
	}
	if recorded != 0 {
		return false
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin recorded migration transaction: %v", err)
	}
	if err := definition.Up(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("recorded definition.Up() error = %v", err)
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, definition.Version, definition.Name); err != nil {
		_ = tx.Rollback()
		t.Fatalf("record migration: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit recorded migration transaction: %v", err)
	}
	return true
}
