package drafts

import (
	"context"

	"github.com/wcyws/xui/internal/controller/clients"
)

// DraftGetter is the F21 persistence seam consumed by GetService.
type DraftGetter interface {
	GetOrCreate(context.Context, string) (Draft, error)
}

// NodeClientLister is the F08 identity-view seam consumed by GetService.
type NodeClientLister interface {
	ListNodeClients(context.Context, string) ([]clients.NodeClientView, error)
}

// DraftView combines the persisted editable Draft with the independent,
// read-only node client identity view.
type DraftView struct {
	Draft       Draft                    `json:"draft"`
	NodeClients []clients.NodeClientView `json:"node_clients"`
}

// GetService composes the caller-owned Draft and node-client providers.
type GetService struct {
	drafts  DraftGetter
	clients NodeClientLister
}

// NewGetService binds the F21 Draft and F08 node-client providers.
func NewGetService(drafts DraftGetter, clients NodeClientLister) *GetService {
	return &GetService{drafts: drafts, clients: clients}
}

// GetOrCreateDraft gets or initializes the persisted Draft, then reads the
// current node-client identity view. The two provider calls are intentionally
// independent; a failed second read does not undo a committed initialization.
func (s *GetService) GetOrCreateDraft(ctx context.Context, nodeID string) (DraftView, error) {
	draft, err := s.drafts.GetOrCreate(ctx, nodeID)
	if err != nil {
		return DraftView{}, err
	}

	nodeClients, err := s.clients.ListNodeClients(ctx, nodeID)
	if err != nil {
		return DraftView{}, err
	}

	return DraftView{Draft: draft, NodeClients: nodeClients}, nil
}
