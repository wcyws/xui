package quota

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

// ProcessScheduledResets commits at most the latest due boundary. The owner
// performs collection and enforcement after this short transaction returns.
func ProcessScheduledResets(ctx context.Context, db *sql.DB, nodeID string, now time.Time) (*statepolicy.NodeCycleState, error) {
	var committed *statepolicy.NodeCycleState
	err := core.WithStateTx(db, func(tx *sql.Tx) error {
		r, err := statepolicy.ReadNodeQuotaTx(ctx, tx)
		if err != nil {
			return err
		}
		if r == nil || r.ResetPolicy == nil {
			return nil
		}
		c, err := statepolicy.ReadNodeCycleTx(ctx, tx)
		if err != nil {
			return err
		}
		if !policy.SameResetPolicy(r.ResetPolicy, c.Plan) {
			return errors.New("received plan and progress do not match")
		}
		due, ready := r.ResetPolicy.LatestDue(now)
		if !ready || c.LastResetAt != nil && !due.After(*c.LastResetAt) {
			return nil
		}
		next, err := r.ResetPolicy.Next(due)
		if err != nil {
			return err
		}
		stamp := now.UTC()
		var id string
		err = tx.QueryRowContext(ctx, `UPDATE traffic_counters SET cycle_usage=0,updated_at=?
WHERE scope_type='node' AND scope_id=? RETURNING scope_id`, stamp.Format(time.RFC3339Nano), nodeID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return derrors.NotFound("traffic counter not found", "ProcessScheduledResets").WithWrap(err)
		}
		if err != nil {
			return err
		}
		pending := "pending"
		c.LastResetAt = &due
		c.LastCommittedAt = &stamp
		c.NextResetAt = &next
		c.Execution = &pending
		c.FailurePhase = nil
		if err = statepolicy.WriteNodeCycleTx(ctx, tx, c, stamp); err != nil {
			return err
		}
		committed = &c
		return nil
	})
	if err != nil {
		return nil, err
	}
	return committed, nil
}
func SaveScheduledExecution(ctx context.Context, db *sql.DB, c statepolicy.NodeCycleState, execution, failurePhase string) error {
	c.Execution = &execution
	c.FailurePhase = nil
	if failurePhase != "" {
		c.FailurePhase = &failurePhase
	}
	return core.WithStateTx(db, func(tx *sql.Tx) error { return statepolicy.WriteNodeCycleTx(ctx, tx, c, time.Now()) })
}
