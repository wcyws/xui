package tasks

import (
	"context"
	"errors"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

// CarryControllerRestore copies only the root's accepted recovery receipt
// into the staged database. Create remains queued-only and continues to own
// new timestamps. This operation preserves the exact ID and creation time.
func (r *Repository) CarryControllerRestore(ctx context.Context, receipt contracttask.Task) error {
	if receipt.Kind != "controller.restore" || receipt.NodeID != nil || receipt.Status != contracttask.StatusRunning || receipt.CreatedAt.IsZero() {
		return errors.New("invalid accepted Controller restore receipt")
	}
	res, err := r.db.ExecContext(ctx, insertTaskSQL, receipt.ID, receipt.Kind, nil, string(receipt.Payload), receipt.Status, receipt.Phase, receipt.Progress, receipt.CreatedAt.UTC().Format(time.RFC3339Nano), receipt.UpdatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		return errTaskConflict
	}
	return err
}
