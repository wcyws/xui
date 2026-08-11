// Package drafts provides the PM17 Node Draft persistence seam.
package drafts

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	draft "github.com/wcyws/xui/internal/controller/drafts"
)

const (
	// EventDraftRepoGetOrCreate identifies the GetOrCreate repository operation
	// in diagnostics. Only opaque identifiers are emitted.
	EventDraftRepoGetOrCreate = "DRAFT_REPO_GET_OR_CREATE"
	// CodeDraftRepoGetOrCreateFailed identifies transaction and persistence
	// failures while getting or creating a draft.
	CodeDraftRepoGetOrCreateFailed derrors.Code = "drafts.repo_get_or_create_failed"
	operationGetOrCreate                       = "storedrafts.Repository.GetOrCreate"

	// EventDraftRepoSave identifies the Save repository operation in
	// diagnostics. Only opaque identifiers are emitted; Payload is never logged.
	EventDraftRepoSave = "DRAFT_REPO_SAVE"
	// CodeDraftRepoSaveFailed identifies transaction and persistence failures
	// while saving a draft.
	CodeDraftRepoSaveFailed derrors.Code = "drafts.repo_save_failed"
	operationSave                       = "storedrafts.Repository.Save"
)

const (
	selectDraftSQL = `
SELECT node_id, payload, created_at, updated_at
FROM node_drafts
WHERE node_id = ?`
	insertDraftSQL = `
INSERT INTO node_drafts
    (node_id, payload, created_at, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(node_id) DO NOTHING`
	updateDraftSQL = `
UPDATE node_drafts
SET payload = ?, updated_at = ?
WHERE node_id = ?`
)

// defaultDraftPayload is the opaque JSON written when GetOrCreate creates a new
// row. It is intentionally a fresh []byte per call.
var defaultDraftPayload = []byte("{}")

// TxRunner is the PM00 transaction seam consumed by a domain repository.
// Implementations own begin/commit/rollback policy; the repository owns only
// its single SQL callback.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// Repository binds caller-owned Controller DB and transaction runner. It does
// not open, migrate, health-check, or close the database.
type Repository struct {
	db *sql.DB
	tx TxRunner
}

// NewRepository binds db and tx. Production callers pass the same db to
// core.NewTransactor and this constructor explicitly.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

// GetOrCreate returns the existing draft for nodeID, or inserts a fresh default
// row when none exists. It calls the injected transaction runner exactly once
// for valid input: the callback SELECTs first, and on a miss INSERTs a default
// row. Existing rows are returned with their original timestamps unchanged.
func (r *Repository) GetOrCreate(ctx context.Context, nodeID string) (draft.Draft, error) {
	if ctx == nil {
		return draft.Draft{}, invalidGetOrCreateError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Draft{}, failedGetOrCreateError(nodeID, "context", err)
	}
	if err := validateDraftID(nodeID); err != nil {
		return draft.Draft{}, invalidGetOrCreateError(nodeID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return draft.Draft{}, unavailableGetOrCreateError(nodeID, nil)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity on the create path.
	now := time.Now().UTC()

	var result draft.Draft
	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "transaction"
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "query"
		var (
			gotNodeID    string
			gotPayload   []byte
			createdAtRaw string
			updatedAtRaw string
		)
		scanErr := tx.QueryRowContext(ctx, selectDraftSQL, nodeID).Scan(&gotNodeID, &gotPayload, &createdAtRaw, &updatedAtRaw)
		if scanErr == nil {
			parsedCreated, perr := time.Parse(time.RFC3339Nano, createdAtRaw)
			if perr != nil {
				callbackErr = perr
				return perr
			}
			parsedUpdated, perr := time.Parse(time.RFC3339Nano, updatedAtRaw)
			if perr != nil {
				callbackErr = perr
				return perr
			}
			result = draft.Draft{
				NodeID:    gotNodeID,
				Payload:   gotPayload,
				CreatedAt: parsedCreated.UTC(),
				UpdatedAt: parsedUpdated.UTC(),
			}
			callbackCompleted = true
			return nil
		}
		if !errors.Is(scanErr, sql.ErrNoRows) {
			callbackErr = scanErr
			return scanErr
		}

		callbackPhase = "insert"
		payload := append([]byte(nil), defaultDraftPayload...)
		res, execErr := tx.ExecContext(
			ctx,
			insertDraftSQL,
			nodeID,
			payload,
			now.Format(time.RFC3339Nano),
			now.Format(time.RFC3339Nano),
		)
		if execErr != nil {
			callbackErr = execErr
			return execErr
		}
		rows, rowsErr := res.RowsAffected()
		if rowsErr != nil {
			callbackErr = rowsErr
			return rowsErr
		}
		if rows == 0 {
			callbackErr = errDraftConflict
			return errDraftConflict
		}
		result = draft.Draft{
			NodeID:    nodeID,
			Payload:   payload,
			CreatedAt: now,
			UpdatedAt: now,
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errDraftConflict) {
			return draft.Draft{}, conflictGetOrCreateError(nodeID, err)
		}
		return draft.Draft{}, failedGetOrCreateError(nodeID, getOrCreateFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return draft.Draft{}, failedGetOrCreateError(nodeID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventDraftRepoGetOrCreate,
		"op", operationGetOrCreate,
		"phase", "commit",
		"node_id", nodeID,
	)
	return result, nil
}

var errDraftConflict = errors.New("draft node_id concurrently inserted")

func validateDraftID(nodeID string) error {
	if !validDraftText(nodeID) {
		return errors.New("draft node_id is invalid")
	}
	return nil
}

func validDraftText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func diagnosticGetOrCreateError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGetOrCreate).
		WithContext(
			"event", EventDraftRepoGetOrCreate,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidGetOrCreateError(nodeID, phase string) error {
	return diagnosticGetOrCreateError(derrors.CodeInvalid, "draft node_id is invalid", phase, nodeID, nil)
}

func unavailableGetOrCreateError(nodeID string, cause error) error {
	return diagnosticGetOrCreateError(derrors.CodeUnavailable, "draft repository is unavailable", "dependencies", nodeID, cause)
}

func conflictGetOrCreateError(nodeID string, cause error) error {
	return diagnosticGetOrCreateError(derrors.CodeConflict, "draft already exists", "insert", nodeID, cause)
}

func failedGetOrCreateError(nodeID, phase string, cause error) error {
	return diagnosticGetOrCreateError(CodeDraftRepoGetOrCreateFailed, "draft repository get_or_create failed", phase, nodeID, cause)
}

func getOrCreateFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return callbackPhase
}

// Save overwrites the mutable Payload of one existing draft with input.Payload.
// It calls the injected transaction runner exactly once for valid input and
// performs a single parameterized UPDATE in its callback. A row that does not
// exist is reported as NotFound. The repository owns UpdatedAt (captured once
// before the transaction); CreatedAt is preserved from the input and is never
// modified by Save. Payload is opaque JSON and is never emitted to diagnostics.
func (r *Repository) Save(ctx context.Context, input draft.Draft) (draft.Draft, error) {
	if ctx == nil {
		return draft.Draft{}, invalidSaveError(input.NodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Draft{}, failedSaveError(input.NodeID, "context", err)
	}
	if !validDraftText(input.NodeID) || len(input.Payload) == 0 {
		return draft.Draft{}, invalidSaveError(input.NodeID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return draft.Draft{}, unavailableSaveError(input.NodeID, nil)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for the persisted updated_at column and
	// the returned entity. CreatedAt is preserved from the input.
	now := time.Now().UTC()
	payload := append([]byte(nil), input.Payload...)

	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "transaction"
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "update"
		result, execErr := tx.ExecContext(
			ctx,
			updateDraftSQL,
			payload,
			now.Format(time.RFC3339Nano),
			input.NodeID,
		)
		if execErr != nil {
			callbackErr = execErr
			return execErr
		}
		rows, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			callbackErr = rowsErr
			return rowsErr
		}
		if rows == 0 {
			callbackErr = errDraftSaveNotFound
			return errDraftSaveNotFound
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errDraftSaveNotFound) {
			return draft.Draft{}, notFoundSaveError(input.NodeID, err)
		}
		return draft.Draft{}, failedSaveError(input.NodeID, saveFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return draft.Draft{}, failedSaveError(input.NodeID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventDraftRepoSave,
		"op", operationSave,
		"phase", "commit",
		"node_id", input.NodeID,
	)
	return draft.Draft{
		NodeID:    input.NodeID,
		Payload:   payload,
		CreatedAt: input.CreatedAt,
		UpdatedAt: now,
	}, nil
}

// errDraftSaveNotFound is the in-callback sentinel used to disambiguate a
// zero-rows UPDATE (no such node_id) from other transaction failures. It is
// mapped to CodeNotFound after the callback returns.
var errDraftSaveNotFound = errors.New("draft node_id was not found")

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
	return diagnosticSaveError(derrors.CodeInvalid, "draft input is invalid", phase, nodeID, nil)
}

func unavailableSaveError(nodeID string, cause error) error {
	return diagnosticSaveError(derrors.CodeUnavailable, "draft repository is unavailable", "dependencies", nodeID, cause)
}

func notFoundSaveError(nodeID string, cause error) error {
	return diagnosticSaveError(derrors.CodeNotFound, "draft was not found", "update", nodeID, cause)
}

func failedSaveError(nodeID, phase string, cause error) error {
	return diagnosticSaveError(CodeDraftRepoSaveFailed, "draft repository save failed", phase, nodeID, cause)
}

func saveFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return callbackPhase
}
