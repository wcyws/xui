package credentials

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	credential "github.com/wcyws/xui/internal/controller/credentials"
)

const (
	// EventCredentialRepoGet identifies the Get repository operation in
	// diagnostics. Its context contains no credential material.
	EventCredentialRepoGet = "CREDENTIAL_REPO_GET"
	// CodeCredentialRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading a credential.
	CodeCredentialRepoGetFailed derrors.Code = "credentials.repo_get_failed"
	operationGet                             = "storecredentials.Repository.Get"
)

const selectCredentialSQL = `
SELECT id, name, kind, username, encrypted_secret, created_at, updated_at
FROM ssh_credentials
WHERE id = ?`

// Get reads one opaque-ciphertext credential from the caller-owned database.
// It deliberately does not use Repository.tx: a single read does not need a
// transaction scope and callers may construct the repository with a nil or
// typed-nil runner.
func (r *Repository) Get(ctx context.Context, credentialID string) (credential.SSHCredential, error) {
	if ctx == nil {
		return credential.SSHCredential{}, invalidGetError(credentialID, "context")
	}
	if err := ctx.Err(); err != nil {
		return credential.SSHCredential{}, failedGetError(credentialID, "context", err)
	}
	if !validCredentialText(credentialID) {
		return credential.SSHCredential{}, invalidGetError(credentialID, "credential_id")
	}
	if r == nil || r.db == nil {
		return credential.SSHCredential{}, unavailableGetError(credentialID)
	}

	var (
		id, name, kind, username   string
		encryptedSecret            []byte
		createdAtRaw, updatedAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectCredentialSQL, credentialID).Scan(
		&id,
		&name,
		&kind,
		&username,
		&encryptedSecret,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return credential.SSHCredential{}, notFoundGetError(credentialID, err)
		}
		return credential.SSHCredential{}, failedGetError(credentialID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return credential.SSHCredential{}, failedGetError(credentialID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return credential.SSHCredential{}, failedGetError(credentialID, "parse_updated_at", err)
	}

	return credential.SSHCredential{
		ID:              id,
		Name:            name,
		Kind:            credential.CredentialKind(kind),
		Username:        username,
		EncryptedSecret: cloneBytes(encryptedSecret),
		CreatedAt:       createdAt.UTC(),
		UpdatedAt:       updatedAt.UTC(),
	}, nil
}

func getQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticGetError(code derrors.Code, message, phase, credentialID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventCredentialRepoGet,
			"phase", phase,
			"credential_id", credentialID,
		).
		WithWrap(cause)
}

func invalidGetError(credentialID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "credential ID is invalid", phase, credentialID, nil)
}

func unavailableGetError(credentialID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "credential repository is unavailable", "dependencies", credentialID, nil)
}

func notFoundGetError(credentialID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "credential was not found", "lookup", credentialID, cause)
}

func failedGetError(credentialID, phase string, cause error) error {
	return diagnosticGetError(CodeCredentialRepoGetFailed, "credential repository get failed", phase, credentialID, cause)
}
