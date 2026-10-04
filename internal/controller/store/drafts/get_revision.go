package drafts

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	draft "github.com/wcyws/xui/internal/controller/drafts"
)

const (
	EventRevisionRepoGet                   = "REVISION_REPO_GET"
	CodeRevisionRepoGetFailed derrors.Code = "drafts.revision_repo_get_failed"
	operationGetRevision                   = "storedrafts.Repository.GetRevision"
)

// GetRevision reads the original immutable carrier from the caller-owned DB.
// No transaction runner, current identity reads, compilation, or writes occur.
func (r *Repository) GetRevision(ctx context.Context, revisionID string) (draft.NodeRevision, error) {
	if ctx == nil {
		return draft.NodeRevision{}, getRevisionError(derrors.CodeInvalid, "revision input is invalid", "context", revisionID, "", nil)
	}
	if err := ctx.Err(); err != nil {
		return draft.NodeRevision{}, failedGetRevisionError(revisionID, "", "context", err)
	}
	if !validNodeID(revisionID) {
		return draft.NodeRevision{}, getRevisionError(derrors.CodeInvalid, "revision input is invalid", "entity", revisionID, "", nil)
	}
	if r == nil || r.db == nil {
		return draft.NodeRevision{}, getRevisionError(derrors.CodeUnavailable, "revision repository is unavailable", "dependencies", revisionID, "", nil)
	}
	var id, nodeID, raw, createdAtRaw string
	err := r.db.QueryRowContext(ctx, `SELECT revision_id, node_id, frozen, created_at FROM node_revisions WHERE revision_id = ?`, revisionID).
		Scan(&id, &nodeID, &raw, &createdAtRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return draft.NodeRevision{}, getRevisionError(derrors.CodeNotFound, "revision was not found", "lookup", revisionID, "", err)
	}
	if err != nil {
		return draft.NodeRevision{}, failedGetRevisionError(revisionID, "", "query", err)
	}
	frozen, err := decodeFrozenCompilation([]byte(raw))
	if err != nil {
		return draft.NodeRevision{}, failedGetRevisionError(revisionID, nodeID, "frozen", newSafeSaveCause("revision frozen value decoding failed", err))
	}
	if nodeID != frozen.Draft.NodeID || nodeID != frozen.Compiled.NodeID {
		return draft.NodeRevision{}, failedGetRevisionError(revisionID, nodeID, "node", errors.New("persisted revision node IDs disagree"))
	}
	createdAt, err := parseDraftTime(createdAtRaw)
	if err != nil {
		return draft.NodeRevision{}, failedGetRevisionError(revisionID, nodeID, "created_at", newSafeSaveCause("revision timestamp decoding failed", err))
	}
	slog.DebugContext(ctx, EventRevisionRepoGet, "op", operationGetRevision, "phase", "read", "revision_id", revisionID, "node_id", nodeID)
	return draft.NodeRevision{RevisionID: id, Frozen: frozen, CreatedAt: createdAt}, nil
}

func getRevisionError(code derrors.Code, message, phase, revisionID, nodeID string, cause error) error {
	return derrors.New(code, message).WithOp(operationGetRevision).
		WithContext("event", EventRevisionRepoGet, "phase", phase, "revision_id", revisionID, "node_id", nodeID).WithWrap(cause)
}

func failedGetRevisionError(revisionID, nodeID, phase string, cause error) error {
	return getRevisionError(CodeRevisionRepoGetFailed, "revision repository get failed", phase, revisionID, nodeID, cause)
}
