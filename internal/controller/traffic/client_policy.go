package traffic

import (
	"errors"
	"time"
)

// GlobalClientPolicy is the persisted global Client B policy. It contains no
// usage or eligibility state; callers decide those separately.
type GlobalClientPolicy struct {
	ClientID   string
	QuotaBytes int64
	Enabled    bool
	ExpiresAt  *time.Time
}

// Validate checks the values owned by the global Client policy repository.
func (p GlobalClientPolicy) Validate() error {
	if p.ClientID == "" {
		return errors.New("client ID must not be empty")
	}
	if p.QuotaBytes < 0 {
		return errors.New("quota bytes must not be negative")
	}
	return nil
}
