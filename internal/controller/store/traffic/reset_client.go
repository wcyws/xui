package traffic

import (
	"context"
	"database/sql"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// ResetClientCycle commits only the current global B cycle. An absent usage
// row is a valid empty cycle; no observation, history or watermark is created.
func (r *ContributionRepository) ResetClientCycle(ctx context.Context, clientID string) (bool, error) {
	if r == nil || r.tx == nil {
		return false, derrors.New(derrors.CodeUnavailable, "client cycle repository is unavailable")
	}
	var present bool
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE client_traffic_usage SET cycle_uplink = 0, cycle_downlink = 0 WHERE client_id = ?`, clientID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		present = affected > 0
		return err
	})
	if err != nil {
		return false, derrors.New("traffic.client_cycle_reset_failed", "client cycle reset failed").WithWrap(err)
	}
	return present, nil
}
