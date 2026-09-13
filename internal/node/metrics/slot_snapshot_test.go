package metrics_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

func TestRunningConfigSnapshotCollectorReturnsExactStateAndCallsProviderOnce(t *testing.T) {
	want := &stateslots.RunningConfigState{
		RequestedRevisionID: "revision-1",
		RunningRevisionID:   "revision-1",
		CoreType:            "xray",
		CoreVersion:         "1.8.0",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	provider := &runningConfigProvider{state: want}

	got, err := metrics.NewRunningConfigSnapshotCollector(provider).CollectRunningConfigSnapshot()
	if err != nil {
		t.Fatalf("CollectRunningConfigSnapshot() error = %v", err)
	}
	if got != want {
		t.Fatalf("CollectRunningConfigSnapshot() pointer = %p, want exact %p", got, want)
	}
	if provider.calls != 1 {
		t.Fatalf("GetRunningConfig() calls = %d, want 1", provider.calls)
	}
}

func TestRunningConfigSnapshotCollectorReturnsProviderErrorIdentity(t *testing.T) {
	wantState := &stateslots.RunningConfigState{RuntimeState: bundle.RuntimeStateUnknown}
	wantErr := errors.New("running config provider failed")
	provider := &runningConfigProvider{state: wantState, err: wantErr}

	got, err := metrics.NewRunningConfigSnapshotCollector(provider).CollectRunningConfigSnapshot()
	if got != wantState {
		t.Fatalf("CollectRunningConfigSnapshot() state = %p, want exact %p", got, wantState)
	}
	if err != wantErr {
		t.Fatalf("CollectRunningConfigSnapshot() error = %v, want exact %v", err, wantErr)
	}
	if provider.calls != 1 {
		t.Fatalf("GetRunningConfig() calls = %d, want 1", provider.calls)
	}
}

func TestRunningConfigSnapshotCollectorUsesRealServiceAndRepository(t *testing.T) {
	db, err := statecore.OpenStateDB(t.TempDir() + "/state.db")
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	want := stateslots.RunningConfigState{
		RequestedRevisionID: "revision-1",
		RunningRevisionID:   "revision-1",
		CoreType:            "xray",
		CoreVersion:         "1.8.0",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	repo := stateslots.NewRunningConfigRepo(db)
	if err := repo.Upsert(want); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	service := nodeslots.NewRunningConfigService(repo)
	got, err := metrics.NewRunningConfigSnapshotCollector(service).CollectRunningConfigSnapshot()
	if err != nil {
		t.Fatalf("CollectRunningConfigSnapshot() error = %v", err)
	}
	if got == nil || !reflect.DeepEqual(*got, want) {
		t.Fatalf("CollectRunningConfigSnapshot() = %#v, want %#v", got, want)
	}
}

type runningConfigProvider struct {
	state *stateslots.RunningConfigState
	err   error
	calls int
}

func (p *runningConfigProvider) GetRunningConfig() (*stateslots.RunningConfigState, error) {
	p.calls++
	return p.state, p.err
}
