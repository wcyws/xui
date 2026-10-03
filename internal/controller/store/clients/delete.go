package clients

import (
	"context"
	"database/sql"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const EventClientRepoDelete = "CLIENT_REPO_DELETE"
const CodeClientRepoDeleteFailed derrors.Code = "clients.repo_delete_failed"

// Delete uses the injected transaction owner for both identity and all bindings.
func (r *Repository) Delete(ctx context.Context, clientID string) error {
	if ctx == nil || !validClientText(clientID) {
		return deleteError(derrors.CodeInvalid, "client delete input is invalid", clientID, nil)
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return deleteError(derrors.CodeUnavailable, "client repository is unavailable", clientID, nil)
	}
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error { return r.DeleteTx(ctx, tx, clientID) })
	if err != nil {
		return derrors.Wrap(err, CodeClientRepoDeleteFailed, "client repository delete failed")
	}
	return nil
}

// DeleteTx uses only the supplied transaction; its caller owns rollback/commit.
func (r *Repository) DeleteTx(ctx context.Context, tx *sql.Tx, clientID string) error {
	if ctx == nil || !validClientText(clientID) {
		return deleteError(derrors.CodeInvalid, "client delete input is invalid", clientID, nil)
	}
	if tx == nil {
		return deleteError(derrors.CodeUnavailable, "client repository is unavailable", clientID, nil)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM node_client_bindings WHERE client_id = ?`, clientID); err != nil {
		return deleteError(CodeClientRepoDeleteFailed, "client binding deletion failed", clientID, err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM clients WHERE id = ?`, clientID)
	if err != nil {
		return deleteError(CodeClientRepoDeleteFailed, "client identity deletion failed", clientID, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return deleteError(CodeClientRepoDeleteFailed, "client identity deletion failed", clientID, err)
	}
	if count == 0 {
		return deleteError(derrors.CodeNotFound, "client was not found", clientID, sql.ErrNoRows)
	}
	slog.DebugContext(ctx, EventClientRepoDelete, "client_id", clientID)
	return nil
}

func deleteError(code derrors.Code, message, clientID string, cause error) error {
	return derrors.New(code, message).WithOp("storeclients.Repository.Delete").WithContext("event", EventClientRepoDelete, "client_id", clientID).WithWrap(cause)
}
