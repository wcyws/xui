package drafts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	draft "github.com/wcyws/xui/internal/controller/drafts"
)

const (
	// EventDraftRepoSave identifies the Draft save repository event. Its
	// context contains only the operation, phase, and opaque Node ID.
	EventDraftRepoSave = "DRAFT_REPO_SAVE"
	// CodeDraftRepoSaveFailed identifies SQL, document, timestamp, context, and
	// transaction failures while saving a Draft.
	CodeDraftRepoSaveFailed derrors.Code = "drafts.repo_save_failed"
	operationSave                        = "storedrafts.Repository.Save"
)

const updateDraftSQL = `
UPDATE node_drafts
SET draft_version = ?, document = ?, updated_at = ?
WHERE node_id = ?`

// Save persists the caller's typed Draft version and Document on one existing
// row, then reads the stored row back before the transaction commits. It does
// not create missing rows or use caller timestamps.
func (r *Repository) Save(ctx context.Context, input draft.Draft) (draft.Draft, error) {
	if ctx == nil {
		return draft.Draft{}, invalidSaveError(input.NodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "context", err)
	}
	if !validNodeID(input.NodeID) {
		return draft.Draft{}, invalidSaveError(input.NodeID, "entity")
	}
	if r == nil || r.db == nil || r.tx == nil {
		return draft.Draft{}, unavailableSaveError(input.NodeID)
	}

	encodedDocument, err := json.Marshal(input.Document)
	if err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "document", newSafeSaveCause("draft document encoding failed", err))
	}
	if _, err := decodeDocument(string(encodedDocument)); err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "document", newSafeSaveCause("draft document structure is invalid", err))
	}

	updatedAt := time.Now().UTC()
	var result draft.Draft
	phase := "transaction"
	err = r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		var err error
		result, err = writeDraft(ctx, tx, input, encodedDocument, updatedAt, &phase)
		return err
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return draft.Draft{}, notFoundSaveError(input.NodeID, err)
		}
		return draft.Draft{}, failedSaveError(input.NodeID, phase, err)
	}

	slog.DebugContext(
		ctx,
		EventDraftRepoSave,
		"op", operationSave,
		"phase", "commit",
		"node_id", input.NodeID,
	)
	return result, nil
}

func diagnosticSaveError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationSave).
		WithContext(
			"event", EventDraftRepoSave,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidSaveError(nodeID, phase string) error {
	return diagnosticSaveError(derrors.CodeInvalid, "draft save input is invalid", phase, nodeID, nil)
}

func unavailableSaveError(nodeID string) error {
	return diagnosticSaveError(derrors.CodeUnavailable, "draft repository is unavailable", "dependencies", nodeID, nil)
}

func notFoundSaveError(nodeID string, cause error) error {
	return diagnosticSaveError(derrors.CodeNotFound, "draft was not found", "update", nodeID, cause)
}

func failedSaveError(nodeID, phase string, cause error) error {
	return diagnosticSaveError(CodeDraftRepoSaveFailed, "draft repository save failed", phase, nodeID, cause)
}

// safeSaveCause retains errors.Is/errors.As access to a serialization cause
// without copying a custom marshaler's document text into diagnostics.
type safeSaveCause struct {
	message string
	cause   error
}

func newSafeSaveCause(message string, cause error) error {
	return &safeSaveCause{message: message, cause: cause}
}

func (e *safeSaveCause) Error() string { return e.message }

func (e *safeSaveCause) Unwrap() error { return e.cause }

// SaveTx saves and reads back through the supplied transaction; its caller owns commit/rollback.
func (r *Repository) SaveTx(ctx context.Context, tx *sql.Tx, input draft.Draft) (draft.Draft, error) {
	if ctx == nil {
		return draft.Draft{}, invalidSaveError(input.NodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "context", err)
	}
	if !validNodeID(input.NodeID) {
		return draft.Draft{}, invalidSaveError(input.NodeID, "entity")
	}
	if r == nil || tx == nil {
		return draft.Draft{}, unavailableSaveError(input.NodeID)
	}

	encodedDocument, err := json.Marshal(input.Document)
	if err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "document", newSafeSaveCause("draft document encoding failed", err))
	}
	if _, err := decodeDocument(string(encodedDocument)); err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "document", newSafeSaveCause("draft document structure is invalid", err))
	}

	phase := "update"
	saved, err := writeDraft(ctx, tx, input, encodedDocument, time.Now().UTC(), &phase)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return draft.Draft{}, notFoundSaveError(input.NodeID, err)
		}
		return draft.Draft{}, failedSaveError(input.NodeID, phase, err)
	}
	return saved, nil
}

func writeDraft(ctx context.Context, tx *sql.Tx, input draft.Draft, encodedDocument []byte, updatedAt time.Time, phase *string) (draft.Draft, error) {
	*phase = "update"
	updateResult, err := tx.ExecContext(
		ctx,
		updateDraftSQL,
		input.Version,
		string(encodedDocument),
		updatedAt.Format(time.RFC3339Nano),
		input.NodeID,
	)
	if err != nil {
		return draft.Draft{}, err
	}
	rows, err := updateResult.RowsAffected()
	if err != nil {
		return draft.Draft{}, err
	}
	if rows == 0 {
		return draft.Draft{}, sql.ErrNoRows
	}

	var (
		gotNodeID           string
		gotVersion          int64
		gotDocument         string
		createdAtRaw        string
		updatedAtRaw        string
		lastAppliedRevision string
	)
	if err := tx.QueryRowContext(ctx, selectDraftSQL, input.NodeID).Scan(
		&gotNodeID,
		&gotVersion,
		&gotDocument,
		&createdAtRaw,
		&updatedAtRaw,
		&lastAppliedRevision,
	); err != nil {
		return draft.Draft{}, err
	}

	*phase = "document"
	decodedDocument, err := decodeDocument(gotDocument)
	if err != nil {
		return draft.Draft{}, err
	}

	*phase = "time"
	createdAt, err := parseDraftTime(createdAtRaw)
	if err != nil {
		return draft.Draft{}, err
	}
	persistedUpdatedAt, err := parseDraftTime(updatedAtRaw)
	if err != nil {
		return draft.Draft{}, err
	}

	result := draft.Draft{
		LastAppliedRevision: lastAppliedRevision,
		NodeID:              gotNodeID,
		Version:             gotVersion,
		Document:            decodedDocument,
		CreatedAt:           createdAt,
		UpdatedAt:           persistedUpdatedAt,
	}
	*phase = "commit"
	return result, nil
}
