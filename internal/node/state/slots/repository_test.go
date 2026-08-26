package slots

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	"modernc.org/sqlite"
)

var pairSnapshotBarrierID uint64

func TestSlotRepoGetPairReturnsSeededABPairWithoutChangingState(t *testing.T) {
	db := openSlotDB(t)
	applySlotMigration(t, db)

	before := persistedSlots(t, db)
	got, err := NewSlotRepo(db).GetPair()
	if err != nil {
		t.Fatalf("GetPair() error = %v", err)
	}
	wantA := CoreSlot{Slot: SlotA, Core: CoreXray, State: SlotStateEmpty}
	wantB := CoreSlot{Slot: SlotB, Core: CoreXray, State: SlotStateEmpty}
	if got.A != wantA || got.B != wantB {
		t.Fatalf("GetPair() = %#v, want A/B empty Xray slots", got)
	}
	if got.Active != nil {
		t.Fatalf("GetPair().Active = %#v, want nil", got.Active)
	}
	if after := persistedSlots(t, db); !reflect.DeepEqual(after, before) {
		t.Fatalf("GetPair() changed persisted slots: before=%#v after=%#v", before, after)
	}
}

func TestSlotRepoGetPairReturnsTheOnlyActiveSlotByPointer(t *testing.T) {
	for _, test := range []struct {
		name       string
		activeSlot Slot
	}{
		{name: "no active", activeSlot: ""},
		{name: "A active", activeSlot: SlotA},
		{name: "B active", activeSlot: SlotB},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := openSlotDB(t)
			applySlotMigration(t, db)
			if test.activeSlot != "" {
				if _, err := db.Exec(`UPDATE core_slots SET state = ? WHERE slot = ?`, SlotStateActive, test.activeSlot); err != nil {
					t.Fatalf("set active slot %s: %v", test.activeSlot, err)
				}
			}

			got, err := NewSlotRepo(db).GetPair()
			if err != nil {
				t.Fatalf("GetPair() error = %v", err)
			}
			if test.activeSlot == "" {
				if got.Active != nil {
					t.Fatalf("GetPair().Active = %#v, want nil", got.Active)
				}
				return
			}
			if got.Active == nil {
				t.Fatalf("GetPair().Active = nil, want %s", test.activeSlot)
			}
			if got.Active.Slot != test.activeSlot || got.Active.State != SlotStateActive {
				t.Fatalf("GetPair().Active = %#v, want active %s", got.Active, test.activeSlot)
			}
			if test.activeSlot == SlotA && *got.Active != got.A {
				t.Fatal("GetPair().Active value does not match returned A row")
			}
			if test.activeSlot == SlotB && *got.Active != got.B {
				t.Fatal("GetPair().Active value does not match returned B row")
			}
		})
	}
}

func TestSlotRepoGetPairReturnsOneConsistentSnapshotDuringSlotTransition(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	barrierName := fmt.Sprintf("n03_f06_pair_snapshot_barrier_%d", atomic.AddUint64(&pairSnapshotBarrierID, 1))
	var barrierOnce sync.Once
	if err := sqlite.RegisterScalarFunction(barrierName, 1, func(_ *sqlite.FunctionContext, _ []driver.Value) (driver.Value, error) {
		first := false
		barrierOnce.Do(func() {
			first = true
			close(entered)
		})
		if first {
			<-release
		}
		return int64(1), nil
	}); err != nil {
		t.Fatalf("register snapshot barrier: %v", err)
	}
	var releaseOnce sync.Once
	allowRead := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(allowRead)

	dbPath := filepath.Join(t.TempDir(), "state.db")
	reader := openSlotDBAt(t, dbPath)
	if _, err := reader.Exec(`PRAGMA journal_mode = WAL`); err != nil {
		t.Fatalf("enable WAL: %v", err)
	}
	if _, err := reader.Exec(`CREATE TABLE slot_rows (slot TEXT, core TEXT, version TEXT, binary_path TEXT, config_path TEXT, revision_id TEXT, state TEXT)`); err != nil {
		t.Fatalf("create slot rows: %v", err)
	}
	insertSlotRow := func(slot string, state SlotState) {
		t.Helper()
		if _, err := reader.Exec(`INSERT INTO slot_rows (slot, core, version, binary_path, config_path, revision_id, state) VALUES (?, ?, '', '', '', '', ?)`, slot, CoreXray, state); err != nil {
			t.Fatalf("insert slot %s: %v", slot, err)
		}
	}
	insertSlotRow(string(SlotA), SlotStateActive)
	insertSlotRow(string(SlotB), SlotStateStandby)
	if _, err := reader.Exec(fmt.Sprintf(`CREATE VIEW core_slots AS
		SELECT slot, core, version, binary_path, config_path, revision_id, state
		FROM slot_rows
		WHERE %s(slot) = 1`, barrierName)); err != nil {
		t.Fatalf("create snapshot view: %v", err)
	}

	writer := openSlotDBAt(t, dbPath)
	writer.SetMaxOpenConns(1)
	result := make(chan struct {
		pair SlotPair
		err  error
	}, 1)
	go func() {
		pair, err := NewSlotRepo(reader).GetPair()
		result <- struct {
			pair SlotPair
			err  error
		}{pair: pair, err: err}
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("GetPair() did not reach the SQLite read barrier")
	}

	if _, err := writer.Exec(`UPDATE slot_rows SET state = CASE slot WHEN 'A' THEN 'standby' WHEN 'B' THEN 'active' END`); err != nil {
		t.Fatalf("commit concurrent slot transition: %v", err)
	}
	allowRead()

	select {
	case got := <-result:
		if got.err != nil {
			t.Fatalf("GetPair() error = %v", got.err)
		}
		if got.pair.A.State != SlotStateActive || got.pair.B.State != SlotStateStandby || got.pair.Active == nil || *got.pair.Active != got.pair.A {
			t.Fatalf("GetPair() mixed slot snapshots: %#v", got.pair)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("GetPair() did not finish after releasing the SQLite read barrier")
	}
}

func TestSlotRepoGetPairMissingRowsReturnsNotFoundWithMissingContextAndSQLCause(t *testing.T) {
	for _, test := range []struct {
		name    string
		delete  string
		missing string
	}{
		{name: "missing A", delete: `DELETE FROM core_slots WHERE slot = 'A'`, missing: "A"},
		{name: "missing B", delete: `DELETE FROM core_slots WHERE slot = 'B'`, missing: "B"},
		{name: "missing both", delete: `DELETE FROM core_slots`, missing: "A,B"},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := openSlotDB(t)
			applySlotMigration(t, db)
			if _, err := db.Exec(test.delete); err != nil {
				t.Fatalf("delete rows: %v", err)
			}

			_, err := NewSlotRepo(db).GetPair()
			if err == nil {
				t.Fatal("GetPair() error = nil, want not-found")
			}
			if !errors.Is(err, derrors.ErrNotFound) {
				t.Fatalf("errors.Is(err, ErrNotFound) = false: %v", err)
			}
			if !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("errors.Is(err, sql.ErrNoRows) = false: %v", err)
			}
			de := assertSlotRepoError(t, err, derrors.CodeNotFound, "lookup", true)
			if got := slotRepoErrorContext(de, "missing"); got != test.missing {
				t.Fatalf("missing context = %q, want %q", got, test.missing)
			}
		})
	}
}

func TestSlotRepoGetPairUnmigratedDatabaseDoesNotCreateSchema(t *testing.T) {
	db := openSlotDB(t)
	if got := countSlotTables(t, db); got != 0 {
		t.Fatalf("fresh user table count = %d, want 0", got)
	}

	_, err := NewSlotRepo(db).GetPair()
	assertSlotRepoError(t, err, CodeSlotRepoPairFailed, "query", true)
	if got := countSlotTables(t, db); got != 0 {
		t.Fatalf("user table count after unmigrated GetPair = %d, want 0", got)
	}
}

func TestSlotRepoGetPairRejectsScanAndInvalidStoredValues(t *testing.T) {
	for _, test := range []struct {
		name      string
		prepare   func(*testing.T, *sql.DB)
		wantPhase string
	}{
		{
			name: "NULL version scan",
			prepare: func(t *testing.T, db *sql.DB) {
				createLooseSlotsTable(t, db)
				insertLooseSlot(t, db, "A", "xray", nil, "", "", "", "empty")
				insertLooseSlot(t, db, "B", "xray", "", "", "", "", "empty")
			},
			wantPhase: "scan",
		},
		{
			name: "invalid core",
			prepare: func(t *testing.T, db *sql.DB) {
				createLooseSlotsTable(t, db)
				insertLooseSlot(t, db, "A", "sing-box", "", "", "", "", "empty")
				insertLooseSlot(t, db, "B", "xray", "", "", "", "", "empty")
			},
			wantPhase: "stored_value",
		},
		{
			name: "invalid state",
			prepare: func(t *testing.T, db *sql.DB) {
				createLooseSlotsTable(t, db)
				insertLooseSlot(t, db, "A", "xray", "", "", "", "", "empty")
				insertLooseSlot(t, db, "B", "xray", "", "", "", "", "corrupt")
			},
			wantPhase: "stored_value",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := openSlotDB(t)
			test.prepare(t, db)

			_, err := NewSlotRepo(db).GetPair()
			assertSlotRepoError(t, err, CodeSlotRepoPairFailed, test.wantPhase, true)
		})
	}
}

func TestSlotRepoGetPairRejectsMultipleActiveRowsAsConflict(t *testing.T) {
	db := openSlotDB(t)
	createLooseSlotsTable(t, db)
	insertLooseSlot(t, db, "A", "xray", "", "", "", "", "active")
	insertLooseSlot(t, db, "B", "xray", "", "", "", "", "active")

	_, err := NewSlotRepo(db).GetPair()
	if err == nil {
		t.Fatal("GetPair() error = nil, want active invariant conflict")
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("errors.Is(err, ErrConflict) = false: %v", err)
	}
	de := assertSlotRepoError(t, err, derrors.CodeConflict, "invariant", true)
	if !strings.Contains(de.Err.Error(), "active") {
		t.Fatalf("conflict cause = %q, want active-row detail", de.Err)
	}
}

func TestSlotRepoGetPairNilReceiverNilDatabaseAndClosedDatabaseHaveStableFailures(t *testing.T) {
	tests := []struct {
		name      string
		call      func() (SlotPair, error)
		wantPhase string
		wantCause bool
	}{
		{
			name: "nil receiver",
			call: func() (SlotPair, error) {
				var repo *SlotRepo
				return repo.GetPair()
			},
			wantPhase: "dependencies",
			wantCause: true,
		},
		{
			name: "nil database",
			call: func() (SlotPair, error) {
				return NewSlotRepo(nil).GetPair()
			},
			wantPhase: "dependencies",
			wantCause: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.call()
			if got != (SlotPair{}) {
				t.Fatalf("GetPair() result = %#v, want zero result", got)
			}
			assertSlotRepoError(t, err, CodeSlotRepoPairFailed, test.wantPhase, test.wantCause)
		})
	}

	db := openSlotDB(t)
	applySlotMigration(t, db)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
	got, err := NewSlotRepo(db).GetPair()
	if got != (SlotPair{}) {
		t.Fatalf("closed GetPair() result = %#v, want zero result", got)
	}
	assertSlotRepoError(t, err, CodeSlotRepoPairFailed, "query", true)
}

func TestSlotRepoGetPairPersistsAcrossReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	first := openSlotDBAt(t, dbPath)
	applySlotMigration(t, first)
	if _, err := first.Exec(`UPDATE core_slots SET version = ?, binary_path = ?, config_path = ?, revision_id = ?, state = ? WHERE slot = ?`, "25.8.3", "/usr/bin/xray", "/etc/xui/slot-b/config.json", "revision-7", SlotStateActive, SlotB); err != nil {
		t.Fatalf("persist B slot: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened := openSlotDBAt(t, dbPath)
	got, err := NewSlotRepo(reopened).GetPair()
	if err != nil {
		t.Fatalf("reopened GetPair() error = %v", err)
	}
	wantB := CoreSlot{
		Slot:       SlotB,
		Core:       CoreXray,
		Version:    "25.8.3",
		BinaryPath: "/usr/bin/xray",
		ConfigPath: "/etc/xui/slot-b/config.json",
		RevisionID: "revision-7",
		State:      SlotStateActive,
	}
	if got.B != wantB || got.Active == nil || *got.Active != got.B {
		t.Fatalf("reopened GetPair() = %#v, want persisted active B row", got)
	}
}

func TestSlotRepoGetPairPublicSeamForwardsExactPairAndError(t *testing.T) {
	wantPair := SlotPair{
		A: CoreSlot{Slot: SlotA, Core: CoreXray, State: SlotStateEmpty},
		B: CoreSlot{Slot: SlotB, Core: CoreXray, State: SlotStateStaged},
	}
	gotPair, err := forwardSlotPair(staticPairReader{pair: wantPair})
	if err != nil {
		t.Fatalf("forwardSlotPair() error = %v", err)
	}
	if !reflect.DeepEqual(gotPair, wantPair) {
		t.Fatalf("forwarded pair = %#v, want %#v", gotPair, wantPair)
	}

	wantErr := errors.New("pair reader failed")
	gotPair, err = forwardSlotPair(staticPairReader{err: wantErr})
	if gotPair != (SlotPair{}) {
		t.Fatalf("forwarded error pair = %#v, want zero pair", gotPair)
	}
	if err != wantErr {
		t.Fatalf("forwarded error identity = %v, want exact %v", err, wantErr)
	}
}

type slotPairReader interface {
	GetPair() (SlotPair, error)
}

type staticPairReader struct {
	pair SlotPair
	err  error
}

func (r staticPairReader) GetPair() (SlotPair, error) {
	return r.pair, r.err
}

func forwardSlotPair(reader slotPairReader) (SlotPair, error) {
	return reader.GetPair()
}

func openSlotDB(t *testing.T) *sql.DB {
	t.Helper()
	return openSlotDBAt(t, filepath.Join(t.TempDir(), "state.db"))
}

func openSlotDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", path, err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("db.Ping(%q) error = %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func applySlotMigration(t *testing.T, db *sql.DB) {
	t.Helper()
	definitions := slotmigrations.Definitions()
	if len(definitions) != 1 || definitions[0].Version != slotmigrations.CoreSlotsMigrationVersion {
		t.Fatalf("slot migration definitions = %#v, want one version 4 definition", definitions)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin slot migration: %v", err)
	}
	if err := definitions[0].Up(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("apply slot migration: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit slot migration: %v", err)
	}
}

func persistedSlots(t *testing.T, db *sql.DB) []CoreSlot {
	t.Helper()
	rows, err := db.Query(`SELECT slot, core, version, binary_path, config_path, revision_id, state FROM core_slots ORDER BY slot`)
	if err != nil {
		t.Fatalf("read persisted slots: %v", err)
	}
	defer rows.Close()
	var slots []CoreSlot
	for rows.Next() {
		var row CoreSlot
		if err := rows.Scan(&row.Slot, &row.Core, &row.Version, &row.BinaryPath, &row.ConfigPath, &row.RevisionID, &row.State); err != nil {
			t.Fatalf("scan persisted slot: %v", err)
		}
		slots = append(slots, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read persisted slot rows: %v", err)
	}
	return slots
}

func countSlotTables(t *testing.T, db *sql.DB) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, slotmigrations.CoreSlotsTable).Scan(&count); err != nil {
		t.Fatalf("count slot tables: %v", err)
	}
	return count
}

func createLooseSlotsTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE core_slots (slot TEXT, core TEXT, version TEXT, binary_path TEXT, config_path TEXT, revision_id TEXT, state TEXT)`); err != nil {
		t.Fatalf("create loose core_slots table: %v", err)
	}
}

func insertLooseSlot(t *testing.T, db *sql.DB, slot, core string, version, binaryPath, configPath, revisionID, state any) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO core_slots (slot, core, version, binary_path, config_path, revision_id, state) VALUES (?, ?, ?, ?, ?, ?, ?)`, slot, core, version, binaryPath, configPath, revisionID, state); err != nil {
		t.Fatalf("insert loose slot %q: %v", slot, err)
	}
}

func assertSlotRepoError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, wantCause bool) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if de.Code != wantCode {
		t.Fatalf("error code = %q, want %q: %v", de.Code, wantCode, err)
	}
	if de.Op != slotRepoPairOperation {
		t.Fatalf("error op = %q, want %q", de.Op, slotRepoPairOperation)
	}
	if got := slotRepoErrorContext(de, "event"); got != EventSlotRepoPair {
		t.Fatalf("error event = %q, want %q", got, EventSlotRepoPair)
	}
	if got := slotRepoErrorContext(de, "phase"); got != wantPhase {
		t.Fatalf("error phase = %q, want %q", got, wantPhase)
	}
	if wantCause && de.Err == nil {
		t.Fatalf("error cause = nil, want reachable cause")
	}
	if !wantCause && de.Err != nil {
		t.Fatalf("error cause = %v, want nil", de.Err)
	}
	return de
}

func slotRepoErrorContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
