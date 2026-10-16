package snapshots

import "context"

// InvalidateManagementHealth removes only the derived readiness sample when
// the current observation cannot establish health. Raw observations remain.
func (r *Repository) InvalidateManagementHealth(ctx context.Context, nodeID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM node_snapshots WHERE node_id = ?`, nodeID)
	return err
}
