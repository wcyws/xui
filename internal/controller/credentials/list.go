package credentials

import (
	"context"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCredentialList identifies the read-and-mask credential list service.
	// Its diagnostics contain no credential material.
	EventCredentialList     = "CREDENTIAL_LIST"
	operationCredentialList = "credentials.CredentialListReader.ListCredentials"
)

// CredentialLister is the narrow repository seam consumed by
// CredentialListReader. It returns persistence entities in the repository's
// deterministic order; the service owns only their non-secret projection.
type CredentialLister interface {
	List(context.Context) ([]SSHCredential, error)
}

// CredentialListReader composes the existing read-only credential lister with
// the existing non-secret MaskCredential projection. It owns no repository,
// database, transaction, cache, or credential lifecycle.
type CredentialListReader struct {
	lister CredentialLister
}

// NewCredentialListReader binds the existing credential lister. Dependency
// validation is intentionally deferred to ListCredentials so nil and
// typed-nil interface values remain safe at the call boundary.
func NewCredentialListReader(lister CredentialLister) *CredentialListReader {
	return &CredentialListReader{lister: lister}
}

// ListCredentials reads all credentials through the caller-owned lister and
// returns a fresh non-secret view slice in the same order. A lister error is
// returned unchanged and never produces partial views.
func (r *CredentialListReader) ListCredentials(ctx context.Context) ([]CredentialView, error) {
	if r == nil || isNilCredentialLister(r.lister) {
		return nil, credentialListError()
	}

	entities, err := r.lister.List(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]CredentialView, 0, len(entities))
	for _, entity := range entities {
		views = append(views, MaskCredential(entity))
	}
	return views, nil
}

func isNilCredentialLister(lister CredentialLister) bool {
	if lister == nil {
		return true
	}
	value := reflect.ValueOf(lister)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func credentialListError() error {
	return derrors.New(derrors.CodeUnavailable, "credential list reader is unavailable").
		WithOp(operationCredentialList).
		WithContext(
			"event", EventCredentialList,
			"phase", "dependencies",
		)
}
