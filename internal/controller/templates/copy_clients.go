package templates

import (
	"context"
	"slices"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
)

// ClientAssigner is the existing complete-binding service bound to this transaction.
type ClientAssigner interface {
	AssignClientToNode(context.Context, clients.NodeClientBinding) (clients.NodeClientBinding, error)
}

// CopyClientSet preserves existing node-level state and requires explicit new state.
func CopyClientSet(ctx context.Context, assigner ClientAssigner, clientIDs []string, targetNodeID, inboundID string, existing []clients.NodeClientBinding, bindingDefaults map[string]bool) ([]clients.NodeClientBinding, error) {
	byID := make(map[string]clients.NodeClientBinding, len(existing))
	for _, b := range existing {
		byID[b.ClientID] = b
	}
	required := make(map[string]bool)
	for _, id := range clientIDs {
		if _, ok := byID[id]; !ok {
			required[id] = true
		}
	}
	if len(required) != len(bindingDefaults) {
		return nil, derrors.New(derrors.CodeInvalid, "explicit choices are required for exactly the new target bindings")
	}
	for id := range required {
		if _, ok := bindingDefaults[id]; !ok {
			return nil, derrors.New(derrors.CodeInvalid, "explicit choices are required for exactly the new target bindings")
		}
	}
	result := make([]clients.NodeClientBinding, 0, len(clientIDs))
	for _, id := range clientIDs {
		b, ok := byID[id]
		if !ok {
			b = clients.NodeClientBinding{NodeID: targetNodeID, ClientID: id, Enabled: bindingDefaults[id]}
		}
		b.InboundIDs = slices.Clone(b.InboundIDs)
		if !slices.Contains(b.InboundIDs, inboundID) {
			b.InboundIDs = append(b.InboundIDs, inboundID)
		}
		saved, err := assigner.AssignClientToNode(ctx, b)
		if err != nil {
			return nil, err
		}
		result = append(result, saved)
	}
	return result, nil
}
