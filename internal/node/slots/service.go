// Package slots provides Node-local running configuration services.
package slots

import stateslots "github.com/wcyws/xui/internal/node/state/slots"

// RunningConfigProvider reads the caller-owned Node-local running state.
type RunningConfigProvider interface {
	Get() (*stateslots.RunningConfigState, error)
}

// RunningConfigService returns the persisted running state through the state
// repository seam. The provider owns the database lifecycle.
type RunningConfigService struct {
	provider RunningConfigProvider
}

// NewRunningConfigService binds the service to an existing running-state
// provider.
func NewRunningConfigService(provider RunningConfigProvider) *RunningConfigService {
	return &RunningConfigService{provider: provider}
}

// GetRunningConfig returns the state supplied by the provider without
// changing it.
func (s *RunningConfigService) GetRunningConfig() (*stateslots.RunningConfigState, error) {
	return s.provider.Get()
}
