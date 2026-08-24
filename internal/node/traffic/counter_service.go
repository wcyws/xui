package traffic

import "github.com/wcyws/xui/internal/node/state/counters"

// CounterService applies traffic deltas through the Node-local counter repository.
type CounterService struct {
	repo *counters.CounterRepo
}

// NewCounterService binds the service to an existing counter repository.
func NewCounterService(repo *counters.CounterRepo) *CounterService {
	return &CounterService{repo: repo}
}

// ApplyCounterDelta persists delta for the exact scope and returns the committed counter.
func (s *CounterService) ApplyCounterDelta(scope counters.TrafficScope, delta counters.TrafficDelta) (counters.TrafficCounter, error) {
	return s.repo.AddDelta(scope, delta)
}
