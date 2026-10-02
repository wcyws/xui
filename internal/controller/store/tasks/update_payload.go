package tasks

import (
	"context"
	"encoding/json"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// UpdatePayload stores a domain-owned safe result and execution phase without
// changing the nine-field Task wire or the runner-owned status.
func (r *Repository) UpdatePayload(ctx context.Context, taskID string, payload json.RawMessage, phase string, progress int) error {
	if !json.Valid(payload) {
		return derrors.New(derrors.CodeInvalid, "task result is invalid")
	}
	result, err := r.db.ExecContext(ctx, `UPDATE tasks SET payload = ?, phase = ?, progress = ?, updated_at = ? WHERE id = ?`, string(payload), phase, progress, time.Now().UTC().Format(time.RFC3339Nano), taskID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err == nil && rows == 0 {
		return derrors.New(derrors.CodeNotFound, "task was not found")
	}
	return err
}
