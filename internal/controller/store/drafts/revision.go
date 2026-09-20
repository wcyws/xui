package drafts

import (
	"bytes"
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
	// EventRevisionRepoCreate identifies the typed immutable revision insert.
	// Its diagnostics contain only the operation, phase, and opaque IDs.
	EventRevisionRepoCreate = "REVISION_REPO_CREATE"
	// CodeRevisionRepoCreateFailed identifies serialization, SQL, and transaction
	// failures while creating a NodeRevision.
	CodeRevisionRepoCreateFailed derrors.Code = "drafts.revision_repo_create_failed"
	operationCreateRevision                   = "storedrafts.Repository.CreateRevision"
)

const insertRevisionSQL = `
INSERT INTO node_revisions
    (revision_id, node_id, frozen, created_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(revision_id) DO NOTHING`

var errRevisionConflict = errors.New("revision ID already exists")

// CreateRevision inserts one complete typed FrozenCompilation under the
// caller-provided revision ID. The repository never generates an ID, rereads
// source or identity state, recompiles, or updates an existing row.
func (r *Repository) CreateRevision(ctx context.Context, input draft.NodeRevision) (draft.NodeRevision, error) {
	nodeID := input.Frozen.Draft.NodeID
	if ctx == nil {
		return draft.NodeRevision{}, invalidCreateRevisionError(input.RevisionID, nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.NodeRevision{}, failedCreateRevisionError(input.RevisionID, nodeID, "context", err)
	}
	if !validRevisionInput(input) {
		return draft.NodeRevision{}, invalidCreateRevisionError(input.RevisionID, nodeID, "entity")
	}
	if r == nil || r.db == nil || r.tx == nil {
		return draft.NodeRevision{}, unavailableCreateRevisionError(input.RevisionID, nodeID)
	}

	encodedFrozen, err := json.Marshal(input.Frozen)
	if err != nil {
		return draft.NodeRevision{}, failedCreateRevisionError(
			input.RevisionID,
			nodeID,
			"encode",
			newSafeSaveCause("revision frozen value encoding failed", err),
		)
	}
	persistedFrozen, err := decodeFrozenCompilation(encodedFrozen)
	if err != nil {
		return draft.NodeRevision{}, failedCreateRevisionError(
			input.RevisionID,
			nodeID,
			"encode",
			newSafeSaveCause("revision frozen value decoding failed", err),
		)
	}

	now := time.Now().UTC()
	createdAtRaw := now.Format(time.RFC3339Nano)
	created := draft.NodeRevision{
		RevisionID: input.RevisionID,
		Frozen:     persistedFrozen,
		CreatedAt:  now,
	}

	phase := "transaction"
	err = r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		phase = "insert"
		result, err := tx.ExecContext(
			ctx,
			insertRevisionSQL,
			input.RevisionID,
			nodeID,
			string(encodedFrozen),
			createdAtRaw,
		)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return errRevisionConflict
		}

		phase = "commit"
		return nil
	})
	if err != nil {
		if errors.Is(err, errRevisionConflict) {
			return draft.NodeRevision{}, conflictCreateRevisionError(input.RevisionID, nodeID, err)
		}
		return draft.NodeRevision{}, failedCreateRevisionError(
			input.RevisionID,
			nodeID,
			phase,
			err,
		)
	}

	slog.DebugContext(
		ctx,
		EventRevisionRepoCreate,
		"op", operationCreateRevision,
		"phase", "commit",
		"revision_id", input.RevisionID,
		"node_id", nodeID,
	)
	return created, nil
}

func validRevisionInput(input draft.NodeRevision) bool {
	return validNodeID(input.RevisionID) &&
		validNodeID(input.Frozen.Draft.NodeID) &&
		input.Frozen.Draft.Version > 0 &&
		input.Frozen.Compiled.NodeID == input.Frozen.Draft.NodeID
}

func decodeFrozenCompilation(raw []byte) (draft.FrozenCompilation, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var frozen draft.FrozenCompilation
	if err := decoder.Decode(&frozen); err != nil {
		return draft.FrozenCompilation{}, err
	}
	return frozen, nil
}

func diagnosticCreateRevisionError(code derrors.Code, message, phase, revisionID, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreateRevision).
		WithContext(
			"event", EventRevisionRepoCreate,
			"phase", phase,
			"revision_id", revisionID,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidCreateRevisionError(revisionID, nodeID, phase string) error {
	return diagnosticCreateRevisionError(derrors.CodeInvalid, "revision input is invalid", phase, revisionID, nodeID, nil)
}

func unavailableCreateRevisionError(revisionID, nodeID string) error {
	return diagnosticCreateRevisionError(derrors.CodeUnavailable, "revision repository is unavailable", "dependencies", revisionID, nodeID, nil)
}

func conflictCreateRevisionError(revisionID, nodeID string, cause error) error {
	return diagnosticCreateRevisionError(derrors.CodeConflict, "revision already exists", "insert", revisionID, nodeID, cause)
}

func failedCreateRevisionError(revisionID, nodeID, phase string, cause error) error {
	return diagnosticCreateRevisionError(CodeRevisionRepoCreateFailed, "revision repository create failed", phase, revisionID, nodeID, cause)
}
