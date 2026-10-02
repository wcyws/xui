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
	// EventDraftRepoGet identifies the transaction-bound Draft read.
	EventDraftRepoGet = "DRAFT_REPO_GET"
	// CodeDraftRepoGetFailed identifies query, document, and timestamp failures
	// while reading a Draft from a caller-owned transaction.
	CodeDraftRepoGetFailed derrors.Code = "drafts.repo_get_failed"
	operationGet                        = "storedrafts.Repository.GetTx"
)

// GetTx reads one persisted Draft using only the caller-owned transaction. It
// does not require the repository database or transaction runner and does not
// begin, commit, roll back, or write anything.
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, nodeID string) (draft.Draft, error) {
	if ctx == nil {
		return draft.Draft{}, invalidGetError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Draft{}, failedGetError(nodeID, "context", err)
	}
	if !validNodeID(nodeID) {
		return draft.Draft{}, invalidGetError(nodeID, "entity")
	}
	if tx == nil {
		return draft.Draft{}, unavailableGetError(nodeID)
	}

	var (
		gotNodeID           string
		gotVersion          int64
		gotDocument         string
		createdAtRaw        string
		updatedAtRaw        string
		lastAppliedRevision string
	)
	if err := tx.QueryRowContext(ctx, selectDraftSQL, nodeID).Scan(
		&gotNodeID,
		&gotVersion,
		&gotDocument,
		&createdAtRaw,
		&updatedAtRaw,
		&lastAppliedRevision,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return draft.Draft{}, notFoundGetError(nodeID, err)
		}
		return draft.Draft{}, failedGetError(nodeID, "query", err)
	}

	document, err := decodeDocument(gotDocument)
	if err != nil {
		return draft.Draft{}, failedGetError(nodeID, "document", err)
	}
	createdAt, err := parseDraftTime(createdAtRaw)
	if err != nil {
		return draft.Draft{}, failedGetError(nodeID, "created_at", err)
	}
	updatedAt, err := parseDraftTime(updatedAtRaw)
	if err != nil {
		return draft.Draft{}, failedGetError(nodeID, "updated_at", err)
	}

	result := draft.Draft{
		LastAppliedRevision: lastAppliedRevision,
		NodeID:              gotNodeID,
		Version:             gotVersion,
		Document:            document,
		CreatedAt:           createdAt,
		UpdatedAt:           updatedAt,
	}
	slog.DebugContext(
		ctx,
		EventDraftRepoGet,
		"op", operationGet,
		"phase", "read",
		"node_id", nodeID,
	)
	return result, nil
}

func diagnosticGetError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventDraftRepoGet,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidGetError(nodeID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "draft get input is invalid", phase, nodeID, nil)
}

func unavailableGetError(nodeID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "draft repository is unavailable", "dependencies", nodeID, nil)
}

func notFoundGetError(nodeID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "draft was not found", "lookup", nodeID, cause)
}

func failedGetError(nodeID, phase string, cause error) error {
	return diagnosticGetError(CodeDraftRepoGetFailed, "draft repository get failed", phase, nodeID, cause)
}
