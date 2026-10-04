package clients

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// ClientUnassignRepository is the caller-owned F20 persistence seam.
type ClientUnassignRepository interface {
	DeleteBinding(context.Context, string, string) error
}

type ClientUnassigner struct{ repository ClientUnassignRepository }

func NewClientUnassigner(repository ClientUnassignRepository) *ClientUnassigner {
	return &ClientUnassigner{repository: repository}
}

// UnassignClientFromNode reports only a successfully committed exact Binding.
func (s *ClientUnassigner) UnassignClientFromNode(ctx context.Context, nodeID, clientID string) (DeleteReport, error) {
	if s == nil || s.repository == nil {
		return DeleteReport{}, derrors.New(derrors.CodeUnavailable, "client unassigner is unavailable")
	}
	if err := s.repository.DeleteBinding(ctx, nodeID, clientID); err != nil {
		return DeleteReport{}, err
	}
	return DeleteReport{ClientID: clientID, AffectedNodeIDs: []string{nodeID}}, nil
}
