package drafts

import (
	"context"
	"errors"
	"log/slog"
	"sort"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	draft "github.com/wcyws/xui/internal/controller/drafts"
)

const (
	EventRevisionRepoList                   = "REVISION_REPO_LIST"
	CodeRevisionRepoListFailed derrors.Code = "drafts.revision_repo_list_failed"
	operationListRevisions                  = "storedrafts.Repository.ListRevisions"
)

// ListRevisions reads immutable history without a transaction runner or writes.
func (r *Repository) ListRevisions(ctx context.Context, nodeID string) ([]draft.NodeRevision, error) {
	if ctx == nil || !validNodeID(nodeID) {
		return nil, listRevisionsError(derrors.CodeInvalid, "revision list input is invalid", "entity", nodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListRevisionsError(nodeID, "context", err)
	}
	if r == nil || r.db == nil {
		return nil, listRevisionsError(derrors.CodeUnavailable, "revision repository is unavailable", "dependencies", nodeID, nil)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT revision_id, node_id, frozen, created_at FROM node_revisions WHERE node_id = ?`, nodeID)
	if err != nil {
		return nil, failedListRevisionsError(nodeID, "query", err)
	}
	defer rows.Close()
	revisions := make([]draft.NodeRevision, 0)
	for rows.Next() {
		var id, persistedNode, raw, createdAtRaw string
		if err := rows.Scan(&id, &persistedNode, &raw, &createdAtRaw); err != nil {
			return nil, failedListRevisionsError(nodeID, "scan", err)
		}
		frozen, err := decodeFrozenCompilation([]byte(raw))
		if err != nil {
			return nil, failedListRevisionsError(nodeID, "frozen", newSafeSaveCause("revision frozen value decoding failed", err))
		}
		if persistedNode != nodeID || persistedNode != frozen.Draft.NodeID || persistedNode != frozen.Compiled.NodeID {
			return nil, failedListRevisionsError(nodeID, "node", errors.New("persisted revision node IDs disagree"))
		}
		createdAt, err := parseDraftTime(createdAtRaw)
		if err != nil {
			return nil, failedListRevisionsError(nodeID, "created_at", newSafeSaveCause("revision timestamp decoding failed", err))
		}
		revisions = append(revisions, draft.NodeRevision{RevisionID: id, Frozen: frozen, CreatedAt: createdAt})
	}
	if err := rows.Err(); err != nil {
		return nil, failedListRevisionsError(nodeID, "rows", err)
	}
	sort.Slice(revisions, func(i, j int) bool {
		if revisions[i].CreatedAt.Equal(revisions[j].CreatedAt) {
			return revisions[i].RevisionID < revisions[j].RevisionID
		}
		return revisions[i].CreatedAt.After(revisions[j].CreatedAt)
	})
	slog.DebugContext(ctx, EventRevisionRepoList, "op", operationListRevisions, "node_id", nodeID)
	return revisions, nil
}

func listRevisionsError(code derrors.Code, message, phase, nodeID string, cause error) error {
	return derrors.New(code, message).WithOp(operationListRevisions).
		WithContext("event", EventRevisionRepoList, "phase", phase, "node_id", nodeID).WithWrap(cause)
}
func failedListRevisionsError(nodeID, phase string, cause error) error {
	return listRevisionsError(CodeRevisionRepoListFailed, "revision repository list failed", phase, nodeID, cause)
}
