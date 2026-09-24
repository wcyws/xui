package traffic

import (
	"context"

	"github.com/wcyws/xui/internal/controller/clients"
)

// ClientNodeView joins one current binding with its committed Client lifetime
// watermark. A nil BookedLifetime means this binding has no booked contribution.
type ClientNodeView struct {
	Binding        clients.NodeClientBinding
	BookedLifetime *ClientLedgerWatermark
}

// ClientBindingReader supplies current bindings and checks Client existence.
type ClientBindingReader interface {
	ListBindingsByClient(context.Context, string) ([]clients.NodeClientBinding, error)
}

// ClientLedgerReader supplies committed Client B usage and per-Node watermarks.
type ClientLedgerReader interface {
	GetClientLedger(context.Context, string) (ClientLedger, error)
}

// ClientNodeReader combines two caller-owned repositories without owning the
// database or a transaction across their separate reads.
type ClientNodeReader struct {
	bindings ClientBindingReader
	ledger   ClientLedgerReader
}

func NewClientNodeReader(bindings ClientBindingReader, ledger ClientLedgerReader) *ClientNodeReader {
	return &ClientNodeReader{bindings: bindings, ledger: ledger}
}

// ListClientNodes preserves binding order and disabled rows. Historical
// watermarks without a current binding remain in the ledger, not this view.
func (r *ClientNodeReader) ListClientNodes(ctx context.Context, clientID string) ([]ClientNodeView, error) {
	bindings, err := r.bindings.ListBindingsByClient(ctx, clientID)
	if err != nil {
		return nil, err
	}
	ledger, err := r.ledger.GetClientLedger(ctx, clientID)
	if err != nil {
		return nil, err
	}

	watermarks := make(map[string]*ClientLedgerWatermark, len(ledger.Watermarks))
	for i := range ledger.Watermarks {
		watermarks[ledger.Watermarks[i].NodeID] = &ledger.Watermarks[i]
	}

	views := make([]ClientNodeView, 0, len(bindings))
	for _, binding := range bindings {
		views = append(views, ClientNodeView{
			Binding:        binding,
			BookedLifetime: watermarks[binding.NodeID],
		})
	}
	return views, nil
}
