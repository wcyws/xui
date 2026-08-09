package credentials

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCredentialGet identifies the read-and-mask credential service. Its
	// diagnostics contain only the credential ID and never credential material.
	EventCredentialGet     = "CREDENTIAL_GET"
	operationCredentialGet = "credentials.CredentialReader.GetCredential"
)

// CredentialReader composes the existing read-only CredentialGetter with the
// existing non-secret MaskCredential projection. It owns no repository,
// database, transaction, cache, or credential lifecycle.
type CredentialReader struct {
	getter CredentialGetter
}

// NewCredentialReader binds the existing credential getter. Dependency
// validation is intentionally deferred to GetCredential so nil and typed-nil
// interface values remain safe at the call boundary.
func NewCredentialReader(getter CredentialGetter) *CredentialReader {
	return &CredentialReader{getter: getter}
}

// GetCredential reads one credential by its exact ID and returns the existing
// non-secret projection. The caller-owned context and ID are passed unchanged
// to the getter on the valid path; getter errors are returned unchanged.
func (r *CredentialReader) GetCredential(ctx context.Context, credentialID string) (CredentialView, error) {
	if ctx == nil {
		return CredentialView{}, credentialGetError(derrors.CodeInvalid, "credential context is invalid", "context", credentialID)
	}
	if !validCredentialRef(CredentialRef{ID: credentialID}) {
		return CredentialView{}, credentialGetError(derrors.CodeInvalid, "credential ID is invalid", "credential_id", credentialID)
	}
	if r == nil || isNilCredentialGetter(r.getter) {
		return CredentialView{}, credentialGetError(derrors.CodeUnavailable, "credential reader is unavailable", "dependencies", credentialID)
	}

	entity, err := r.getter.Get(ctx, credentialID)
	if err != nil {
		return CredentialView{}, err
	}
	return MaskCredential(entity), nil
}

func credentialGetError(code derrors.Code, message, phase, credentialID string) error {
	return derrors.New(code, message).
		WithOp(operationCredentialGet).
		WithContext(
			"event", EventCredentialGet,
			"phase", phase,
			"credential_id", credentialID,
		)
}
