package credentials

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	credential "github.com/wcyws/xui/internal/controller/credentials"
)

const (
	// EventCredentialRepoUpdate identifies the Update repository operation in
	// diagnostics. Its context contains no credential material.
	EventCredentialRepoUpdate = "CREDENTIAL_REPO_UPDATE"
	// CodeCredentialRepoUpdateFailed identifies transaction and persistence
	// failures while updating a credential.
	CodeCredentialRepoUpdateFailed derrors.Code = "credentials.repo_update_failed"
	operationUpdate                             = "storecredentials.Repository.Update"
)

const (
	selectCredentialCreatedAtSQL = `
SELECT created_at
FROM ssh_credentials
WHERE id = ?`

	updateCredentialSQL = `
UPDATE ssh_credentials
SET name = ?, kind = ?, username = ?, encrypted_secret = ?, updated_at = ?
WHERE id = ?`
)

// Update replaces the mutable fields of one existing credential on the
// caller-owned database. It uses the injected transaction runner exactly once
// for valid input and returns the persisted entity with its stored creation
// time and repository-owned update time.
func (r *Repository) Update(ctx context.Context, input credential.SSHCredential) (credential.SSHCredential, error) {
	if ctx == nil {
		return credential.SSHCredential{}, invalidUpdateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return credential.SSHCredential{}, failedUpdateError(input, "context", err)
	}
	if err := validateCredential(input); err != nil {
		return credential.SSHCredential{}, invalidUpdateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return credential.SSHCredential{}, unavailableUpdateError(input)
	}

	// Generate one repository-owned UTC timestamp before entering the
	// transaction. The same instant is persisted and returned verbatim; caller
	// timestamps are deliberately ignored.
	now := time.Now().UTC()
	encryptedSecret := cloneBytes(input.EncryptedSecret)
	updated := input
	updated.EncryptedSecret = cloneBytes(encryptedSecret)
	updated.UpdatedAt = now

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		var createdAtRaw string
		if err := tx.QueryRowContext(ctx, selectCredentialCreatedAtSQL, input.ID).Scan(&createdAtRaw); err != nil {
			callbackErr = err
			return err
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			callbackErr = err
			return err
		}

		result, err := tx.ExecContext(
			ctx,
			updateCredentialSQL,
			input.Name,
			string(input.Kind),
			input.Username,
			encryptedSecret,
			now.Format(time.RFC3339Nano),
			input.ID,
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
			callbackErr = sql.ErrNoRows
			return sql.ErrNoRows
		}

		updated.CreatedAt = createdAt.UTC()
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if callbackEntered && errors.Is(callbackErr, sql.ErrNoRows) && errors.Is(err, sql.ErrNoRows) {
			return credential.SSHCredential{}, notFoundUpdateError(input, err)
		}
		return credential.SSHCredential{}, failedUpdateError(input, updateFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return credential.SSHCredential{}, failedUpdateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		"credential repository update",
		"event", EventCredentialRepoUpdate,
		"phase", "commit",
		"credential_id", input.ID,
		"kind", string(input.Kind),
	)
	return updated, nil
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

func diagnosticUpdateError(code derrors.Code, message, phase string, input credential.SSHCredential, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdate).
		WithContext(
			"event", EventCredentialRepoUpdate,
			"phase", phase,
			"credential_id", input.ID,
			"kind", string(input.Kind),
		).
		WithWrap(cause)
}

func invalidUpdateError(input credential.SSHCredential, phase string) error {
	return diagnosticUpdateError(derrors.CodeInvalid, "credential input is invalid", phase, input, nil)
}

func unavailableUpdateError(input credential.SSHCredential) error {
	return diagnosticUpdateError(derrors.CodeUnavailable, "credential repository is unavailable", "dependencies", input, nil)
}

func notFoundUpdateError(input credential.SSHCredential, cause error) error {
	return diagnosticUpdateError(derrors.CodeNotFound, "credential was not found", "lookup", input, cause)
}

func failedUpdateError(input credential.SSHCredential, phase string, cause error) error {
	return diagnosticUpdateError(CodeCredentialRepoUpdateFailed, "credential repository update failed", phase, input, cause)
}
