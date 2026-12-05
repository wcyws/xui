package credentials

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCredentialDelete identifies the credential delete service operation.
	EventCredentialDelete = "CREDENTIAL_DELETE"
	// CodeCredentialInUse identifies a credential that is still referenced by a
	// node and therefore cannot be deleted.
	CodeCredentialInUse       derrors.Code = "CREDENTIAL_IN_USE"
	operationCredentialDelete              = "credentials.CredentialDeleter.DeleteCredential"
)

// DeleteReport is the smallest useful result of a successful credential
// deletion. The ID is the exact identity accepted by the service.
type DeleteReport struct {
	ID string `json:"id"`
}

// CredentialReference identifies the node that held a reference when SQLite
// rejected deletion. Removed registrations retain their original reference.
type CredentialReference struct {
	NodeID  string
	Alias   string
	Host    string
	SSHPort int
	Removed bool
}

type DeleteReferencesError struct {
	Nodes []CredentialReference
	Cause error
}

func (e *DeleteReferencesError) Error() string { return e.Cause.Error() }
func (e *DeleteReferencesError) Unwrap() error { return e.Cause }

// CredentialDeleterRepository is the narrow persistence seam consumed by the
// credential delete service.
type CredentialDeleterRepository interface {
	Delete(context.Context, string) error
}

// CredentialDeleter composes the caller-owned credential repository. It owns
// no database, transaction, lookup, or repository lifecycle.
type CredentialDeleter struct {
	repository CredentialDeleterRepository
}

// NewCredentialDeleter binds the caller-owned repository. Dependency
// validation occurs at call time so nil and typed-nil values remain safe.
func NewCredentialDeleter(repository CredentialDeleterRepository) *CredentialDeleter {
	return &CredentialDeleter{repository: repository}
}

// DeleteCredential validates the exact credential ID and delegates one valid
// deletion to the repository. Repository conflicts become the service-level
// in-use code while all other repository errors retain their existing
// identity.
func (d *CredentialDeleter) DeleteCredential(ctx context.Context, credentialID string) (DeleteReport, error) {
	if phase := credentialDeleteInvalidPhase(ctx, credentialID); phase != "" {
		return DeleteReport{}, credentialDeleteError(derrors.CodeInvalid, "credential delete input is invalid", phase, credentialID)
	}
	if d == nil || isNilLike(d.repository) {
		return DeleteReport{}, credentialDeleteError(derrors.CodeUnavailable, "credential deleter is unavailable", "dependencies", credentialID)
	}

	if err := d.repository.Delete(ctx, credentialID); err != nil {
		if code, ok := derrors.CodeOf(err); ok && code == derrors.CodeConflict {
			return DeleteReport{}, credentialDeleteError(CodeCredentialInUse, "credential is in use", "conflict", credentialID).WithWrap(err)
		}
		return DeleteReport{}, err
	}

	return DeleteReport{ID: credentialID}, nil
}

func credentialDeleteInvalidPhase(ctx context.Context, credentialID string) string {
	switch {
	case ctx == nil:
		return "context"
	case !validCredentialRef(CredentialRef{ID: credentialID}):
		return "credential_id"
	default:
		return ""
	}
}

func credentialDeleteError(code derrors.Code, message, phase, credentialID string) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCredentialDelete).
		WithContext(
			"event", EventCredentialDelete,
			"phase", phase,
			"credential_id", credentialID,
		)
}
