package traffic

import "context"

// ClientTrafficReader checks the global identity before reading its committed
// B ledger. Both repositories remain caller-owned; reads have no side effects.
type ClientTrafficReader struct {
	clients PolicyClientReader
	ledger  ClientLedgerReader
}

func NewClientTrafficReader(clients PolicyClientReader, ledger ClientLedgerReader) *ClientTrafficReader {
	return &ClientTrafficReader{clients: clients, ledger: ledger}
}

func (r *ClientTrafficReader) GetClientTrafficAcrossNodes(ctx context.Context, clientID string) (ClientLedger, error) {
	if _, err := r.clients.Get(ctx, clientID); err != nil {
		return ClientLedger{}, err
	}
	ledger, err := r.ledger.GetClientLedger(ctx, clientID)
	if err != nil {
		return ClientLedger{}, err
	}
	return ledger, nil
}
