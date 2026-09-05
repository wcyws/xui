package clients

import (
	"context"
	"log/slog"
)

// EventClientGet identifies the client read service operation. Its success
// diagnostic contains only the opaque stable client ID.
const EventClientGet = "CLIENT_GET"

// ClientGetter is the narrow C01-F12 repository seam consumed by the client
// read service. The provider owns persistence and error semantics.
type ClientGetter interface {
	Get(context.Context, string) (GlobalClient, error)
}

// ClientReader composes the caller-owned client getter into the PM04 client
// read service. It owns no repository, database, cache, or client lifecycle.
type ClientReader struct {
	getter ClientGetter
}

// NewClientReader binds the caller-owned C01-F12 client getter.
func NewClientReader(getter ClientGetter) *ClientReader {
	return &ClientReader{getter: getter}
}

// GetClient reads one complete GlobalClient through the provider exactly once
// and returns provider errors unchanged.
func (r *ClientReader) GetClient(ctx context.Context, clientID string) (GlobalClient, error) {
	got, err := r.getter.Get(ctx, clientID)
	if err != nil {
		return GlobalClient{}, err
	}

	slog.DebugContext(ctx, EventClientGet, "client_id", clientID)
	return got, nil
}
