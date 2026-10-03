package clients

import (
	"context"
	"log/slog"
)

const EventClientList = "CLIENT_LIST"

// ClientLister reads all global identities from the caller-owned repository.
type ClientLister interface {
	List(context.Context, ClientFilter) ([]GlobalClient, error)
}

// ClientListReader owns no persistence, cache or client lifecycle.
type ClientListReader struct{ lister ClientLister }

func NewClientListReader(lister ClientLister) *ClientListReader {
	return &ClientListReader{lister: lister}
}

func (r *ClientListReader) ListClients(ctx context.Context, filter ClientFilter) ([]GlobalClient, error) {
	items, err := r.lister.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	slog.DebugContext(ctx, EventClientList)
	return items, nil
}
