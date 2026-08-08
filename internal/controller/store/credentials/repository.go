// Package credentials provides the PM02 SSH credential persistence seam.
package credentials

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	credential "github.com/wcyws/xui/internal/controller/credentials"
)

const (
	// EventCredentialRepoCreate identifies the Create repository operation in
	// diagnostics. It is deliberately safe to emit without credential secret
	// material.
	EventCredentialRepoCreate = "CREDENTIAL_REPO_CREATE"
	// CodeCredentialRepoCreateFailed identifies transaction and persistence
	// failures while creating a credential.
	CodeCredentialRepoCreateFailed derrors.Code = "credentials.repo_create_failed"
	operationCreate                             = "storecredentials.Repository.Create"
)

const insertCredentialSQL = `
INSERT INTO ssh_credentials
    (id, name, kind, username, encrypted_secret, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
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

// Create inserts one opaque-ciphertext credential. It calls the injected
// transaction runner exactly once for valid input and performs one
// parameterized no-op-on-conflict INSERT in its callback.
func (r *Repository) Create(ctx context.Context, input credential.SSHCredential) (credential.SSHCredential, error) {
	if ctx == nil {
		return credential.SSHCredential{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return credential.SSHCredential{}, failedCreateError(input, "context", err)
	}
	if err := validateCredential(input); err != nil {
		return credential.SSHCredential{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return credential.SSHCredential{}, unavailableCreateError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted.
	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now
	created.EncryptedSecret = cloneBytes(input.EncryptedSecret)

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
			insertCredentialSQL,
			input.ID,
			input.Name,
			string(input.Kind),
			input.Username,
			input.EncryptedSecret,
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
			callbackErr = errCredentialConflict
			return errCredentialConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errCredentialConflict) {
			return credential.SSHCredential{}, conflictCreateError(input, err)
		}
		return credential.SSHCredential{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return credential.SSHCredential{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventCredentialRepoCreate,
		"op", operationCreate,
		"credential_id", input.ID,
		"kind", string(input.Kind),
	)
	return created, nil
}

var errCredentialConflict = errors.New("credential ID already exists")

func validateCredential(input credential.SSHCredential) error {
	if !validCredentialText(input.ID) || !validCredentialText(input.Name) || !validCredentialText(input.Username) {
		return errors.New("credential text is invalid")
	}
	if input.Kind != credential.CredentialKindPassword && input.Kind != credential.CredentialKindPrivateKey {
		return errors.New("credential kind is invalid")
	}
	if len(input.EncryptedSecret) == 0 {
		return errors.New("credential ciphertext is empty")
	}
	return nil
}

func validCredentialText(value string) bool {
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

func diagnosticError(code derrors.Code, message, phase string, input credential.SSHCredential, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventCredentialRepoCreate,
			"phase", phase,
			"credential_id", input.ID,
			"kind", string(input.Kind),
		).
		WithWrap(cause)
}

func invalidCreateError(input credential.SSHCredential, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "credential input is invalid", phase, input, nil)
}

func unavailableCreateError(input credential.SSHCredential) error {
	return diagnosticError(derrors.CodeUnavailable, "credential repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input credential.SSHCredential, cause error) error {
	return diagnosticError(derrors.CodeConflict, "credential already exists", "insert", input, cause)
}

func failedCreateError(input credential.SSHCredential, phase string, cause error) error {
	return diagnosticError(CodeCredentialRepoCreateFailed, "credential repository create failed", phase, input, cause)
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
