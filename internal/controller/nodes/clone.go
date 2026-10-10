package nodes

import (
	"context"
	"database/sql"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// CloneRepository keeps both record operations on the caller's transaction.
type CloneRepository interface {
	GetTx(context.Context, *sql.Tx, string) (Node, error)
	CreateTx(context.Context, *sql.Tx, Node) (Node, error)
}

type NodeRecordCloner struct{ repository CloneRepository }

func NewNodeRecordCloner(repository CloneRepository) *NodeRecordCloner {
	return &NodeRecordCloner{repository}
}

// CloneNodeRecord verifies the saved source and uses the original creator for
// a fresh identity. Every connection field comes from the explicit request.
func (s *NodeRecordCloner) CloneNodeRecord(ctx context.Context, tx *sql.Tx, sourceID string, input CreateNodeInput) (Node, error) {
	if s == nil || s.repository == nil || tx == nil {
		return Node{}, derrors.Unavailable("node record clone is unavailable", "CloneNodeRecord")
	}
	if _, err := s.repository.GetTx(ctx, tx, sourceID); err != nil {
		return Node{}, err
	}
	return NewNodeCreator(cloneCreateTx{s.repository, tx}).CreateNode(ctx, input)
}

type cloneCreateTx struct {
	repository CloneRepository
	tx         *sql.Tx
}

func (a cloneCreateTx) Create(ctx context.Context, input Node) (Node, error) {
	return a.repository.CreateTx(ctx, a.tx, input)
}
