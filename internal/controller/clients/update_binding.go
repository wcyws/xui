package clients

import (
	"context"
	"database/sql"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// NodeClientBindingRepository reads and writes through the same caller Tx.
type NodeClientBindingRepository interface {
	GetBindingTx(context.Context, *sql.Tx, string, string) (NodeClientBinding, error)
	UpsertBindingTx(context.Context, *sql.Tx, NodeClientBinding) (NodeClientBinding, error)
}

type NodeClientBindingUpdater struct {
	transactor ClientUpdateTransactor
	repository NodeClientBindingRepository
}

func NewNodeClientBindingUpdater(transactor ClientUpdateTransactor, repository NodeClientBindingRepository) *NodeClientBindingUpdater {
	return &NodeClientBindingUpdater{transactor: transactor, repository: repository}
}

// UpdateNodeClientBinding merges present fields into an existing relationship.
// Readback is returned only after the caller transaction successfully commits.
func (s *NodeClientBindingUpdater) UpdateNodeClientBinding(ctx context.Context, nodeID, clientID string, patch NodeClientBindingPatch) (NodeClientBinding, error) {
	validText := func(value string) bool { return value != "" && strings.TrimSpace(value) == value }
	if ctx == nil || !validText(nodeID) || !validText(clientID) || (patch.InboundIDs == nil && patch.Enabled == nil) {
		return NodeClientBinding{}, derrors.New(derrors.CodeInvalid, "binding update requires an exact node/client and a field")
	}
	if patch.InboundIDs != nil {
		if *patch.InboundIDs == nil {
			return NodeClientBinding{}, derrors.New(derrors.CodeInvalid, "binding inbounds must not be null")
		}
		for _, id := range *patch.InboundIDs {
			if !validText(id) {
				return NodeClientBinding{}, derrors.New(derrors.CodeInvalid, "binding inbound IDs must be nonempty without surrounding whitespace")
			}
		}
	}
	if s == nil || s.transactor == nil || s.repository == nil {
		return NodeClientBinding{}, derrors.New(derrors.CodeUnavailable, "binding updater is unavailable")
	}
	var saved NodeClientBinding
	err := s.transactor.WithTx(ctx, func(tx *sql.Tx) error {
		current, err := s.repository.GetBindingTx(ctx, tx, nodeID, clientID)
		if err != nil {
			return err
		}
		if patch.InboundIDs != nil {
			current.InboundIDs = *patch.InboundIDs
		}
		if patch.Enabled != nil {
			current.Enabled = *patch.Enabled
		}
		saved, err = s.repository.UpsertBindingTx(ctx, tx, current)
		return err
	})
	if err != nil {
		return NodeClientBinding{}, derrors.Wrap(err, derrors.CodeInternal, "binding update transaction failed")
	}
	return saved, nil
}
