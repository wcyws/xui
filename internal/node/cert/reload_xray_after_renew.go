package cert

import (
	"context"

	"github.com/wcyws/xui/internal/node/xray"
)

// ActiveXrayRestarter is the narrow Xray runtime capability needed after a
// renewed certificate has been installed.
type ActiveXrayRestarter interface {
	RestartActive(context.Context) (xray.RuntimeStatus, error)
}

// RenewalReloader restarts Xray after a caller completes certificate renewal.
// It does not read, install, or roll back certificate files.
type RenewalReloader struct {
	restarter ActiveXrayRestarter
}

// NewRenewalReloader binds certificate renewal to the Xray runtime provider.
func NewRenewalReloader(restarter ActiveXrayRestarter) *RenewalReloader {
	return &RenewalReloader{restarter: restarter}
}

// ReloadXrayAfterRenew asks the runtime provider to restart the active Xray
// service once. The resulting runtime status is not needed by this adapter.
func (r *RenewalReloader) ReloadXrayAfterRenew(ctx context.Context) error {
	_, err := r.restarter.RestartActive(ctx)
	return err
}
