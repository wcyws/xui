// Package metrics provides Node-local read-only snapshot collectors.
package metrics

import stateslots "github.com/wcyws/xui/internal/node/state/slots"

// SlotProvider is the N07-F01 public provider seam for the persisted A/B slot
// pair.
type SlotProvider interface {
	GetSlots() (stateslots.SlotPair, error)
}

// SlotSnapshotCollector collects the Node-local A/B slot snapshot through the
// injected N07-F01 provider.
type SlotSnapshotCollector struct {
	provider SlotProvider
}

// NewSlotSnapshotCollector binds the collector to an existing slot provider.
func NewSlotSnapshotCollector(provider SlotProvider) *SlotSnapshotCollector {
	return &SlotSnapshotCollector{provider: provider}
}

// CollectSlotSnapshot returns the exact pair and error supplied by the
// provider.
func (c *SlotSnapshotCollector) CollectSlotSnapshot() (stateslots.SlotPair, error) {
	return c.provider.GetSlots()
}
