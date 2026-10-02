package drafts

import (
	"context"
	"database/sql"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// SetAppliedRevision records a confirmed deployment without changing any
// editable Draft field or timestamp. The revision must belong to this Node.
func (r *Repository) SetAppliedRevision(ctx context.Context, nodeID, revisionID string) error {
	if !validNodeID(nodeID) || !validNodeID(revisionID) {
		return derrors.New(derrors.CodeInvalid, "applied revision identity is invalid")
	}
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		var revisionNode string
		if err := tx.QueryRowContext(ctx, `SELECT node_id FROM node_revisions WHERE revision_id = ?`, revisionID).Scan(&revisionNode); err != nil {
			if err == sql.ErrNoRows {
				return derrors.New(derrors.CodeNotFound, "revision was not found").WithWrap(err)
			}
			return err
		}
		if revisionNode != nodeID {
			return derrors.New(derrors.CodeInvalid, "revision belongs to another Node")
		}
		result, err := tx.ExecContext(ctx, `UPDATE node_drafts SET last_applied_revision = ? WHERE node_id = ?`, revisionID, nodeID)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err == nil && rows == 0 {
			return derrors.New(derrors.CodeNotFound, "draft was not found")
		}
		return err
	})
	if err != nil {
		return err
	}
	slog.DebugContext(ctx, "REVISION_REPO_SET_APPLIED", "node_id", nodeID, "revision_id", revisionID)
	return nil
}
