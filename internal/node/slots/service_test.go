package slots_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

func TestSlotServiceGetSlotsReturnsExactPairAndCallsProviderOnce(t *testing.T) {
	want := stateslots.SlotPair{
		A: stateslots.CoreSlot{
			Slot:       stateslots.SlotA,
			Core:       stateslots.CoreXray,
			Version:    "1.8.0",
			BinaryPath: "/usr/local/bin/xray",
			ConfigPath: "/etc/xui/slot-a/config.json",
			RevisionID: "revision-a",
			State:      stateslots.SlotStateActive,
		},
		B: stateslots.CoreSlot{
			Slot:       stateslots.SlotB,
			Core:       stateslots.CoreXray,
			Version:    "1.7.0",
			BinaryPath: "/usr/local/bin/xray",
			ConfigPath: "/etc/xui/slot-b/config.json",
			RevisionID: "revision-b",
			State:      stateslots.SlotStateStandby,
		},
	}
	want.Active = &want.A
	provider := &pairProvider{pair: want}

	got, err := slots.NewSlotService(provider).GetSlots()
	if err != nil {
		t.Fatalf("GetSlots() error = %v", err)
	}
	if got != want {
		t.Fatalf("GetSlots() = %#v, want exact pair %#v", got, want)
	}
	if provider.calls != 1 {
		t.Fatalf("GetPair() calls = %d, want 1", provider.calls)
	}
}

func TestSlotServiceGetSlotsReturnsProviderErrorIdentity(t *testing.T) {
	wantPair := stateslots.SlotPair{
		A: stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
		B: stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
	}
	wantErr := errors.New("pair provider failed")
	provider := &pairProvider{pair: wantPair, err: wantErr}

	got, err := slots.NewSlotService(provider).GetSlots()
	if got != wantPair {
		t.Fatalf("GetSlots() pair = %#v, want exact pair %#v", got, wantPair)
	}
	if err != wantErr {
		t.Fatalf("GetSlots() error identity = %v, want %v", err, wantErr)
	}
	if provider.calls != 1 {
		t.Fatalf("GetPair() calls = %d, want 1", provider.calls)
	}
}

func TestSlotServiceGetSlotsUsesProductionStateComposition(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB(): %v", err)
	}
	repo := stateslots.NewSlotRepo(db)
	service := slots.NewSlotService(repo)
	rowsBefore := countCoreSlots(t, db)
	migrationsBefore := countMigrations(t, db)

	got, err := service.GetSlots()
	if err != nil {
		t.Fatalf("GetSlots() error = %v", err)
	}
	wantA := stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty}
	wantB := stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty}
	if got.A != wantA || got.B != wantB || got.Active != nil {
		t.Fatalf("GetSlots() = %#v, want fresh empty A/B pair", got)
	}
	if rowsAfter := countCoreSlots(t, db); rowsAfter != rowsBefore {
		t.Fatalf("core_slots rows after GetSlots() = %d, want unchanged %d", rowsAfter, rowsBefore)
	}
	if migrationsAfter := countMigrations(t, db); migrationsAfter != migrationsBefore {
		t.Fatalf("schema_migrations rows after GetSlots() = %d, want unchanged %d", migrationsAfter, migrationsBefore)
	}
}

type pairProvider struct {
	pair  stateslots.SlotPair
	err   error
	calls int
}

func (p *pairProvider) GetPair() (stateslots.SlotPair, error) {
	p.calls++
	return p.pair, p.err
}

func countCoreSlots(t *testing.T, db *sql.DB) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM core_slots").Scan(&count); err != nil {
		t.Fatalf("count core_slots: %v", err)
	}
	return count
}

func countMigrations(t *testing.T, db *sql.DB) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	return count
}
