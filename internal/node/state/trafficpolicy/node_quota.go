package trafficpolicy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
	"time"
)

const nodeQuotaKey = "traffic.node_quota"

func (s *EligibilityStore) SaveNodeQuota(ctx context.Context, r policy.NodeQuotaRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.Validate(); err != nil {
		return err
	}
	node, err := s.meta.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		return err
	}
	if node != r.NodeID {
		return errors.New("quota target does not match Node identity")
	}
	return core.WithStateTx(s.policy.db, func(tx *sql.Tx) error {
		current, err := ReadNodeQuotaTx(ctx, tx)
		if err != nil {
			return err
		}
		c, err := ReadNodeCycleTx(ctx, tx)
		if err != nil {
			return err
		}
		received := r.ReceivedNodeQuota
		if !r.ResetPolicyPresent && current != nil && current.ResetPolicyPresent {
			received.ResetPolicy = current.ResetPolicy
			received.ResetPolicyPresent = true
			received.PolicyID = policy.NodeQuotaContentID(received.NodeQuotaBytes, received.NodeUsageMode, received.ResetPolicy)
		}
		if received.ResetPolicyPresent && received.ResetPolicy != nil && !policy.SameResetPolicy(received.ResetPolicy, c.Plan) {
			first := received.ResetPolicy.FirstResetAt.UTC()
			c = NodeCycleState{Plan: received.ResetPolicy, NextResetAt: &first}
		}
		c.ReceiptPolicyID = r.PolicyID
		raw, err := json.Marshal(received)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO node_meta(key,value,updated_at) VALUES(?,?,CURRENT_TIMESTAMP)
ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`, nodeQuotaKey, string(raw))
		if err != nil {
			return err
		}
		return WriteNodeCycleTx(ctx, tx, c, time.Now())
	})
}
func (s *EligibilityStore) resolveNodeQuota(ctx context.Context, p policy.TrafficPolicyDocument) (policy.TrafficPolicyDocument, error) {
	if err := ctx.Err(); err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	raw, err := s.meta.GetMeta(nodeQuotaKey)
	if errors.Is(err, derrors.ErrNotFound) {
		return p, nil
	}
	if err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	r, err := policy.DecodeReceivedNodeQuota([]byte(raw))
	if err != nil {
		return policy.TrafficPolicyDocument{}, err
	}
	p.NodeQuotaBytes = &r.NodeQuotaBytes
	p.NodeUsageMode = r.NodeUsageMode
	return p, nil
}
