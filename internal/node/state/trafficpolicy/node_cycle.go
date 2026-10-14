package trafficpolicy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

const NodeCycleKey = "traffic.node_a_cycle"

// NodeCycleState retains only the current/recent plan and its associated progress.
type NodeCycleState struct {
	Plan            *policy.FixedResetPolicy `json:"plan"`
	ReceiptPolicyID string                   `json:"receipt_policy_id"`
	LastResetAt     *time.Time               `json:"last_reset_at"`
	LastCommittedAt *time.Time               `json:"last_committed_at"`
	NextResetAt     *time.Time               `json:"next_reset_at"`
	Execution       *string                  `json:"execution"`
	FailurePhase    *string                  `json:"failure_phase"`
}

func ReadNodeQuotaTx(ctx context.Context, tx *sql.Tx) (*policy.ReceivedNodeQuota, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM node_meta WHERE key=?`, nodeQuotaKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r, err := policy.DecodeReceivedNodeQuota([]byte(raw))
	return &r, err
}
func ReadNodeCycleTx(ctx context.Context, tx *sql.Tx) (NodeCycleState, error) {
	var c NodeCycleState
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM node_meta WHERE key=?`, NodeCycleKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal([]byte(raw), &c); err != nil {
		return c, err
	}
	if c.Plan != nil {
		if err = c.Plan.Validate(); err != nil {
			return c, err
		}
	}
	return c, nil
}
func WriteNodeCycleTx(ctx context.Context, tx *sql.Tx, c NodeCycleState, now time.Time) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO node_meta(key,value,updated_at) VALUES(?,?,?)
ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`, NodeCycleKey, string(raw), now.UTC().Format(time.RFC3339Nano))
	return err
}
func (s *EligibilityStore) NodeACycleObservation(ctx context.Context, nodeID string, now time.Time) (policy.NodeACycleObservation, error) {
	out := policy.NodeACycleObservation{NodeID: nodeID, ObservedAt: now.UTC()}
	tx, err := s.policy.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	r, err := ReadNodeQuotaTx(ctx, tx)
	if err != nil {
		return out, err
	}
	c, err := ReadNodeCycleTx(ctx, tx)
	if err != nil {
		return out, err
	}
	if r != nil {
		out.ResetPolicy = r.ResetPolicy
	}
	if c.Plan != nil {
		id := c.Plan.ID()
		out.PlanID = &id
		out.LastResetAt = c.LastResetAt
		out.LastCommittedAt = c.LastCommittedAt
		out.Execution = c.Execution
		out.FailurePhase = c.FailurePhase
		if out.ResetPolicy != nil {
			if !policy.SameResetPolicy(out.ResetPolicy, c.Plan) {
				return out, errors.New("received plan and progress do not match")
			}
			out.NextResetAt = c.NextResetAt
		}
	}
	return out, tx.Commit()
}
