package nodes

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// DeleteReport identifies the one committed deletion.
type DeleteReport struct {
	ID string `json:"id"`
}

type NodeDeleterRepository interface {
	DeleteUnused(context.Context, string) error
}

type NodeDeleter struct{ repository NodeDeleterRepository }

func NewNodeDeleter(repository NodeDeleterRepository) *NodeDeleter {
	return &NodeDeleter{repository: repository}
}

// DeleteNode delegates exactly once to the atomic restricted repository entry.
func (d *NodeDeleter) DeleteNode(ctx context.Context, nodeID string) (DeleteReport, error) {
	if ctx == nil || !validNodeCreateText(nodeID) {
		return DeleteReport{}, derrors.Invalid("node delete input is invalid", "nodes.NodeDeleter.DeleteNode")
	}
	if d == nil || isNilNodeUpdaterDependency(d.repository) {
		return DeleteReport{}, derrors.Unavailable("node deleter is unavailable", "nodes.NodeDeleter.DeleteNode")
	}
	if err := d.repository.DeleteUnused(ctx, nodeID); err != nil {
		return DeleteReport{}, err
	}
	return DeleteReport{ID: nodeID}, nil
}
