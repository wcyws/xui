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
	operationGetOrCreate                        = "storedrafts.Repository.GetOrCreate"

	// EventDraftRepoSave identifies the Save repository operation in
	// diagnostics. Only opaque identifiers are emitted; Payload is never logged.
	EventDraftRepoSave = "DRAFT_REPO_SAVE"
	// CodeDraftRepoSaveFailed identifies transaction and persistence failures
	// while saving a draft.
	CodeDraftRepoSaveFailed derrors.Code = "drafts.repo_save_failed"
	operationSave                        = "storedrafts.Repository.Save"
)

const (
	selectDraftSQL = `
SELECT node_id, payload, created_at, updated_at, last_applied_revision_id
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
			appliedNull  sql.NullString
		)
		scanErr := tx.QueryRowContext(ctx, selectDraftSQL, nodeID).Scan(&gotNodeID, &gotPayload, &createdAtRaw, &updatedAtRaw, &appliedNull)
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
			applied := ""
			if appliedNull.Valid {
				applied = appliedNull.String
			}
			result = draft.Draft{
				NodeID:                gotNodeID,
				Payload:               gotPayload,
				CreatedAt:             parsedCreated.UTC(),
				UpdatedAt:             parsedUpdated.UTC(),
				LastAppliedRevisionID: applied,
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
			NodeID:                nodeID,
			Payload:               payload,
			CreatedAt:             now,
			UpdatedAt:             now,
			LastAppliedRevisionID: "",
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

const (
	// EventRevisionRepoCreate identifies the CreateRevision repository operation
	// in diagnostics. Only opaque identifiers are emitted; Payload is never
	// logged.
	EventRevisionRepoCreate = "REVISION_REPO_CREATE"
	// CodeRevisionRepoCreateFailed identifies transaction and persistence
	// failures while creating a revision.
	CodeRevisionRepoCreateFailed derrors.Code = "drafts.revision_repo_create_failed"
	operationRevisionCreate                   = "storedrafts.Repository.CreateRevision"
)

const insertRevisionSQL = `
INSERT INTO node_revisions
    (revision_id, node_id, revision_number, payload, created_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(revision_id) DO NOTHING`

// CreateRevision inserts one immutable Node Draft revision. It calls the
// injected transaction runner exactly once for valid input and performs a
// single parameterized no-op-on-conflict INSERT in its callback. A duplicate
// revision_id is reported as Conflict (RowsAffected == 0). A duplicate
// (node_id, revision_number) pair violates the composite UNIQUE constraint and
// surfaces as an INSERT exec error, classified as a stable failed/insert
// failure rather than Conflict. The repository owns CreatedAt (captured once
// before the transaction); Payload is opaque JSON and is never emitted to
// diagnostics.
func (r *Repository) CreateRevision(ctx context.Context, input draft.Revision) (draft.Revision, error) {
	if ctx == nil {
		return draft.Revision{}, invalidRevisionCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Revision{}, failedRevisionCreateError(input, "context", err)
	}
	if err := validateRevision(input); err != nil {
		return draft.Revision{}, invalidRevisionCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return draft.Revision{}, unavailableRevisionCreateError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both the persisted column and the
	// returned entity. Caller-provided timestamps are never trusted.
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

		callbackPhase = "insert"
		result, execErr := tx.ExecContext(
			ctx,
			insertRevisionSQL,
			input.RevisionID,
			input.NodeID,
			input.RevisionNumber,
			payload,
			now.Format(time.RFC3339Nano),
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
			callbackErr = errRevisionIDConflict
			return errRevisionIDConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errRevisionIDConflict) {
			return draft.Revision{}, conflictRevisionCreateError(input, err)
		}
		return draft.Revision{}, failedRevisionCreateError(input, revisionCreateFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return draft.Revision{}, failedRevisionCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventRevisionRepoCreate,
		"op", operationRevisionCreate,
		"phase", "commit",
		"revision_id", input.RevisionID,
		"node_id", input.NodeID,
	)
	return draft.Revision{
		RevisionID:     input.RevisionID,
		NodeID:         input.NodeID,
		RevisionNumber: input.RevisionNumber,
		Payload:        payload,
		CreatedAt:      now,
	}, nil
}

// errRevisionIDConflict is the in-callback sentinel used to disambiguate a
// zero-rows INSERT (duplicate revision_id, absorbed by ON CONFLICT DO NOTHING)
// from other transaction failures. It is mapped to CodeConflict after the
// callback returns. A (node_id, revision_number) composite UNIQUE violation is
// not absorbed and therefore surfaces as an exec error, not this sentinel.
var errRevisionIDConflict = errors.New("revision ID already exists")

func validateRevision(input draft.Revision) error {
	if !validDraftText(input.RevisionID) || !validDraftText(input.NodeID) {
		return errors.New("revision text is invalid")
	}
	if !validRevisionNumber(input.RevisionNumber) {
		return errors.New("revision number is invalid")
	}
	if len(input.Payload) == 0 {
		return errors.New("revision payload is empty")
	}
	return nil
}

func validRevisionNumber(value int) bool {
	return value > 0
}

func diagnosticRevisionCreateError(code derrors.Code, message, phase string, input draft.Revision, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationRevisionCreate).
		WithContext(
			"event", EventRevisionRepoCreate,
			"phase", phase,
			"revision_id", input.RevisionID,
			"node_id", input.NodeID,
		).
		WithWrap(cause)
}

func invalidRevisionCreateError(input draft.Revision, phase string) error {
	return diagnosticRevisionCreateError(derrors.CodeInvalid, "revision input is invalid", phase, input, nil)
}

func unavailableRevisionCreateError(input draft.Revision) error {
	return diagnosticRevisionCreateError(derrors.CodeUnavailable, "revision repository is unavailable", "dependencies", input, nil)
}

func conflictRevisionCreateError(input draft.Revision, cause error) error {
	return diagnosticRevisionCreateError(derrors.CodeConflict, "revision already exists", "insert", input, cause)
}

func failedRevisionCreateError(input draft.Revision, phase string, cause error) error {
	return diagnosticRevisionCreateError(CodeRevisionRepoCreateFailed, "revision repository create failed", phase, input, cause)
}

func revisionCreateFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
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

const (
	// EventRevisionRepoGet identifies the GetRevision repository operation in
	// diagnostics. Only opaque identifiers are emitted; Payload is never logged.
	EventRevisionRepoGet = "REVISION_REPO_GET"
	// CodeRevisionRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one revision.
	CodeRevisionRepoGetFailed derrors.Code = "drafts.revision_repo_get_failed"
	operationRevisionGet                   = "storedrafts.Repository.GetRevision"
)

const selectRevisionGetSQL = `
SELECT revision_id, node_id, revision_number, payload, created_at
FROM node_revisions
WHERE revision_id = ?`

// GetRevision reads one immutable Node Draft revision by its exact revision_id
// from the caller-owned, already-migrated database. It is read-only and does
// not use the repository transaction seam. A missing revision_id is reported as
// NotFound. Payload is opaque JSON and is never emitted to diagnostics.
func (r *Repository) GetRevision(ctx context.Context, revisionID string) (draft.Revision, error) {
	if ctx == nil {
		return draft.Revision{}, invalidRevisionGetError(revisionID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Revision{}, failedRevisionGetError(revisionID, "context", err)
	}
	if !validDraftText(revisionID) {
		return draft.Revision{}, invalidRevisionGetError(revisionID, "entity")
	}
	if r == nil || r.db == nil {
		return draft.Revision{}, unavailableRevisionGetError(revisionID)
	}

	var (
		got          draft.Revision
		createdAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectRevisionGetSQL, revisionID).Scan(
		&got.RevisionID,
		&got.NodeID,
		&got.RevisionNumber,
		&got.Payload,
		&createdAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return draft.Revision{}, notFoundRevisionGetError(revisionID, err)
		}
		return draft.Revision{}, failedRevisionGetError(revisionID, revisionGetQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return draft.Revision{}, failedRevisionGetError(revisionID, "parse_created_at", err)
	}
	got.CreatedAt = createdAt.UTC()
	return got, nil
}

func revisionGetQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticRevisionGetError(code derrors.Code, message, phase, revisionID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationRevisionGet).
		WithContext(
			"event", EventRevisionRepoGet,
			"phase", phase,
			"revision_id", revisionID,
		).
		WithWrap(cause)
}

func invalidRevisionGetError(revisionID, phase string) error {
	return diagnosticRevisionGetError(derrors.CodeInvalid, "revision get input is invalid", phase, revisionID, nil)
}

func unavailableRevisionGetError(revisionID string) error {
	return diagnosticRevisionGetError(derrors.CodeUnavailable, "revision repository is unavailable", "dependencies", revisionID, nil)
}

func notFoundRevisionGetError(revisionID string, cause error) error {
	return diagnosticRevisionGetError(derrors.CodeNotFound, "revision was not found", "lookup", revisionID, cause)
}

func failedRevisionGetError(revisionID, phase string, cause error) error {
	return diagnosticRevisionGetError(CodeRevisionRepoGetFailed, "revision repository get failed", phase, revisionID, cause)
}

const (
	// EventRevisionRepoList identifies the ListRevisions repository operation in
	// diagnostics. Only opaque identifiers are emitted; Payload is never logged.
	EventRevisionRepoList = "REVISION_REPO_LIST"
	// CodeRevisionRepoListFailed identifies query, scan, iteration, and
	// timestamp parse failures while reading revisions for one node.
	CodeRevisionRepoListFailed derrors.Code = "drafts.revision_repo_list_failed"
	operationRevisionList                   = "storedrafts.Repository.ListRevisions"
)

const selectRevisionListSQL = `
SELECT revision_id, node_id, revision_number, payload, created_at
FROM node_revisions
WHERE node_id = ?
ORDER BY revision_number ASC`

// ListRevisions reads every immutable revision for nodeID in deterministic
// ascending revision_number order from the caller-owned, already-migrated
// database. It is read-only and does not use the repository transaction seam.
// When no revisions exist, it returns a non-nil empty slice. Payload is opaque
// JSON and is never emitted to diagnostics.
func (r *Repository) ListRevisions(ctx context.Context, nodeID string) ([]draft.Revision, error) {
	if ctx == nil {
		return nil, invalidRevisionListError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedRevisionListError(nodeID, "context", err)
	}
	if !validDraftText(nodeID) {
		return nil, invalidRevisionListError(nodeID, "entity")
	}
	if r == nil || r.db == nil {
		return nil, unavailableRevisionListError(nodeID)
	}

	rows, err := r.db.QueryContext(ctx, selectRevisionListSQL, nodeID)
	if err != nil {
		return nil, failedRevisionListError(nodeID, revisionListQueryFailurePhase(err), err)
	}

	// items is intentionally a non-nil empty slice so that callers can
	// distinguish "no rows" from a transport-level error without a nil check.
	items := make([]draft.Revision, 0)
	for rows.Next() {
		var (
			got          draft.Revision
			createdAtRaw string
		)
		if err := rows.Scan(
			&got.RevisionID,
			&got.NodeID,
			&got.RevisionNumber,
			&got.Payload,
			&createdAtRaw,
		); err != nil {
			_ = rows.Close()
			return nil, failedRevisionListError(nodeID, "scan", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedRevisionListError(nodeID, "parse_created_at", err)
		}
		got.CreatedAt = createdAt.UTC()
		items = append(items, got)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedRevisionListError(nodeID, "rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedRevisionListError(nodeID, "rows", err)
	}
	return items, nil
}

func revisionListQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticRevisionListError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationRevisionList).
		WithContext(
			"event", EventRevisionRepoList,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidRevisionListError(nodeID, phase string) error {
	return diagnosticRevisionListError(derrors.CodeInvalid, "revision list input is invalid", phase, nodeID, nil)
}

func unavailableRevisionListError(nodeID string) error {
	return diagnosticRevisionListError(derrors.CodeUnavailable, "revision repository is unavailable", "dependencies", nodeID, nil)
}

func failedRevisionListError(nodeID, phase string, cause error) error {
	return diagnosticRevisionListError(CodeRevisionRepoListFailed, "revision repository list failed", phase, nodeID, cause)
}

const (
	// EventRevisionRepoSetApplied identifies the SetAppliedRevision repository
	// operation in diagnostics. Only opaque identifiers are emitted; Payload is
	// never logged.
	EventRevisionRepoSetApplied = "REVISION_REPO_SET_APPLIED"
	// CodeRevisionRepoSetAppliedFailed identifies transaction and persistence
	// failures while setting the applied revision pointer on a draft.
	CodeRevisionRepoSetAppliedFailed derrors.Code = "drafts.revision_set_applied_failed"
	operationSetApplied                           = "storedrafts.Repository.SetAppliedRevision"
)

const updateDraftAppliedSQL = `
UPDATE node_drafts
SET last_applied_revision_id = ?
WHERE node_id = ?`

// SetAppliedRevision records revisionID as the most recently applied revision
// for nodeID's draft. It calls the injected transaction runner exactly once for
// valid input and performs a single parameterized UPDATE in its callback. A
// node_id that does not exist is reported as NotFound. The repository does not
// validate that revisionID belongs to nodeID (the callee owns that check). Only
// opaque identifiers are emitted to diagnostics; Payload is never logged.
func (r *Repository) SetAppliedRevision(ctx context.Context, nodeID, revisionID string) error {
	if ctx == nil {
		return invalidSetAppliedError(nodeID, revisionID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedSetAppliedError(nodeID, revisionID, "context", err)
	}
	if !validDraftText(nodeID) || !validDraftText(revisionID) {
		return invalidSetAppliedError(nodeID, revisionID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableSetAppliedError(nodeID, revisionID)
	}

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
			updateDraftAppliedSQL,
			revisionID,
			nodeID,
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
			callbackErr = errSetAppliedNotFound
			return errSetAppliedNotFound
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errSetAppliedNotFound) {
			return notFoundSetAppliedError(nodeID, revisionID, err)
		}
		return failedSetAppliedError(nodeID, revisionID, setAppliedFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedSetAppliedError(nodeID, revisionID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventRevisionRepoSetApplied,
		"op", operationSetApplied,
		"phase", "commit",
		"node_id", nodeID,
		"revision_id", revisionID,
	)
	return nil
}

// errSetAppliedNotFound is the in-callback sentinel used to disambiguate a
// zero-rows UPDATE (no such node_id) from other transaction failures. It is
// mapped to CodeNotFound after the callback returns.
var errSetAppliedNotFound = errors.New("draft node_id was not found")

func diagnosticSetAppliedError(code derrors.Code, message, phase, nodeID, revisionID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationSetApplied).
		WithContext(
			"event", EventRevisionRepoSetApplied,
			"phase", phase,
			"node_id", nodeID,
			"revision_id", revisionID,
		).
		WithWrap(cause)
}

func invalidSetAppliedError(nodeID, revisionID, phase string) error {
	return diagnosticSetAppliedError(derrors.CodeInvalid, "set applied revision input is invalid", phase, nodeID, revisionID, nil)
}

func unavailableSetAppliedError(nodeID, revisionID string) error {
	return diagnosticSetAppliedError(derrors.CodeUnavailable, "draft repository is unavailable", "dependencies", nodeID, revisionID, nil)
}

func notFoundSetAppliedError(nodeID, revisionID string, cause error) error {
	return diagnosticSetAppliedError(derrors.CodeNotFound, "draft was not found", "update", nodeID, revisionID, cause)
}

func failedSetAppliedError(nodeID, revisionID, phase string, cause error) error {
	return diagnosticSetAppliedError(CodeRevisionRepoSetAppliedFailed, "draft repository set applied revision failed", phase, nodeID, revisionID, cause)
}

func setAppliedFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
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
