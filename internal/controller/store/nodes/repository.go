// Package nodes provides the PM02 Node persistence seam.
package nodes

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	node "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	// EventNodeRepoCreate identifies the Node Create repository operation in
	// diagnostics. Only opaque identifiers are emitted.
	EventNodeRepoCreate = "NODE_REPO_CREATE"
	// CodeNodeRepoCreateFailed identifies infrastructure failures while creating
	// a Node.
	CodeNodeRepoCreateFailed derrors.Code = "nodes.repo_create_failed"
	operationCreate                       = "storenodes.Repository.Create"
)

const (
	foreignKeysSQL      = `PRAGMA foreign_keys`
	selectCredentialSQL = `
SELECT 1
FROM ssh_credentials
WHERE id = ?`
	insertNodeSQL = `
INSERT INTO nodes
    (id, alias, host, ssh_port, credential_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`
)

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

// Create inserts one Node after verifying the transaction's SQLite foreign-key
// enforcement and the exact credential dependency. It calls the injected
// transaction runner exactly once for valid input.
func (r *Repository) Create(ctx context.Context, input node.Node) (node.Node, error) {
	if ctx == nil {
		return node.Node{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return node.Node{}, failedCreateError(input, "context", err)
	}
	if err := validateNode(input); err != nil {
		return node.Node{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return node.Node{}, unavailableCreateError(input, "dependencies", nil)
	}

	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now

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

		callbackPhase = "foreign_keys"
		var foreignKeys int
		if err := tx.QueryRowContext(ctx, foreignKeysSQL).Scan(&foreignKeys); err != nil {
			callbackErr = err
			return err
		}
		if foreignKeys != 1 {
			callbackErr = errForeignKeysDisabled
			return callbackErr
		}

		callbackPhase = "credential_lookup"
		var exists int
		if err := tx.QueryRowContext(ctx, selectCredentialSQL, input.CredentialID).Scan(&exists); err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "insert"
		result, err := tx.ExecContext(
			ctx,
			insertNodeSQL,
			input.ID,
			input.Alias,
			input.Host,
			input.SSHPort,
			input.CredentialID,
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
			callbackErr = errNodeConflict
			return callbackErr
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errForeignKeysDisabled) {
			return node.Node{}, unavailableCreateError(input, "foreign_keys", err)
		}
		if callbackPhase == "foreign_keys" && callbackErr != nil {
			return node.Node{}, unavailableCreateError(input, "foreign_keys", err)
		}
		if callbackPhase == "credential_lookup" && errors.Is(callbackErr, sql.ErrNoRows) {
			return node.Node{}, notFoundCreateError(input, err)
		}
		if errors.Is(callbackErr, errNodeConflict) {
			return node.Node{}, conflictCreateError(input, err)
		}
		return node.Node{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return node.Node{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventNodeRepoCreate,
		"op", operationCreate,
		"phase", "commit",
		"node_id", input.ID,
		"credential_id", input.CredentialID,
	)
	return created, nil
}

var (
	errForeignKeysDisabled = errors.New("sqlite foreign-key enforcement is disabled")
	errNodeConflict        = errors.New("node ID already exists")
)

func validateNode(input node.Node) error {
	if !validNodeText(input.ID) || !validNodeText(input.Alias) || !validNodeText(input.Host) || !validNodeText(input.CredentialID) {
		return errors.New("node text is invalid")
	}
	if input.SSHPort < 1 || input.SSHPort > 65535 {
		return errors.New("node SSH port is invalid")
	}
	return nil
}

func validNodeText(value string) bool {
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

func diagnosticCreateError(code derrors.Code, message, phase string, input node.Node, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventNodeRepoCreate,
			"phase", phase,
			"node_id", input.ID,
			"credential_id", input.CredentialID,
		).
		WithWrap(cause)
}

func invalidCreateError(input node.Node, phase string) error {
	return diagnosticCreateError(derrors.CodeInvalid, "node input is invalid", phase, input, nil)
}

func unavailableCreateError(input node.Node, phase string, cause error) error {
	return diagnosticCreateError(derrors.CodeUnavailable, "node repository is unavailable", phase, input, cause)
}

func notFoundCreateError(input node.Node, cause error) error {
	return diagnosticCreateError(derrors.CodeNotFound, "credential was not found", "credential_lookup", input, cause)
}

func conflictCreateError(input node.Node, cause error) error {
	return diagnosticCreateError(derrors.CodeConflict, "node already exists", "insert", input, cause)
}

func failedCreateError(input node.Node, phase string, cause error) error {
	return diagnosticCreateError(CodeNodeRepoCreateFailed, "node repository create failed", phase, input, cause)
}

func createFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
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
