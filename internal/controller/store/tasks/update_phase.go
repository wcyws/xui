package tasks

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// SetPhase changes only producer-owned phase/progress and the update time.
func (r *Repository) SetPhase(ctx context.Context, taskID, phase string, progress int) error {
	if ctx == nil || taskID == "" {
		return derrors.Invalid("task phase input is invalid", "storetasks.SetPhase")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return derrors.Unavailable("task repository is unavailable", "storetasks.SetPhase")
	}
	written := false
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		if tx == nil {
			return errors.New("task phase transaction is unavailable")
		}
		result, err := tx.ExecContext(ctx, `UPDATE tasks SET phase = ?, progress = ?, updated_at = ? WHERE id = ?`,
			phase, progress, time.Now().UTC().Format(time.RFC3339Nano), taskID)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return sql.ErrNoRows
		}
		written = true
		return nil
	})
	if err != nil {
		code := derrors.Code("tasks.repo_set_phase_failed")
		if errors.Is(err, sql.ErrNoRows) {
			code = derrors.CodeNotFound
		}
		return derrors.New(code, "task phase could not be stored").WithOp("storetasks.SetPhase").WithWrap(err)
	}
	if !written {
		return derrors.New(derrors.CodeInternal, "task phase transaction did not write a record")
	}
	return nil
}
