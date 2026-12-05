package credentials

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"modernc.org/sqlite"
)

const (
	// EventCredentialRepoDelete identifies the Delete repository operation in
	// diagnostics. Its context contains no credential material.
	EventCredentialRepoDelete = "CREDENTIAL_REPO_DELETE"
	// CodeCredentialRepoDeleteFailed identifies transaction and persistence
	// failures while deleting a credential.
	CodeCredentialRepoDeleteFailed derrors.Code = "credentials.repo_delete_failed"
	operationDelete                             = "storecredentials.Repository.Delete"
)

const deleteCredentialSQL = `
DELETE FROM ssh_credentials
WHERE id = ?`

const credentialReferencesSQL = `
SELECT n.id, n.alias, n.host, n.ssh_port,
       EXISTS(SELECT 1 FROM removed_node_registrations WHERE node_id = n.id)
FROM nodes AS n
WHERE n.credential_id = ?
ORDER BY n.id`

const (
	sqliteConstraintTrigger        = 1811
	sqliteConstraintTriggerMessage = "constraint failed: FOREIGN KEY constraint failed (1811)"
)

// Delete removes one credential from the caller-owned database. It uses the
// injected transaction runner exactly once. If RESTRICT rejects the DELETE,
// it reads the blocking references on that same SQLite transaction.
func (r *Repository) Delete(ctx context.Context, credentialID string) error {
	if ctx == nil {
		return invalidDeleteError(credentialID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedDeleteError(credentialID, "context", err)
	}
	if !validCredentialText(credentialID) {
		return invalidDeleteError(credentialID, "credential_id")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableDeleteError(credentialID)
	}

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	var references []domaincredentials.CredentialReference
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		result, err := tx.ExecContext(ctx, deleteCredentialSQL, credentialID)
		if err != nil {
			callbackErr = err
			if isForeignKeyDeleteError(err) {
				var readErr error
				references, readErr = readCredentialReferences(ctx, tx, credentialID)
				if readErr != nil {
					callbackErr = errors.Join(err, readErr)
				}
			}
			return callbackErr
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = sql.ErrNoRows
			return sql.ErrNoRows
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if callbackEntered && errors.Is(callbackErr, sql.ErrNoRows) && errors.Is(err, sql.ErrNoRows) {
			return notFoundDeleteError(credentialID, err)
		}
		if callbackEntered && isForeignKeyDeleteError(callbackErr) {
			return &domaincredentials.DeleteReferencesError{Nodes: references, Cause: conflictDeleteError(credentialID, err)}
		}
		return failedDeleteError(credentialID, deleteFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedDeleteError(credentialID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		"credential repository delete",
		"event", EventCredentialRepoDelete,
		"phase", "commit",
		"credential_id", credentialID,
	)
	return nil
}

func readCredentialReferences(ctx context.Context, tx *sql.Tx, id string) ([]domaincredentials.CredentialReference, error) {
	rows, err := tx.QueryContext(ctx, credentialReferencesSQL, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var references []domaincredentials.CredentialReference
	for rows.Next() {
		var node domaincredentials.CredentialReference
		if err := rows.Scan(&node.NodeID, &node.Alias, &node.Host, &node.SSHPort, &node.Removed); err != nil {
			return nil, err
		}
		references = append(references, node)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return references, nil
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

func diagnosticDeleteError(code derrors.Code, message, phase, credentialID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationDelete).
		WithContext(
			"event", EventCredentialRepoDelete,
			"phase", phase,
			"credential_id", credentialID,
		).
		WithWrap(cause)
}

func invalidDeleteError(credentialID, phase string) error {
	return diagnosticDeleteError(derrors.CodeInvalid, "credential ID is invalid", phase, credentialID, nil)
}

func unavailableDeleteError(credentialID string) error {
	return diagnosticDeleteError(derrors.CodeUnavailable, "credential repository is unavailable", "dependencies", credentialID, nil)
}

func notFoundDeleteError(credentialID string, cause error) error {
	return diagnosticDeleteError(derrors.CodeNotFound, "credential was not found", "delete", credentialID, cause)
}

func conflictDeleteError(credentialID string, cause error) error {
	return diagnosticDeleteError(derrors.CodeConflict, "credential is in use", "delete", credentialID, cause)
}

func isForeignKeyDeleteError(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) &&
		sqliteErr.Code() == sqliteConstraintTrigger &&
		sqliteErr.Error() == sqliteConstraintTriggerMessage
}

func failedDeleteError(credentialID, phase string, cause error) error {
	return diagnosticDeleteError(CodeCredentialRepoDeleteFailed, "credential repository delete failed", phase, credentialID, cause)
}
