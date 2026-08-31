package cert

import (
	"context"
	"errors"
	"testing"

	"github.com/wcyws/xui/internal/node/xray"
)

func TestRenewalReloaderReloadXrayAfterRenewCallsProviderOnceWithSameContext(t *testing.T) {
	type contextKey string
	ctx := context.WithValue(context.Background(), contextKey("request"), "renewal-42")
	provider := &recordingXrayRestarter{
		status: xray.RuntimeStatus{PID: 4242},
	}
	reloader := NewRenewalReloader(provider)

	if err := reloader.ReloadXrayAfterRenew(ctx); err != nil {
		t.Fatalf("ReloadXrayAfterRenew() error = %v, want nil", err)
	}
	if provider.calls != 1 {
		t.Fatalf("RestartActive() calls = %d, want 1", provider.calls)
	}
	if provider.ctx != ctx {
		t.Fatal("RestartActive() context differs from caller context")
	}
}

func TestRenewalReloaderReloadXrayAfterRenewReturnsProviderFailureOnce(t *testing.T) {
	for _, name := range []string{"restart failure", "status failure"} {
		t.Run(name, func(t *testing.T) {
			cause := errors.New(name)
			provider := &recordingXrayRestarter{err: cause}
			reloader := NewRenewalReloader(provider)

			err := reloader.ReloadXrayAfterRenew(context.Background())
			if !errors.Is(err, cause) {
				t.Fatalf("ReloadXrayAfterRenew() error = %v, want preserved cause %v", err, cause)
			}
			if provider.calls != 1 {
				t.Fatalf("RestartActive() calls = %d, want 1", provider.calls)
			}
		})
	}
}

type recordingXrayRestarter struct {
	status xray.RuntimeStatus
	err    error
	calls  int
	ctx    context.Context
}

func (r *recordingXrayRestarter) RestartActive(ctx context.Context) (xray.RuntimeStatus, error) {
	r.calls++
	r.ctx = ctx
	return r.status, r.err
}
