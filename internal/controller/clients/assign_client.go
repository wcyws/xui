package clients

import "context"

// ClientBindingRepository is the caller-owned F16 persistence seam.
type ClientBindingRepository interface {
	UpsertBinding(context.Context, NodeClientBinding) (NodeClientBinding, error)
}

// ClientAssigner saves a complete independent node-client relationship.
type ClientAssigner struct{ repository ClientBindingRepository }

func NewClientAssigner(repository ClientBindingRepository) *ClientAssigner {
	return &ClientAssigner{repository: repository}
}

// AssignClientToNode returns the provider's persistent readback, including time.
func (s *ClientAssigner) AssignClientToNode(ctx context.Context, input NodeClientBinding) (NodeClientBinding, error) {
	persisted, err := s.repository.UpsertBinding(ctx, input)
	if err != nil {
		return NodeClientBinding{}, err
	}
	return persisted, nil
}
