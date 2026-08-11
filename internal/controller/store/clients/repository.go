// Package clients provides the PM04 global Client persistence seam.
package clients

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

const (
	// EventClientRepoCreate identifies the Create repository operation in
	// diagnostics. It is safe to emit: it carries only the opaque client ID.
	EventClientRepoCreate = "CLIENT_REPO_CREATE"
	// CodeClientRepoCreateFailed identifies transaction and persistence
	// failures while creating a client.
	CodeClientRepoCreateFailed derrors.Code = "clients.repo_create_failed"
	operationCreate                         = "storeclients.Repository.Create"
)

const insertClientSQL = `
INSERT INTO global_clients
    (id, vless_id, name, created_at, updated_at)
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

// Create inserts one opaque client. It calls the injected transaction runner
// exactly once for valid input and performs one parameterized
// no-op-on-conflict INSERT in its callback.
func (r *Repository) Create(ctx context.Context, input client.Client) (client.Client, error) {
	if ctx == nil {
		return client.Client{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Client{}, failedCreateError(input, "context", err)
	}
	if err := validateClient(input); err != nil {
		return client.Client{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.Client{}, unavailableCreateError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted.
	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now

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
			insertClientSQL,
			input.ID,
			input.VLESSID,
			input.Name,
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
			callbackErr = errClientConflict
			return errClientConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errClientConflict) {
			return client.Client{}, conflictCreateError(input, err)
		}
		return client.Client{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return client.Client{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventClientRepoCreate,
		"op", operationCreate,
		"client_id", input.ID,
	)
	return created, nil
}

var errClientConflict = errors.New("client ID already exists")

func validateClient(input client.Client) error {
	if !validClientText(input.ID) || !validClientText(input.VLESSID) || !validClientText(input.Name) {
		return errors.New("client text is invalid")
	}
	return nil
}

func validClientText(value string) bool {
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

func diagnosticError(code derrors.Code, message, phase string, input client.Client, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventClientRepoCreate,
			"phase", phase,
			"client_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateError(input client.Client, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "client input is invalid", phase, input, nil)
}

func unavailableCreateError(input client.Client) error {
	return diagnosticError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input client.Client, cause error) error {
	return diagnosticError(derrors.CodeConflict, "client already exists", "insert", input, cause)
}

func failedCreateError(input client.Client, phase string, cause error) error {
	return diagnosticError(CodeClientRepoCreateFailed, "client repository create failed", phase, input, cause)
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
	// EventClientRepoGet identifies the Get repository operation in
	// diagnostics. It carries no client material beyond the opaque ID context.
	EventClientRepoGet = "CLIENT_REPO_GET"
	// CodeClientRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one client.
	CodeClientRepoGetFailed derrors.Code = "clients.repo_get_failed"
	operationGet                         = "storeclients.Repository.Get"
)

const selectClientGetSQL = `
SELECT id, vless_id, name, created_at, updated_at
FROM global_clients
WHERE id = ?`

// Get reads one opaque client by its exact ID from the caller-owned,
// already-migrated database. It is read-only and does not use the repository
// transaction seam; callers may construct the repository with a nil or
// typed-nil runner.
func (r *Repository) Get(ctx context.Context, clientID string) (client.Client, error) {
	if ctx == nil {
		return client.Client{}, invalidGetError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Client{}, failedGetError(clientID, "context", err)
	}
	if !validClientText(clientID) {
		return client.Client{}, invalidGetError(clientID, "entity")
	}
	if r == nil || r.db == nil {
		return client.Client{}, unavailableGetError(clientID)
	}

	var (
		got                        client.Client
		createdAtRaw, updatedAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectClientGetSQL, clientID).Scan(
		&got.ID,
		&got.VLESSID,
		&got.Name,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return client.Client{}, notFoundGetError(clientID, err)
		}
		return client.Client{}, failedGetError(clientID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return client.Client{}, failedGetError(clientID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return client.Client{}, failedGetError(clientID, "parse_updated_at", err)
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

func diagnosticGetError(code derrors.Code, message, phase, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventClientRepoGet,
			"phase", phase,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidGetError(clientID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "client get input is invalid", phase, clientID, nil)
}

func unavailableGetError(clientID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", clientID, nil)
}

func notFoundGetError(clientID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "client was not found", "lookup", clientID, cause)
}

func failedGetError(clientID, phase string, cause error) error {
	return diagnosticGetError(CodeClientRepoGetFailed, "client repository get failed", phase, clientID, cause)
}
