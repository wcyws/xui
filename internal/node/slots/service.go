// Package slots provides Node-local Core slot services.
package slots

import stateslots "github.com/wcyws/xui/internal/node/state/slots"

// PairProvider reads the caller-owned Node-local A/B slot pair.
type PairProvider interface {
	GetPair() (stateslots.SlotPair, error)
}

// SlotService returns the persisted A/B slot pair through the state repository
// seam. The provider owns the database lifecycle and slot invariants.
type SlotService struct {
	pairProvider PairProvider
}

// NewSlotService binds the service to an existing slot-pair provider.
func NewSlotService(pairProvider PairProvider) *SlotService {
	return &SlotService{pairProvider: pairProvider}
}

// GetSlots returns the pair supplied by the provider without changing it.
func (s *SlotService) GetSlots() (stateslots.SlotPair, error) {
	return s.pairProvider.GetPair()
}
