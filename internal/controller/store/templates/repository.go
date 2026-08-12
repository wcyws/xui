// Package templates provides the PM15 Template persistence seam.
package templates

import (
	"context"
	"database/sql"
	"errors"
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
	operationCreate                          = "storetemplates.Repository.Create"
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
