package slots_test

import (
	"errors"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/slots"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

func TestRunningConfigServiceReturnsExactStateAndCallsProviderOnce(t *testing.T) {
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

	got, err := slots.NewRunningConfigService(provider).GetRunningConfig()
	if err != nil {
		t.Fatalf("GetRunningConfig() error = %v", err)
	}
	if got != want {
		t.Fatalf("GetRunningConfig() pointer = %p, want exact %p", got, want)
	}
	if provider.calls != 1 {
		t.Fatalf("Get() calls = %d, want 1", provider.calls)
	}
}

func TestRunningConfigServiceReturnsProviderErrorIdentity(t *testing.T) {
	wantState := &stateslots.RunningConfigState{RuntimeState: bundle.RuntimeStateUnknown}
	wantErr := errors.New("running config provider failed")
	provider := &runningConfigProvider{state: wantState, err: wantErr}

	got, err := slots.NewRunningConfigService(provider).GetRunningConfig()
	if got != wantState {
		t.Fatalf("GetRunningConfig() state = %p, want exact %p", got, wantState)
	}
	if err != wantErr {
		t.Fatalf("GetRunningConfig() error = %v, want exact %v", err, wantErr)
	}
	if provider.calls != 1 {
		t.Fatalf("Get() calls = %d, want 1", provider.calls)
	}
}

type runningConfigProvider struct {
	state *stateslots.RunningConfigState
	err   error
	calls int
}

func (p *runningConfigProvider) Get() (*stateslots.RunningConfigState, error) {
	p.calls++
	return p.state, p.err
}
