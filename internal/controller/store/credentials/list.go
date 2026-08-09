package credentials

import (
	"context"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	credential "github.com/wcyws/xui/internal/controller/credentials"
)

const (
	// EventCredentialRepoList identifies the List repository operation in
	// diagnostics. Its context contains no credential material.
	EventCredentialRepoList = "CREDENTIAL_REPO_LIST"
	// CodeCredentialRepoListFailed identifies query, scan, iteration, and
	// timestamp parse failures while reading credentials.
	CodeCredentialRepoListFailed derrors.Code = "credentials.repo_list_failed"
	operationList                             = "storecredentials.Repository.List"
)

const selectCredentialListSQL = `
SELECT id, name, kind, username, encrypted_secret, created_at, updated_at
FROM ssh_credentials
ORDER BY id ASC`

// List reads all credentials from the caller-owned database in deterministic
// ID order. EncryptedSecret stays opaque and each returned row owns its byte
// slice independently of database scan buffers and other rows.
func (r *Repository) List(ctx context.Context) ([]credential.SSHCredential, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, selectCredentialListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]credential.SSHCredential, 0)
	for rows.Next() {
		var (
			id, name, kind, username   string
			encryptedSecret            []byte
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(
			&id,
			&name,
			&kind,
			&username,
			&encryptedSecret,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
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

		items = append(items, credential.SSHCredential{
			ID:              id,
			Name:            name,
			Kind:            credential.CredentialKind(kind),
			Username:        username,
			EncryptedSecret: cloneBytes(encryptedSecret),
			CreatedAt:       createdAt.UTC(),
			UpdatedAt:       updatedAt.UTC(),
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
			"event", EventCredentialRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "credential list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "credential repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeCredentialRepoListFailed, "credential repository list failed", phase, cause)
}
