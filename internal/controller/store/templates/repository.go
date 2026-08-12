// Package templates provides the PM15 Template persistence seam.
package templates

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	template "github.com/wcyws/xui/internal/controller/templates"
)

const (
	// EventTemplateRepoCreate identifies the Create repository operation in
	// diagnostics. Only opaque identifiers are emitted; the payload is never
	// logged.
	EventTemplateRepoCreate = "TEMPLATE_REPO_CREATE"
	// CodeTemplateRepoCreateFailed identifies transaction and persistence
	// failures while creating a template.
	CodeTemplateRepoCreateFailed derrors.Code = "templates.repo_create_failed"
	operationCreate                           = "storetemplates.Repository.Create"
)

const insertTemplateSQL = `
INSERT INTO templates
    (id, name, payload, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`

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

// Create inserts one opaque-payload template. It calls the injected
// transaction runner exactly once for valid input and performs one
// parameterized no-op-on-conflict INSERT in its callback. The payload is
// treated as opaque and is never parsed or emitted in diagnostics.
func (r *Repository) Create(ctx context.Context, input template.Template) (template.Template, error) {
	if ctx == nil {
		return template.Template{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return template.Template{}, failedCreateError(input, "context", err)
	}
	if err := validateTemplate(input); err != nil {
		return template.Template{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return template.Template{}, unavailableCreateError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted.
	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now
	created.Payload = cloneBytes(input.Payload)

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}
		result, err := tx.ExecContext(
			ctx,
			insertTemplateSQL,
			input.ID,
			input.Name,
			input.Payload,
			now.Format(time.RFC3339Nano),
			now.Format(time.RFC3339Nano),
		)
		if err != nil {
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errTemplateConflict
			return errTemplateConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errTemplateConflict) {
			return template.Template{}, conflictCreateError(input, err)
		}
		return template.Template{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return template.Template{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventTemplateRepoCreate,
		"op", operationCreate,
		"template_id", input.ID,
	)
	return created, nil
}

var errTemplateConflict = errors.New("template ID already exists")

func validateTemplate(input template.Template) error {
	if !validTemplateText(input.ID) || !validTemplateText(input.Name) {
		return errors.New("template text is invalid")
	}
	if len(input.Payload) == 0 {
		return errors.New("template payload is empty")
	}
	return nil
}

func validTemplateText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func cloneBytes(input []byte) []byte {
	if input == nil {
		return nil
	}
	return append([]byte(nil), input...)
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

func diagnosticError(code derrors.Code, message, phase string, input template.Template, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventTemplateRepoCreate,
			"phase", phase,
			"template_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateError(input template.Template, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "template input is invalid", phase, input, nil)
}

func unavailableCreateError(input template.Template) error {
	return diagnosticError(derrors.CodeUnavailable, "template repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input template.Template, cause error) error {
	return diagnosticError(derrors.CodeConflict, "template already exists", "insert", input, cause)
}

func failedCreateError(input template.Template, phase string, cause error) error {
	return diagnosticError(CodeTemplateRepoCreateFailed, "template repository create failed", phase, input, cause)
}

func createFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "insert"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

const (
	// EventTemplateRepoGet identifies the Get repository operation in
	// diagnostics. Only the opaque template ID is emitted; the payload is
	// never logged.
	EventTemplateRepoGet = "TEMPLATE_REPO_GET"
	// CodeTemplateRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading a template.
	CodeTemplateRepoGetFailed derrors.Code = "templates.repo_get_failed"
	operationGet                           = "storetemplates.Repository.Get"
)

const selectTemplateGetSQL = `SELECT id, name, payload, created_at, updated_at FROM templates WHERE id = ?`

// Get reads one opaque-payload template by its exact ID from the caller-owned,
// already-migrated database. It is read-only and deliberately does not use the
// repository transaction seam: a single read needs no transaction scope and
// callers may construct the repository with a nil or typed-nil runner. The
// payload is treated as opaque and is never parsed or emitted in diagnostics.
func (r *Repository) Get(ctx context.Context, templateID string) (template.Template, error) {
	if ctx == nil {
		return template.Template{}, invalidGetError(templateID, "context")
	}
	if err := ctx.Err(); err != nil {
		return template.Template{}, failedGetError(templateID, "context", err)
	}
	if !validTemplateText(templateID) {
		return template.Template{}, invalidGetError(templateID, "entity")
	}
	if r == nil || r.db == nil {
		return template.Template{}, unavailableGetError(templateID)
	}

	var (
		got                        template.Template
		createdAtRaw, updatedAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectTemplateGetSQL, templateID).Scan(
		&got.ID,
		&got.Name,
		&got.Payload,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return template.Template{}, notFoundGetError(templateID, err)
		}
		return template.Template{}, failedGetError(templateID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return template.Template{}, failedGetError(templateID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return template.Template{}, failedGetError(templateID, "parse_updated_at", err)
	}
	got.CreatedAt = createdAt.UTC()
	got.UpdatedAt = updatedAt.UTC()
	return got, nil
}

func getQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticGetError(code derrors.Code, message, phase, templateID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventTemplateRepoGet,
			"phase", phase,
			"template_id", templateID,
		).
		WithWrap(cause)
}

func invalidGetError(templateID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "template ID is invalid", phase, templateID, nil)
}

func unavailableGetError(templateID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "template repository is unavailable", "dependencies", templateID, nil)
}

func notFoundGetError(templateID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "template was not found", "lookup", templateID, cause)
}

func failedGetError(templateID, phase string, cause error) error {
	return diagnosticGetError(CodeTemplateRepoGetFailed, "template repository get failed", phase, templateID, cause)
}

const (
	// EventTemplateRepoUpdate identifies the Update repository operation in
	// diagnostics. Only the opaque template ID is emitted; the payload is
	// never logged.
	EventTemplateRepoUpdate = "TEMPLATE_REPO_UPDATE"
	// CodeTemplateRepoUpdateFailed identifies transaction and persistence
	// failures while updating a template.
	CodeTemplateRepoUpdateFailed derrors.Code = "templates.repo_update_failed"
	operationUpdate                           = "storetemplates.Repository.Update"
)

const (
	selectTemplateCreatedAtSQL = `SELECT created_at FROM templates WHERE id = ?`
	updateTemplateSQL          = `UPDATE templates SET name = ?, payload = ?, updated_at = ? WHERE id = ?`
)

// errTemplateUpdateNotFound is the in-transaction sentinel for a missing row
// during Update. It wraps sql.ErrNoRows so the not-found cause remains
// observable through errors.Is once the transaction returns. It is translated
// back to a not-found domain error at the repository boundary.
var errTemplateUpdateNotFound = fmt.Errorf("template was not found: %w", sql.ErrNoRows)

// Update replaces the mutable name and opaque payload of one existing template
// on the caller-owned database. It uses the injected transaction runner exactly
// once for valid input, selects the immutable creation time inside the
// transaction, and returns the persisted entity with its stored creation time
// and repository-owned update time. The payload is treated as opaque and is
// never parsed or emitted in diagnostics.
func (r *Repository) Update(ctx context.Context, input template.Template) (template.Template, error) {
	if ctx == nil {
		return template.Template{}, invalidUpdateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return template.Template{}, failedUpdateError(input, "context", err)
	}
	if err := validateTemplate(input); err != nil {
		return template.Template{}, invalidUpdateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return template.Template{}, unavailableUpdateError(input)
	}

	// One repository-owned UTC timestamp captured before the transaction; the
	// same instant is persisted and returned verbatim. Caller-provided
	// timestamps are deliberately ignored. The payload is cloned once so the
	// returned entity never aliases caller storage.
	now := time.Now().UTC()
	payload := cloneBytes(input.Payload)

	callbackEntered := false
	callbackCompleted := false
	var (
		callbackErr  error
		createdAtRaw string
		createdAt    time.Time
	)
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		if scanErr := tx.QueryRowContext(ctx, selectTemplateCreatedAtSQL, input.ID).Scan(&createdAtRaw); scanErr != nil {
			if errors.Is(scanErr, sql.ErrNoRows) {
				callbackErr = errTemplateUpdateNotFound
				return errTemplateUpdateNotFound
			}
			callbackErr = scanErr
			return scanErr
		}
		parsed, parseErr := time.Parse(time.RFC3339Nano, createdAtRaw)
		if parseErr != nil {
			callbackErr = parseErr
			return parseErr
		}
		createdAt = parsed.UTC()

		if _, execErr := tx.ExecContext(
			ctx,
			updateTemplateSQL,
			input.Name,
			payload,
			now.Format(time.RFC3339Nano),
			input.ID,
		); execErr != nil {
			callbackErr = execErr
			return execErr
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errTemplateUpdateNotFound) {
			return template.Template{}, notFoundUpdateError(input, err)
		}
		return template.Template{}, failedUpdateError(input, updateFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return template.Template{}, failedUpdateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventTemplateRepoUpdate,
		"op", operationUpdate,
		"phase", "commit",
		"template_id", input.ID,
	)
	return template.Template{
		ID:        input.ID,
		Name:      input.Name,
		Payload:   payload,
		CreatedAt: createdAt,
		UpdatedAt: now,
	}, nil
}

func updateFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "update"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

func diagnosticUpdateError(code derrors.Code, message, phase string, input template.Template, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdate).
		WithContext(
			"event", EventTemplateRepoUpdate,
			"phase", phase,
			"template_id", input.ID,
		).
		WithWrap(cause)
}

func invalidUpdateError(input template.Template, phase string) error {
	return diagnosticUpdateError(derrors.CodeInvalid, "template input is invalid", phase, input, nil)
}

func unavailableUpdateError(input template.Template) error {
	return diagnosticUpdateError(derrors.CodeUnavailable, "template repository is unavailable", "dependencies", input, nil)
}

func notFoundUpdateError(input template.Template, cause error) error {
	return diagnosticUpdateError(derrors.CodeNotFound, "template was not found", "lookup", input, cause)
}

func failedUpdateError(input template.Template, phase string, cause error) error {
	return diagnosticUpdateError(CodeTemplateRepoUpdateFailed, "template repository update failed", phase, input, cause)
}

const (
	// EventTemplateRepoList identifies the Template List repository operation
	// in diagnostics. It carries no template material.
	EventTemplateRepoList = "TEMPLATE_REPO_LIST"
	// CodeTemplateRepoListFailed identifies query, scan, iteration, and
	// timestamp failures while reading Templates.
	CodeTemplateRepoListFailed derrors.Code = "templates.repo_list_failed"
	operationList                           = "storetemplates.Repository.List"
)

const selectTemplateListSQL = `
SELECT id, name, payload, created_at, updated_at
FROM templates
ORDER BY id ASC`

// List reads every persisted Template in deterministic ID order from the
// caller-owned, already-migrated database. It is read-only and deliberately
// does not use the repository transaction seam: a single read needs no
// transaction scope and callers may construct the repository with a nil or
// typed-nil runner. The filter is currently the empty all-template
// representation and is intentionally not expanded here. The payload is treated
// as opaque and is never parsed or emitted in diagnostics.
func (r *Repository) List(ctx context.Context, filter template.TemplateFilter) ([]template.Template, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, selectTemplateListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]template.Template, 0)
	for rows.Next() {
		var (
			id, name                   string
			payload                    []byte
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&id, &name, &payload, &createdAtRaw, &updatedAtRaw); err != nil {
			_ = rows.Close()
			return nil, failedListError("scan", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_updated_at", err)
		}
		items = append(items, template.Template{
			ID:        id,
			Name:      name,
			Payload:   payload,
			CreatedAt: createdAt.UTC(),
			UpdatedAt: updatedAt.UTC(),
		})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListError("rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListError("rows", err)
	}
	return items, nil
}

func listQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticListError(code derrors.Code, message, phase string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationList).
		WithContext(
			"event", EventTemplateRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "template list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "template repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeTemplateRepoListFailed, "template repository list failed", phase, cause)
}

const (
	// EventTemplateRepoDelete identifies the Delete repository operation in
	// diagnostics. Only the opaque template ID is emitted; the payload is
	// never logged.
	EventTemplateRepoDelete = "TEMPLATE_REPO_DELETE"
	// CodeTemplateRepoDeleteFailed identifies transaction and persistence
	// failures while deleting a template.
	CodeTemplateRepoDeleteFailed derrors.Code = "templates.repo_delete_failed"
	operationDelete                           = "storetemplates.Repository.Delete"
)

const deleteTemplateSQL = `DELETE FROM templates WHERE id = ?`

// errTemplateDeleteNotFound is the in-transaction sentinel for a missing row
// during Delete. It wraps sql.ErrNoRows so the not-found cause remains
// observable through errors.Is once the transaction returns. It is translated
// back to a not-found domain error at the repository boundary.
var errTemplateDeleteNotFound = fmt.Errorf("template was not found: %w", sql.ErrNoRows)

// Delete removes one opaque-payload template by its exact ID from the
// caller-owned database. It uses the injected transaction runner exactly once
// for valid input and performs one parameterized DELETE in its callback. The
// payload is treated as opaque and is never parsed or emitted in diagnostics.
func (r *Repository) Delete(ctx context.Context, templateID string) error {
	if ctx == nil {
		return invalidDeleteError(templateID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedDeleteError(templateID, "context", err)
	}
	if !validTemplateText(templateID) {
		return invalidDeleteError(templateID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableDeleteError(templateID)
	}

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		result, err := tx.ExecContext(ctx, deleteTemplateSQL, templateID)
		if err != nil {
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errTemplateDeleteNotFound
			return errTemplateDeleteNotFound
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errTemplateDeleteNotFound) {
			return notFoundDeleteError(templateID, err)
		}
		return failedDeleteError(templateID, deleteFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedDeleteError(templateID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventTemplateRepoDelete,
		"op", operationDelete,
		"phase", "commit",
		"template_id", templateID,
	)
	return nil
}

func deleteFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "delete"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

func diagnosticDeleteError(code derrors.Code, message, phase, templateID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationDelete).
		WithContext(
			"event", EventTemplateRepoDelete,
			"phase", phase,
			"template_id", templateID,
		).
		WithWrap(cause)
}

func invalidDeleteError(templateID, phase string) error {
	return diagnosticDeleteError(derrors.CodeInvalid, "template ID is invalid", phase, templateID, nil)
}

func unavailableDeleteError(templateID string) error {
	return diagnosticDeleteError(derrors.CodeUnavailable, "template repository is unavailable", "dependencies", templateID, nil)
}

func notFoundDeleteError(templateID string, cause error) error {
	return diagnosticDeleteError(derrors.CodeNotFound, "template was not found", "delete", templateID, cause)
}

func failedDeleteError(templateID, phase string, cause error) error {
	return diagnosticDeleteError(CodeTemplateRepoDeleteFailed, "template repository delete failed", phase, templateID, cause)
}
