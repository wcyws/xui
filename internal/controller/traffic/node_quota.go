// Package traffic owns Controller-side traffic policy domain values.
package traffic

import (
	"errors"

	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// NodeQuotaPolicy is the persisted Node A quota and usage mode. It does not
// represent the complete TrafficPolicy or any execution result.
type NodeQuotaPolicy struct {
	NodeID            string
	QuotaBytes        int64
	Mode              trafficpolicy.NodeUsageMode
	ResetPolicy       *trafficpolicy.FixedResetPolicy
	RecentResetPolicy *trafficpolicy.FixedResetPolicy
}

// Validate checks the values owned by the Node quota repository.
func (p NodeQuotaPolicy) Validate() error {
	if p.NodeID == "" {
		return errors.New("node ID must not be empty")
	}
	if p.QuotaBytes < 0 {
		return errors.New("quota bytes must not be negative")
	}
	if !p.Mode.Valid() {
		return errors.New("node usage mode is invalid")
	}
	if p.ResetPolicy != nil {
		if err := p.ResetPolicy.Validate(); err != nil {
			return err
		}
	}
	if p.RecentResetPolicy != nil {
		if err := p.RecentResetPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
