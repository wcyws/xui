package credentials

import (
	"context"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCredentialUpdate identifies the credential update service. Its
	// diagnostics contain no credential material or persistence identity.
	EventCredentialUpdate     = "CREDENTIAL_UPDATE"
	operationCredentialUpdate = "credentials.CredentialUpdater.UpdateCredential"
)

// CredentialUpdatePatch contains the independently optional fields accepted
// by UpdateCredential. A nil pointer means absent; a non-nil pointer means
// present, including an explicitly empty value that must be validated.
type CredentialUpdatePatch struct {
	Name     *string
	Type     *CredentialKind
	Username *string
	Secret   *[]byte
}

// CredentialUpdaterRepository is the narrow repository seam consumed by the
// update service. Get supplies the current complete entity, while Update
// owns the persisted UpdatedAt and returns the committed entity.
type CredentialUpdaterRepository interface {
	CredentialGetter
	Update(context.Context, SSHCredential) (SSHCredential, error)
}

// CredentialUpdater composes the existing credential repository, secret
// codec, and non-secret credential projection. It owns no database or
// repository lifecycle.
type CredentialUpdater struct {
	repository CredentialUpdaterRepository
	codec      secretEncoder
	changes    *ChangeEvents
}

// NewCredentialUpdater binds the caller-owned repository and existing secret
// codec used by UpdateCredential. Dependency validation occurs at call time.
func NewCredentialUpdater(repository CredentialUpdaterRepository, codec SecretCodec) *CredentialUpdater {
	return newCredentialUpdater(repository, codec)
}

// NewCredentialUpdaterWithChanges binds the Controller-owned synchronous
// invalidation source. Standalone callers retain NewCredentialUpdater.
func NewCredentialUpdaterWithChanges(repository CredentialUpdaterRepository, codec SecretCodec, changes *ChangeEvents) *CredentialUpdater {
	u := newCredentialUpdater(repository, codec)
	u.changes = changes
	return u
}

func newCredentialUpdater(repository CredentialUpdaterRepository, codec secretEncoder) *CredentialUpdater {
	return &CredentialUpdater{repository: repository, codec: codec}
}

// UpdateCredential validates the patch, loads the current entity once,
// overlays present fields, optionally encodes a present secret, persists the
// complete merged entity once, and projects the exact returned entity through
// the existing non-secret view.
func (u *CredentialUpdater) UpdateCredential(ctx context.Context, credentialID string, patch CredentialUpdatePatch) (CredentialView, error) {
	if phase := credentialUpdateInvalidPhase(ctx, credentialID, patch); phase != "" {
		return CredentialView{}, credentialUpdateError(derrors.CodeInvalid, "credential update input is invalid", phase)
	}
	if u == nil || isNilLike(u.repository) {
		return CredentialView{}, credentialUpdateError(derrors.CodeUnavailable, "credential updater is unavailable", "dependencies")
	}
	if patch.Secret != nil && isNilLike(u.codec) {
		return CredentialView{}, credentialUpdateError(derrors.CodeUnavailable, "credential updater is unavailable", "dependencies")
	}

	current, err := u.repository.Get(ctx, credentialID)
	if err != nil {
		return CredentialView{}, preserveCredentialUpdateCause(err, credentialID)
	}

	merged := current
	merged.EncryptedSecret = append([]byte(nil), current.EncryptedSecret...)
	if patch.Name != nil {
		merged.Name = *patch.Name
	}
	if patch.Type != nil {
		merged.Kind = *patch.Type
	}
	if patch.Username != nil {
		merged.Username = *patch.Username
	}

	var plaintext []byte
	if patch.Secret != nil {
		plaintext = append([]byte(nil), (*patch.Secret)...)
		encoded := u.codec.Encode(plaintext)
		if encoded.IsErr() {
			return CredentialView{}, preserveCredentialUpdateCause(encoded.Err(), string(plaintext))
		}
		merged.EncryptedSecret = append([]byte(nil), encoded.Value()...)
	}

	updated, err := u.repository.Update(ctx, merged)
	if err != nil {
		return CredentialView{}, preserveCredentialUpdateCause(err,
			credentialID,
			current.Username,
			merged.Username,
			string(current.EncryptedSecret),
			string(merged.EncryptedSecret),
			string(plaintext),
			current.CreatedAt.Format(time.RFC3339Nano),
			current.UpdatedAt.Format(time.RFC3339Nano),
			merged.CreatedAt.Format(time.RFC3339Nano),
			merged.UpdatedAt.Format(time.RFC3339Nano),
		)
	}
	if patch.Secret != nil || current.Kind != updated.Kind || current.Username != updated.Username {
		// Update has committed. Invalidation failures are observable warnings,
		// never a rollback or a failed-save response.
		_ = u.changes.CredentialChanged(ctx, updated.ID)
	}
	return MaskCredential(updated), nil
}

func credentialUpdateInvalidPhase(ctx context.Context, credentialID string, patch CredentialUpdatePatch) string {
	switch {
	case ctx == nil:
		return "context"
	case !validCredentialRef(CredentialRef{ID: credentialID}):
		return "credential_id"
	case patch.Name != nil && !validCreateText(*patch.Name):
		return "name"
	case patch.Type != nil && *patch.Type != CredentialKindPassword && *patch.Type != CredentialKindPrivateKey:
		return "type"
	case patch.Username != nil && !validCreateText(*patch.Username):
		return "username"
	case patch.Secret != nil && len(*patch.Secret) == 0:
		return "secret"
	default:
		return ""
	}
}

func credentialUpdateError(code derrors.Code, message, phase string) error {
	return derrors.New(code, message).
		WithOp(operationCredentialUpdate).
		WithContext(
			"event", EventCredentialUpdate,
			"phase", phase,
		)
}

// credentialUpdateCause hides callee diagnostics only when their rendered
// text contains request or persistence material. Unwrap still preserves the
// original cause for errors.Is/errors.As without putting that text in the
// service diagnostic.
type credentialUpdateCause struct {
	cause error
}

func (e *credentialUpdateCause) Error() string {
	return "credential update dependency failed"
}

func (e *credentialUpdateCause) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func preserveCredentialUpdateCause(cause error, hidden ...string) error {
	if cause == nil || isNilLike(cause) {
		return credentialUpdateError(derrors.CodeInternal, "credential update dependency failed", "dependency")
	}
	message := cause.Error()
	for _, value := range hidden {
		if value != "" && strings.Contains(message, value) {
			return &credentialUpdateCause{cause: cause}
		}
	}
	return cause
}
