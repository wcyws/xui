package metrics_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestSlotSnapshotCollectorReturnsExactPairAndCallsProviderOnce(t *testing.T) {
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
	provider := &slotProvider{pair: want}

	got, err := metrics.NewSlotSnapshotCollector(provider).CollectSlotSnapshot()
	if err != nil {
		t.Fatalf("CollectSlotSnapshot() error = %v", err)
	}
	if got != want {
		t.Fatalf("CollectSlotSnapshot() = %#v, want exact pair %#v", got, want)
	}
	if provider.calls != 1 {
		t.Fatalf("GetSlots() calls = %d, want 1", provider.calls)
	}
}

func TestSlotSnapshotCollectorReturnsProviderErrorIdentityAndCallsProviderOnce(t *testing.T) {
	wantPair := stateslots.SlotPair{
		A: stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
		B: stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
	}
	wantErr := errors.New("slot provider failed")
	provider := &slotProvider{pair: wantPair, err: wantErr}

	got, err := metrics.NewSlotSnapshotCollector(provider).CollectSlotSnapshot()
	if got != wantPair {
		t.Fatalf("CollectSlotSnapshot() pair = %#v, want exact pair %#v", got, wantPair)
	}
	if err != wantErr {
		t.Fatalf("CollectSlotSnapshot() error identity = %v, want %v", err, wantErr)
	}
	if provider.calls != 1 {
		t.Fatalf("GetSlots() calls = %d, want 1", provider.calls)
	}
}

func TestSlotSnapshotCollectorUsesProductionStateComposition(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	report, err := statecore.MigrateStateDB(db)
	if err != nil {
		t.Fatalf("MigrateStateDB(): %v", err)
	}
	wantApplied := []statecore.AppliedMigration{
		{Version: 1, Name: nodemigrations.CreateNodeMetaMigrationName},
		{Version: trafficmigrations.TrafficCountersMigrationVersion, Name: trafficmigrations.TrafficCountersMigrationName},
		{Version: trafficmigrations.CurrentTrafficPolicyMigrationVersion, Name: trafficmigrations.CurrentTrafficPolicyMigrationName},
		{Version: slotmigrations.CoreSlotsMigrationVersion, Name: slotmigrations.CoreSlotsMigrationName},
		{Version: trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion, Name: trafficmigrations.CurrentTrafficPolicyCollectionMigrationName},
	}
	if len(report.Applied) != len(wantApplied) {
		t.Fatalf("MigrateStateDB() applied = %#v, want v1-v5 %#v", report.Applied, wantApplied)
	}
	for i, want := range wantApplied {
		if got := report.Applied[i]; got != want {
			t.Fatalf("MigrateStateDB() applied[%d] = %#v, want %#v", i, got, want)
		}
	}
	if report.CurrentVersion != trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion {
		t.Fatalf("MigrateStateDB() current version = %d, want %d", report.CurrentVersion, trafficmigrations.CurrentTrafficPolicyCollectionMigrationVersion)
	}

	repo := stateslots.NewSlotRepo(db)
	service := nodeslots.NewSlotService(repo)
	collector := metrics.NewSlotSnapshotCollector(service)

	got, err := collector.CollectSlotSnapshot()
	if err != nil {
		t.Fatalf("CollectSlotSnapshot() error = %v", err)
	}
	want := stateslots.SlotPair{
		A: stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
		B: stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
	}
	if got != want {
		t.Fatalf("CollectSlotSnapshot() = %#v, want fresh empty A/B pair %#v", got, want)
	}
}

type slotProvider struct {
	pair  stateslots.SlotPair
	err   error
	calls int
}

func (p *slotProvider) GetSlots() (stateslots.SlotPair, error) {
	p.calls++
	return p.pair, p.err
}
