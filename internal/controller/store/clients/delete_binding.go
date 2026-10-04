package clients

import (
	"context"
	"database/sql"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const EventClientRepoDeleteBinding = "BINDING_REPO_DELETE"

// DeleteBinding removes only the exact relationship on the caller-owned DB.
// SQLite commits this single statement before a successful result is returned.
func (r *Repository) DeleteBinding(ctx context.Context, nodeID, clientID string) error {
	if ctx == nil || nodeID == "" || clientID == "" {
		return derrors.New(derrors.CodeInvalid, "binding delete input is invalid")
	}
	if r == nil || r.db == nil {
		return derrors.New(derrors.CodeUnavailable, "binding repository is unavailable")
	}
	result, err := r.db.ExecContext(ctx, `DELETE FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, nodeID, clientID)
	if err != nil {
		return derrors.Wrap(err, derrors.CodeInternal, "binding delete failed")
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return derrors.Wrap(err, derrors.CodeInternal, "binding delete result failed")
	}
	if rows == 0 {
		return derrors.Wrap(sql.ErrNoRows, derrors.CodeNotFound, "binding was not found")
	}
	slog.DebugContext(ctx, EventClientRepoDeleteBinding, "node_id", nodeID, "client_id", clientID)
	return nil
}
