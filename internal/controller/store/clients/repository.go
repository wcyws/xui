// Package clients provides the PM04 global client persistence seam.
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
	// EventClientRepoCreate identifies the Client Create repository operation
	// in diagnostics. Only the opaque stable client ID is emitted.
	EventClientRepoCreate = "CLIENT_REPO_CREATE"
	// CodeClientRepoCreateFailed identifies transaction and persistence
	// failures while creating a client.
	CodeClientRepoCreateFailed derrors.Code = "clients.repo_create_failed"
	operationCreate                         = "storeclients.Repository.Create"
)

const insertClientSQL = `
INSERT INTO clients
    (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT DO NOTHING`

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

// sqlQueryer is the smallest query seam shared by the repository's direct
// database reads and its caller-owned transaction reads.
type sqlQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// NewRepository binds db and tx. Production callers pass the same db to
// core.NewTransactor and this constructor explicitly.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

// Create inserts one caller-supplied GlobalClient. It persists all identity
// fields verbatim and calls the injected transaction runner exactly once for
// valid input.
func (r *Repository) Create(ctx context.Context, input client.GlobalClient) (client.GlobalClient, error) {
	if ctx == nil {
		return client.GlobalClient{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.GlobalClient{}, failedCreateError(input, "context", err)
	}
	if err := validateClient(input); err != nil {
		return client.GlobalClient{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.GlobalClient{}, unavailableCreateError(input)
	}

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
			input.Name,
			input.Email,
			input.VLESSUUID,
			input.HY2Auth,
			input.XrayUserStatIdentity,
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
		if errors.Is(callbackErr, errClientConflict) {
			return client.GlobalClient{}, conflictCreateError(input, err)
		}
		return client.GlobalClient{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return client.GlobalClient{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventClientRepoCreate,
		"op", operationCreate,
		"client_id", input.ID,
	)
	return created, nil
}

var errClientConflict = errors.New("client identity already exists")

func validateClient(input client.GlobalClient) error {
	for _, value := range []string{
		input.ID,
		input.Name,
		input.Email,
		input.VLESSUUID,
		input.HY2Auth,
		input.XrayUserStatIdentity,
	} {
		if !validClientText(value) {
			return errors.New("client text is invalid")
		}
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

func diagnosticCreateError(code derrors.Code, message, phase string, input client.GlobalClient, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventClientRepoCreate,
			"phase", phase,
			"client_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateError(input client.GlobalClient, phase string) error {
	return diagnosticCreateError(derrors.CodeInvalid, "client input is invalid", phase, input, nil)
}

func unavailableCreateError(input client.GlobalClient) error {
	return diagnosticCreateError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input client.GlobalClient, cause error) error {
	return diagnosticCreateError(derrors.CodeConflict, "client already exists", "insert", input, cause)
}

func failedCreateError(input client.GlobalClient, phase string, cause error) error {
	return diagnosticCreateError(CodeClientRepoCreateFailed, "client repository create failed", phase, input, cause)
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
