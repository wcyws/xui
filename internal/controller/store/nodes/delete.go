package nodes

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventNodeRepoDelete identifies the Node Delete repository operation in
	// diagnostics. It carries no node material beyond the opaque ID context.
	EventNodeRepoDelete = "NODE_REPO_DELETE"
	// CodeNodeRepoDeleteFailed identifies transaction and persistence failures
	// while deleting a Node.
	CodeNodeRepoDeleteFailed derrors.Code = "nodes.repo_delete_failed"
	operationDelete                       = "storenodes.Repository.Delete"
)

const deleteNodeSQL = `
DELETE FROM nodes
WHERE id = ?`

// Delete removes one Node from the caller-owned database. It uses the
// injected transaction runner exactly once for valid input and performs one
// parameterized DELETE in its callback.
func (r *Repository) Delete(ctx context.Context, nodeID string) error {
	if ctx == nil {
		return invalidDeleteError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedDeleteError(nodeID, "context", err)
	}
	if !validNodeText(nodeID) {
		return invalidDeleteError(nodeID, "node_id")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableDeleteError(nodeID)
	}

	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "callback"
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "exec"
		result, err := tx.ExecContext(ctx, deleteNodeSQL, nodeID)
		if err != nil {
			callbackErr = err
			return err
		}
		callbackPhase = "rows_affected"
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = sql.ErrNoRows
			return sql.ErrNoRows
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if callbackEntered && errors.Is(callbackErr, sql.ErrNoRows) && errors.Is(err, sql.ErrNoRows) {
			return notFoundDeleteError(nodeID, err)
		}
		return failedDeleteError(nodeID, nodeDeleteFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedDeleteError(nodeID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		"node repository delete",
		"event", EventNodeRepoDelete,
		"op", operationDelete,
		"phase", "commit",
		"node_id", nodeID,
	)
	return nil
}

func nodeDeleteFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return "callback"
}

func diagnosticDeleteError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationDelete).
		WithContext(
			"event", EventNodeRepoDelete,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidDeleteError(nodeID, phase string) error {
	return diagnosticDeleteError(derrors.CodeInvalid, "node delete input is invalid", phase, nodeID, nil)
}

func unavailableDeleteError(nodeID string) error {
	return diagnosticDeleteError(derrors.CodeUnavailable, "node repository is unavailable", "dependencies", nodeID, nil)
}

func notFoundDeleteError(nodeID string, cause error) error {
	return diagnosticDeleteError(derrors.CodeNotFound, "node was not found", "delete", nodeID, cause)
}

func failedDeleteError(nodeID, phase string, cause error) error {
	return diagnosticDeleteError(CodeNodeRepoDeleteFailed, "node repository delete failed", phase, nodeID, cause)
}
