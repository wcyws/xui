package traffic

import "github.com/wcyws/xui/internal/node/state/counters"

type counterDeltaProvider interface {
	AddDelta(scope counters.TrafficScope, directionalDelta counters.TrafficDelta, cycleDelta, rawUplink, rawDownlink int64, xrayBootID string) (counters.TrafficCounter, error)
}

// CounterService applies traffic deltas through the Node-local counter repository.
type CounterService struct {
	repo counterDeltaProvider
}

// NewCounterService binds the service to an existing counter repository.
func NewCounterService(repo counterDeltaProvider) *CounterService {
	return &CounterService{repo: repo}
}

// ApplyCounterDelta persists the directional delta, independent cycle usage,
// and current raw baseline for the exact scope, then returns the committed counter.
func (s *CounterService) ApplyCounterDelta(scope counters.TrafficScope, directionalDelta counters.TrafficDelta, cycleDelta, rawUplink, rawDownlink int64, xrayBootID string) (counters.TrafficCounter, error) {
	return s.repo.AddDelta(scope, directionalDelta, cycleDelta, rawUplink, rawDownlink, xrayBootID)
}
