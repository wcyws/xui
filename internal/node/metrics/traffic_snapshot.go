package metrics

import trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"

// TrafficSnapshotProvider is the N05-F07 provider for persisted traffic
// contribution snapshots.
type TrafficSnapshotProvider interface {
	SnapshotTraffic() (trafficcontract.TrafficContributionSnapshot, error)
}

// TrafficSnapshotCollector collects the Node-local traffic contribution
// snapshot through the injected N05-F07 provider.
type TrafficSnapshotCollector struct {
	provider TrafficSnapshotProvider
}

// NewTrafficSnapshotCollector binds the collector to an existing traffic
// snapshot provider.
func NewTrafficSnapshotCollector(provider TrafficSnapshotProvider) *TrafficSnapshotCollector {
	return &TrafficSnapshotCollector{provider: provider}
}

// CollectTrafficSnapshot returns the exact snapshot and error supplied by the
// provider.
func (c *TrafficSnapshotCollector) CollectTrafficSnapshot() (trafficcontract.TrafficContributionSnapshot, error) {
	return c.provider.SnapshotTraffic()
}
