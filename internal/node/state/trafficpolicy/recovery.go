package trafficpolicy

import (
	"encoding/json"
	"errors"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	traffic "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/state/core"
)

const RecoveryMetaKey = "traffic.recovery"

type RecoveryStore struct{ meta *core.MetaRepository }

func NewRecoveryStore(meta *core.MetaRepository) *RecoveryStore { return &RecoveryStore{meta: meta} }
func (s *RecoveryStore) ReadRecoveryBasis() (*traffic.NodeRecoveryBasis, error) {
	raw, err := s.meta.GetMeta(RecoveryMetaKey)
	if errors.Is(err, derrors.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var basis traffic.NodeRecoveryBasis
	if err := json.Unmarshal([]byte(raw), &basis); err != nil {
		return nil, err
	}
	return &basis, nil
}
func (s *RecoveryStore) SaveRecoveryBasis(basis traffic.NodeRecoveryBasis) error {
	raw, err := json.Marshal(basis)
	if err != nil {
		return err
	}
	return s.meta.SetMeta(RecoveryMetaKey, string(raw))
}
