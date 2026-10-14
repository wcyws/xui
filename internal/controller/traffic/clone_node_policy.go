package traffic

import (
	"context"
	"database/sql"
	"errors"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type CloneNodePolicyRepository interface {
	GetNodeQuotaTx(context.Context, *sql.Tx, string) (NodeQuotaPolicy, error)
	PutNodeQuotaTx(context.Context, *sql.Tx, NodeQuotaPolicy) (NodeQuotaPolicy, error)
}

// CloneNodePolicy is the C23-F01 pure-save companion; explicit SetNodePolicy
// continues to save and synchronize through its original path.
func CloneNodePolicy(ctx context.Context, tx *sql.Tx, repository CloneNodePolicyRepository, sourceID, targetID string) (*NodePolicyView, error) {
	if repository == nil {
		return nil, derrors.Unavailable("node policy clone is unavailable", "CloneNodePolicy")
	}
	p, err := repository.GetNodeQuotaTx(ctx, tx, sourceID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	p.NodeID = targetID
	p.ResetPolicy = nil
	p.RecentResetPolicy = nil
	p, err = repository.PutNodeQuotaTx(ctx, tx, p)
	if err != nil {
		return nil, err
	}
	v := nodePolicyView(p)
	return &v, nil
}
