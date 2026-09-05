package clients

import "context"

// ClientCreatorRepository is the narrow C01-F11 persistence seam consumed by
// the client create service. The provider owns timestamps and persistence
// error semantics.
type ClientCreatorRepository interface {
	Create(context.Context, GlobalClient) (GlobalClient, error)
}

// ClientCreator composes the caller-owned client repository into the client
// create service. It owns no validation, persistence, or client lifecycle.
type ClientCreator struct {
	repository ClientCreatorRepository
}

// NewClientCreator binds the caller-owned C01-F11 client repository.
func NewClientCreator(repository ClientCreatorRepository) *ClientCreator {
	return &ClientCreator{repository: repository}
}

// CreateClient forwards the exact caller context and GlobalClient input once
// and returns the complete persisted entity returned by the provider.
func (c *ClientCreator) CreateClient(ctx context.Context, input GlobalClient) (GlobalClient, error) {
	created, err := c.repository.Create(ctx, input)
	if err != nil {
		return GlobalClient{}, err
	}
	return created, nil
}
