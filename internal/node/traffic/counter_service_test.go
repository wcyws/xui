package traffic_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/traffic"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestCounterServiceApplyCounterDelta_PersistsAndReturnsCommittedCounter(t *testing.T) {
	db := openTrafficCounterTestDB(t)
	repo := counters.NewCounterRepo(db)
	service := traffic.NewCounterService(repo)
	scope := counters.TrafficScope{Type: "client", ID: "client-a"}

	if _, err := service.ApplyCounterDelta(scope, counters.TrafficDelta{Uplink: 11, Downlink: 7}, 41, 101, 202, "boot-a"); err != nil {
		t.Fatalf("first ApplyCounterDelta() error = %v", err)
	}

	got, err := service.ApplyCounterDelta(scope, counters.TrafficDelta{Uplink: 13, Downlink: 17}, 59, 303, 404, "boot-b")
	if err != nil {
		t.Fatalf("second ApplyCounterDelta() error = %v", err)
	}
	if got.Scope != scope {
		t.Fatalf("ApplyCounterDelta() scope = %#v, want %#v", got.Scope, scope)
	}
	if got.UplinkTotal != 24 || got.DownlinkTotal != 24 || got.CycleUsage != 100 {
		t.Fatalf("ApplyCounterDelta() committed totals = (%d, %d, %d), want (24, 24, 100)", got.UplinkTotal, got.DownlinkTotal, got.CycleUsage)
	}
	if got.LastRawUplink != 303 || got.LastRawDownlink != 404 || got.XrayBootID != "boot-b" {
		t.Fatalf("ApplyCounterDelta() committed raw state = (%d, %d, %q), want (303, 404, %q)", got.LastRawUplink, got.LastRawDownlink, got.XrayBootID, "boot-b")
	}
	if got.UpdatedAt.IsZero() {
		t.Fatal("ApplyCounterDelta() committed UpdatedAt is zero")
	}

	persisted, err := repo.Get(scope)
	if err != nil {
		t.Fatalf("read persisted counter: %v", err)
	}
	if persisted != got {
		t.Fatalf("persisted counter = %#v, returned = %#v", persisted, got)
	}
}

func TestCounterServiceApplyCounterDelta_PreservesRepositoryError(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	service := traffic.NewCounterService(counters.NewCounterRepo(db))
	_, err = service.ApplyCounterDelta(
		counters.TrafficScope{Type: "node", ID: "node-a"},
		counters.TrafficDelta{Uplink: 1},
		7,
		0,
		0,
		"",
	)
	if err == nil {
		t.Fatal("ApplyCounterDelta() error = nil on database without traffic migration")
	}

	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("ApplyCounterDelta() error = %T %v, want DomainError", err, err)
	}
	if domainErr.Code != counters.CodeCounterRepoDeltaFailed || domainErr.Err == nil {
		t.Fatalf("ApplyCounterDelta() DomainError = %#v, want repository code with cause", domainErr)
	}
	if !errors.Is(err, domainErr.Err) {
		t.Fatalf("ApplyCounterDelta() error does not preserve repository cause: %v", err)
	}
	if domainErr.Op != "counters.CounterRepo.AddDelta" {
		t.Fatalf("ApplyCounterDelta() operation = %q, want counters.CounterRepo.AddDelta", domainErr.Op)
	}
}

func TestCounterServiceApplyCounterDelta_ForwardsArgumentsExactlyOnce(t *testing.T) {
	committed := counters.TrafficCounter{
		Scope:           counters.TrafficScope{Type: "node", ID: "node-a"},
		UplinkTotal:     101,
		DownlinkTotal:   202,
		CycleUsage:      303,
		LastRawUplink:   404,
		LastRawDownlink: 505,
		XrayBootID:      "boot-committed",
	}
	provider := &recordingCounterDeltaProvider{committed: committed}
	service := traffic.NewCounterService(provider)
	scope := counters.TrafficScope{Type: "client", ID: "client-a"}
	directionalDelta := counters.TrafficDelta{Uplink: 11, Downlink: 17}

	got, err := service.ApplyCounterDelta(scope, directionalDelta, 23, 29, 31, "boot-a")
	if err != nil {
		t.Fatalf("ApplyCounterDelta() error = %v", err)
	}
	if got != committed {
		t.Fatalf("ApplyCounterDelta() result = %#v, want committed %#v", got, committed)
	}
	if provider.calls != 1 {
		t.Fatalf("provider AddDelta() calls = %d, want 1", provider.calls)
	}
	if provider.scope != scope || provider.directionalDelta != directionalDelta || provider.cycleDelta != 23 || provider.rawUplink != 29 || provider.rawDownlink != 31 || provider.xrayBootID != "boot-a" {
		t.Fatalf("provider arguments = %#v, want scope=%#v directional=%#v cycle=%d raw=(%d, %d) boot=%q", provider, scope, directionalDelta, 23, 29, 31, "boot-a")
	}
}

func TestCounterServiceApplyCounterDelta_ReturnsProviderErrorUnchanged(t *testing.T) {
	providerErr := errors.New("provider failure")
	provider := &recordingCounterDeltaProvider{err: providerErr}
	service := traffic.NewCounterService(provider)

	got, err := service.ApplyCounterDelta(
		counters.TrafficScope{Type: "outbound", ID: "outbound-a"},
		counters.TrafficDelta{Uplink: 5, Downlink: 7},
		13,
		17,
		19,
		"boot-a",
	)
	if got != (counters.TrafficCounter{}) {
		t.Fatalf("ApplyCounterDelta() result = %#v, want zero value", got)
	}
	if err != providerErr {
		t.Fatalf("ApplyCounterDelta() error = %v, want unchanged provider error %v", err, providerErr)
	}
	if provider.calls != 1 {
		t.Fatalf("provider AddDelta() calls = %d, want 1", provider.calls)
	}
}

type recordingCounterDeltaProvider struct {
	calls            int
	scope            counters.TrafficScope
	directionalDelta counters.TrafficDelta
	cycleDelta       int64
	rawUplink        int64
	rawDownlink      int64
	xrayBootID       string
	committed        counters.TrafficCounter
	err              error
}

func (p *recordingCounterDeltaProvider) AddDelta(scope counters.TrafficScope, directionalDelta counters.TrafficDelta, cycleDelta, rawUplink, rawDownlink int64, xrayBootID string) (counters.TrafficCounter, error) {
	p.calls++
	p.scope = scope
	p.directionalDelta = directionalDelta
	p.cycleDelta = cycleDelta
	p.rawUplink = rawUplink
	p.rawDownlink = rawDownlink
	p.xrayBootID = xrayBootID
	return p.committed, p.err
}

func openTrafficCounterTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB(): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	definitions := trafficmigrations.Definitions()
	if len(definitions) == 0 {
		t.Fatal("traffic migration definitions = 0, want canonical traffic migrations")
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin traffic migration: %v", err)
	}
	for _, definition := range definitions {
		if err := definition.Up(tx); err != nil {
			_ = tx.Rollback()
			t.Fatalf("apply traffic migration %d (%s): %v", definition.Version, definition.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit traffic migration: %v", err)
	}
	return db
}
