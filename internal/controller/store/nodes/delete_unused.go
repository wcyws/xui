package nodes

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const operationDeleteUnused = "storenodes.Repository.DeleteUnused"

const nodeInUseSQL = `SELECT
    EXISTS (SELECT 1 FROM node_drafts WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_revisions WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_client_bindings WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_ssh_host_keys WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_snapshots WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_quota_policies WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM client_contribution_watermarks WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM tasks WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_observations WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM node_traffic_history WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM hostnames WHERE node_id = ?) OR
    EXISTS (SELECT 1 FROM certificate_profiles WHERE node_id = ?)`

// DeleteUnused removes only an existing Node with no row in its twelve
// persistent consumers. Existence, guards and DELETE share the original TxRunner.
// The general Delete entry point and SQLite cascade rules remain unchanged.
func (r *Repository) DeleteUnused(ctx context.Context, nodeID string) error {
	if ctx == nil || !validNodeText(nodeID) {
		return unusedDeleteError(derrors.CodeInvalid, "node delete input is invalid", nodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return unusedDeleteError(CodeNodeRepoDeleteFailed, "node repository delete failed", nodeID, err)
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unusedDeleteError(derrors.CodeUnavailable, "node repository is unavailable", nodeID, nil)
	}
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		if tx == nil {
			return errors.New("transaction callback received nil transaction")
		}
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM nodes WHERE id = ?`, nodeID).Scan(&exists); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return unusedDeleteError(derrors.CodeNotFound, "node was not found", nodeID, err)
			}
			return err
		}
		var inUse bool
		if err := tx.QueryRowContext(ctx, nodeInUseSQL, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID, nodeID).Scan(&inUse); err != nil {
			return err
		}
		if inUse {
			return unusedDeleteError(derrors.CodeConflict, "node is in use", nodeID, nil)
		}
		_, err := tx.ExecContext(ctx, deleteNodeSQL, nodeID)
		return err
	})
	if err != nil {
		if errors.Is(err, derrors.ErrNotFound) || errors.Is(err, derrors.ErrConflict) {
			return err
		}
		return unusedDeleteError(CodeNodeRepoDeleteFailed, "node repository delete failed", nodeID, err)
	}
	slog.DebugContext(ctx, EventNodeRepoDelete, "op", operationDeleteUnused, "phase", "commit", "node_id", nodeID)
	return nil
}

func unusedDeleteError(code derrors.Code, message, nodeID string, cause error) error {
	return derrors.New(code, message).WithOp(operationDeleteUnused).
		WithContext("event", EventNodeRepoDelete, "node_id", nodeID).WithWrap(cause)
}
