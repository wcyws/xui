// Package metrics provides Node-local read-only snapshot collectors.
package metrics

import stateslots "github.com/wcyws/xui/internal/node/state/slots"

// RunningConfigProvider is the N07-F01 public provider seam for the persisted
// running configuration state.
type RunningConfigProvider interface {
	GetRunningConfig() (*stateslots.RunningConfigState, error)
}

// RunningConfigSnapshotCollector collects the Node-local running
// configuration snapshot through the injected N07-F01 provider.
type RunningConfigSnapshotCollector struct {
	provider RunningConfigProvider
}

// NewRunningConfigSnapshotCollector binds the collector to an existing
// running configuration provider.
func NewRunningConfigSnapshotCollector(provider RunningConfigProvider) *RunningConfigSnapshotCollector {
	return &RunningConfigSnapshotCollector{provider: provider}
}

// CollectRunningConfigSnapshot returns the exact state and error supplied by
// the provider.
func (c *RunningConfigSnapshotCollector) CollectRunningConfigSnapshot() (*stateslots.RunningConfigState, error) {
	return c.provider.GetRunningConfig()
}
